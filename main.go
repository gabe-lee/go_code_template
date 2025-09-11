package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/format"
	"go/token"
	"go/types"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

const (
	pkgname   = "go_code_template"
	logprefix = pkgname + ": "
	cmdname   = "go_code_template"
)

// var (
// 	typeNames   = flag.String("type", "", "comma-separated list of type names; must be set")
// 	output      = flag.String("output", "", "output file name; default srcdir/<type>_string.go")
// 	trimprefix  = flag.String("trimprefix", "", "trim the `prefix` from the generated constant names")
// 	linecomment = flag.Bool("linecomment", false, "use line comment text as printed text when present")
// 	buildTags   = flag.String("tags", "", "comma-separated list of build tags to apply")
// )

var (
	opfile = flag.String("opfile", "template_ops.cfg", "name of the operation-file to reference for generation operations; defaults to 'template_ops.cfg'")
	filter = flag.String("filter", "", "optional comma-separated list of operations from the 'opfile' to execute; if not specified all operations will be run")
)

// Usage is a replacement usage function for the flags package.
func Usage() {
	fmt.Fprintf(os.Stderr, "Usage of "+cmdname+":\n")
	fmt.Fprintf(os.Stderr, "\t"+cmdname+" [-opfile <filename>] [-filter <opname...>]\n")
	fmt.Fprintf(os.Stderr, "Flags:\n")
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, "Opertion file example (template_ops.cfg):\n")
	fmt.Fprintf(os.Stderr, `
# Lines that start with # are comments

# Whitespace is significant:
# Lines with no leading spaces indicate the beginning of a unique template operation
# Lines IMMEDIATELY following this AND with 2 leading spaces indicate each template var
# to use for that specific operations

# var types:
#   String: <VARNAME>=str="<VALUE>"
#     - <VALUE> can be any valid utf8 enclosed in quotes
#     - literal quote (") characters must be escaped with \, eg "Hello, my name is \"Bob\""
#     - Multiline strings are allowed without escaping the newlines
#     - Any other escape sequences other than \" will be handeled by the target language
#     - To insert a LITERAL \" into the target program, use \\"
#   Integer: <VARNAME>=int=<VALUE>
#     - <VALUE> must ONLY be an integer literal, eg 1234, 0x42, 0o777, or 0b00110011
#   Boolean: <VARNAME>=bool=<VALUE>
#     - <VALUE> must ONLY be true or false (case insensitive)
#   List: <VARNAME>=list=<TYPE>=[<VALUE1>, <VALUE2>, <VALUE3>, ...]
#     - <TYPE> must be either str, int, or bool (nested lists not supported)
#     - all values MUST be the same type as indicated
#     - the list can be split onto multiple lines as long as each item is separated by ,
#       and it is terminated by ]

# Single-Line comment patterns in the target template files must be specified on lines begining with ;=<pattern>
# Multiple definitions are allowed for languages with more than one comment pattern
;=//

# Multi-Line comment patterns in the target template files must be specified on lines begining with ;;=<start_attern>=<end_pattern>
# Multiple definitions are allowed for languages with more than one comment pattern
;;=/*=*/

# A template operation named "Vec2_U32" that uses file "Vector.gen.go"
# and generates the output in directory "vector" with filename "vec2.go"
# with template inputs 'VTYPE=str="uint32"', 'VNAME=str="Vec2"', and 'INCLUDE_Z=bool=false'
Vec2_U32=Vector.gen.go=vector/vec2.go
  VTYPE=str="uint32"
  VNAME=str="Vec2"
  INCLUDE_Z=bool=false

# A template operation named "Lookup_16x16" that uses file "Lookup.gen.go"
# and generates the output in the current working directory with filename "lookup_table.go"
# with template inputs 'XCOUNT=int=14', 'YCOUNT=int=12', and 'XOR=list=int=[0x12, 0x99, 0xAA, 0x00]'
Lookup_14x12=Lookup.gen.go=lookup_table.go
  XCOUNT=int=14
  YCOUNT=int=12
  XOR=list=int=[0x12, 0x99, 0xAA, 0x00]
`)
	fmt.Fprintf(os.Stderr, "Template example (Vector.gen.go):\n")
	fmt.Fprintf(os.Stderr, `
// Template vars (as specified in the supplied config file) are prefixed with $
// Template Expresions are enclosed with @(<expr>)
//   exprs DO NOT have operator precedence, they will be evaluated exactly from
//     left to right, with the exception that sub-exprs enclosed in () will be evaluated first,
//     also from left to right
//   Supported operators within an expr:
//     $<var> -> get the value of a global var
//     + -> add left and right values
//     - -> subtract right value from left value OR arithmetic negation of following value
//     * -> multiply left and right values
//     / -> divide left value by right value
//     % -> integer modulo left value by right value
//     ^^ -> left value raised to the power of the right value
//     && -> logical AND between left and right value
//     || -> logical OR between left and right value
//     == -> equality test between left and right values
//     != -> inequality test between left and right values
//     > -> greater-than test between left and right values
//     >= -> greater-than-or-equal test between left and right values
//     < -> less-than test between left and right values
//     <= -> less-than-or-equal test between left and right values
//     ! -> logical NOT of following value
//     & -> bitwise AND between left and right value
//     | -> bitwise OR between left and right value
//     ^ -> bitwise XOR between left and right value
//     ~ -> bitwise NOT of following value
//     >> -> bitwise right-shift of left value by right value
//     << -> bitwise left-shift of left value by right value
//     ++ -> concatenate left string/list with right string/list/value
//     ** -> repeat left string/list by right count
//     $<list_var>[<expr>] -> get the Nth value in the list/string var
//     $<list_var>[<start_expr>:<end_expr>] -> get a subslice of a list/string var from <start_expr> to <end_expr>(exclusive)
//     (<expr>) -> evaluate a sub expr
//     min(<expr_1>, <expr_2>, ...) -> evaluate the minimum value of a comment-separated list of sub-exprs
//     max(<expr_1>, <expr_2>, ...) -> evaluate the maximum value of a comment-separated list of sub-exprs
//     abs(<expr>) -> return the absolute value of the sub-expr
//     float(<expr>) -> convert a sub-expr to a float
//     int(<expr>) -> convert a sub-expr to an integer
//     bool(<expr>) -> convert a sub-expr to a boolean
//     str(<expr>) -> convert a sub-expr to a string
//     floor(<expr>) -> round the sub-expr float to the next smallest integer (toward zero)
//     ceil(<expr>) -> round the sub-expr float to the next largest integer (away from zero)
//     round(<expr>) -> round the sub-expr float to the closest integer (.5 rounds up)
//     func(<func_name>, <arg1>, <arg2>, ...) -> evaluate a function with the given arguments
// Template Commands are specified with comments prefixed by #<command>#
//   - #FUNC# <func_name> (<arg1>, <arg2>, ...) (<return_type1>, ...)
//       Define a function. In addition to the above patterns for exprs,
//       the following additional patterns for statements are available:
//         ; end statement
//         $<var> = <expr> ; -> set or create a global var to the value of an expr
//         $$<var> = <expr> ; -> set or create a local var to the value of an expr
//         $<list_var>[<expr>] = <expr> ; -> set the Nth value of a global list/string var to the value of an expr
//         $$<list_var>[<expr>] = <expr> ; -> set the Nth value of a local list/string var to the value of an expr
//         if (<bool_expr>) {<statements>} -> evaluate the statements ONLY IF the condition is true
//         elseif (<bool_expr>) {<statements>} -> evaluate the statements ONLY IF the condition is true AND if the previous if or elseif conditions were false
//         else {<statements>} -> evaluate the statements ONLY IF the previous if or elseif conditions were false
//         while (<var> = <initial_value> ; <test_condition> ; <increment_statement>) {<statements>} -> evaluate the statements in a loop as long as <test_condition> is true, with <increment_statement> evaluated at the end of each loop
//         foreach (<list_var>; <index_var> ; <value_var>) {<statements>} -> evaluate the statements once for each item in <list_var>
//         break -> immediately exit from a while or foreach block
//         continue -> immediately go to the next iteration of a while or foreach block
//         $<var1>, $<var2>, ... = func(<func_name>, <args...>) ; -> set more than one variable to the return values from a function
//         return(<expr1>, ...) -> return the provided exprs from the function
//   - #ENDFUNC#
//       End a #FUNC# block
//   - #PASTEFUNC# <func_name> (<arg1>, <arg2>, ...)
//       Evaluate the given function with the provided arguments, and paste the returned string as source code
//       function must return only one value, and it must be a string
//   - #NOGEN#
//       All source code after this command until the following #ENDNOGEN#
//       will not be included in the generated file, except when using a #COPYBLOCK#
//       command and then a future #PASTEBLOCK#
//   - #ENDNOGEN#
//       End a #NOGEN# block
//   - #NOEVAL#
//       All template commands after this command until the following #ENDNOEVAL#
//       will not be evaluated, but may be copied by an outer #COPYBLOCK#,
//       and a future #PASTEBLOCK# can paste them for future evaluation
//   - #ENDNOEVAL#
//       End a #NOEVAL# block
//   - #COPYBLOCK# <str_var>
//       Copy all source code between this block and the next #ENDCOPYBLOCK#
//       into a new or existing string var with the provided name
//       Any template command enclosed within will NOT be evaluated
//   - #ENDCOPYBLOCK#
//       End a #COPYBLOCK# block
//   - #PASTEBLOCK# <str_var>
//       Paste the value of the string variable as source code
//   - #SETVAR# <var> = <var or expr>
//       Either sets an existing var (including those supplied by the template config file),
//       or creates a new var, setting the value to the following var or expr
//   - #REPLACE# <replacement line>
//       replace the line immediately following this command with the text after #REPLACE#
//       including any substituted vars prefixed by $
//   - #IF# <condition>
//       only include/evaluate the following commands and source code if <condition> == true
//   - #ELSEIF# <condition>
//       following an #IF# or #ELSEIF# condition,
//       only include/evaluate the following commands and source code if <condition> == true
//       AND if the branches before it did not evaluate to true
//   - #ELSE#
//       following an #IF# or #ELSEIF# condition,
//       only include/evaluate the following commands and source code if the
//       branches before it did not evaluate to true
//   - #ENDIF#
//       terminates an #IF# / #ELSEIF# / #ELSE# block
//   - #WHILE# <value_var> ; <initial_value> ; <test_condition> ; <increment_statement>
//       The following things will happen in this order:
//       1) The var named <value_var> will either be created or set to <initial_value>
//       2) the boolean <test_condition> will be evaluated:
//         if true, go to step 3
//         if false, stop and go to after the matching #ENDWHILE# command
//       3) all source code and template commands before the matching #ENDWHILE# are evaluated
//       4) the <increment_statement> is evaluated
//       5) go to step 2
//    - #ENDWHILE#
//        End the matching #WHILE# loop
//    - #FOREACH# <list_var> ; <index_var> ; <value_var>
//        for every item in the <list_var>, evaluate the following source code / template commands
//        with <index_var> and <value_var> set to the index and value of the item, respectively, for
//        each loop
//    - #ENDFOREACH#
//        End the matching #FOREACH# loop
//    - #BREAK#
//        Immediately exit the surrounding #WHILE# or #FOREACH# block without evaluating anything else in them
//    - #CONTINUE#
//        Immediately go to the next the surrounding #WHILE# or #FOREACH# block without evaluating anything else in them

//#T#REPLACE# type VType $VTYPE
type VType float32

//#T#REPLACE# const _INCLUDE_Z $INCLUDE_Z
const _INCLUDE_Z true

//#T#REPLACE# type $VNAME struct {
type Vector struct {
    X VType
	Y VType
	//#IF# $
}
`)
}

func main() {
	log.SetFlags(0)
	log.SetPrefix(logprefix)
	flag.Usage = Usage
	flag.Parse()
	if len(*opfile) == 0 {
		flag.Usage()
		os.Exit(2)
	}
	types := strings.Split(*typeNames, ",")
	var tags []string
	if len(*buildTags) > 0 {
		tags = strings.Split(*buildTags, ",")
	}

	// We accept either one directory or a list of files. Which do we have?
	args := flag.Args()
	if len(args) == 0 {
		// Default: process whole package in current directory.
		args = []string{"."}
	}

	// Parse the package once.
	var dir string
	// TODO(suzmue): accept other patterns for packages (directories, list of files, import paths, etc).
	if len(args) == 1 && isDirectory(args[0]) {
		dir = args[0]
	} else {
		if len(tags) != 0 {
			log.Fatal("-tags option applies only to directories, not when files are specified")
		}
		dir = filepath.Dir(args[0])
	}

	// For each type, generate code in the first package where the type is declared.
	// The order of packages is as follows:
	// package x
	// package x compiled for tests
	// package x_test
	//
	// Each package pass could result in a separate generated file.
	// These files must have the same package and test/not-test nature as the types
	// from which they were generated.
	//
	// Types will be excluded when generated, to avoid repetitions.
	pkgs := loadPackages(args, tags, *trimprefix, *linecomment, nil /* logf */)
	sort.Slice(pkgs, func(i, j int) bool {
		// Put x_test packages last.
		iTest := strings.HasSuffix(pkgs[i].name, "_test")
		jTest := strings.HasSuffix(pkgs[j].name, "_test")
		if iTest != jTest {
			return !iTest
		}

		return len(pkgs[i].files) < len(pkgs[j].files)
	})
	for _, pkg := range pkgs {
		g := Generator{
			pkg: pkg,
		}

		// Print the header and package clause.
		g.Printf("// Code generated by \"stringer %s\"; DO NOT EDIT.\n", strings.Join(os.Args[1:], " "))
		g.Printf("\n")
		g.Printf("package %s", g.pkg.name)
		g.Printf("\n")
		g.Printf("import \"strconv\"\n") // Used by all methods.

		// Run generate for types that can be found. Keep the rest for the remainingTypes iteration.
		var foundTypes, remainingTypes []string
		for _, typeName := range types {
			values := findValues(typeName, pkg)
			if len(values) > 0 {
				g.generate(typeName, values)
				foundTypes = append(foundTypes, typeName)
			} else {
				remainingTypes = append(remainingTypes, typeName)
			}
		}
		if len(foundTypes) == 0 {
			// This package didn't have any of the relevant types, skip writing a file.
			continue
		}
		if len(remainingTypes) > 0 && output != nil && *output != "" {
			log.Fatalf("cannot write to single file (-output=%q) when matching types are found in multiple packages", *output)
		}
		types = remainingTypes

		// Format the output.
		src := g.format()

		// Write to file.
		outputName := *output
		if outputName == "" {
			// Type names will be unique across packages since only the first
			// match is picked.
			// So there won't be collisions between a package compiled for tests
			// and the separate package of tests (package foo_test).
			outputName = filepath.Join(dir, baseName(pkg, foundTypes[0]))
		}
		err := os.WriteFile(outputName, src, 0644)
		if err != nil {
			log.Fatalf("writing output: %s", err)
		}
	}

	if len(types) > 0 {
		log.Fatalf("no values defined for types: %s", strings.Join(types, ","))
	}
}

// baseName that will put the generated code together with pkg.
func baseName(pkg *Package, typename string) string {
	suffix := "string.go"
	if pkg.hasTestFiles {
		suffix = "string_test.go"
	}
	return fmt.Sprintf("%s_%s", strings.ToLower(typename), suffix)
}

// isDirectory reports whether the named file is a directory.
func isDirectory(name string) bool {
	info, err := os.Stat(name)
	if err != nil {
		log.Fatal(err)
	}
	return info.IsDir()
}

// Generator holds the state of the analysis. Primarily used to buffer
// the output for format.Source.
type Generator struct {
	buf bytes.Buffer // Accumulated output.
	pkg *Package     // Package we are scanning.

	logf func(format string, args ...any) // test logging hook; nil when not testing
}

func (g *Generator) Printf(format string, args ...any) {
	fmt.Fprintf(&g.buf, format, args...)
}

// File holds a single parsed file and associated data.
type File struct {
	pkg  *Package  // Package to which this file belongs.
	file *ast.File // Parsed AST.
	// These fields are reset for each type being generated.
	typeName string  // Name of the constant type.
	values   []Value // Accumulator for constant values of that type.

	trimPrefix  string
	lineComment bool
}

type Package struct {
	name         string
	defs         map[*ast.Ident]types.Object
	files        []*File
	hasTestFiles bool
}

// loadPackages analyzes the single package constructed from the patterns and tags.
// loadPackages exits if there is an error.
//
// Returns all variants (such as tests) of the package.
//
// logf is a test logging hook. It can be nil when not testing.
func loadPackages(
	patterns, tags []string,
	trimPrefix string, lineComment bool,
	logf func(format string, args ...any),
) []*Package {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedSyntax | packages.NeedFiles,
		// Tests are included, let the caller decide how to fold them in.
		Tests:      true,
		BuildFlags: []string{fmt.Sprintf("-tags=%s", strings.Join(tags, " "))},
		Logf:       logf,
	}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		log.Fatal(err)
	}
	if len(pkgs) == 0 {
		log.Fatalf("error: no packages matching %v", strings.Join(patterns, " "))
	}

	out := make([]*Package, len(pkgs))
	for i, pkg := range pkgs {
		p := &Package{
			name:  pkg.Name,
			defs:  pkg.TypesInfo.Defs,
			files: make([]*File, len(pkg.Syntax)),
		}

		for j, file := range pkg.Syntax {
			p.files[j] = &File{
				file: file,
				pkg:  p,

				trimPrefix:  trimPrefix,
				lineComment: lineComment,
			}
		}

		// Keep track of test files, since we might want to generated
		// code that ends up in that kind of package.
		// Can be replaced once https://go.dev/issue/38445 lands.
		for _, f := range pkg.GoFiles {
			if strings.HasSuffix(f, "_test.go") {
				p.hasTestFiles = true
				break
			}
		}

		out[i] = p
	}
	return out
}

func findValues(typeName string, pkg *Package) []Value {
	values := make([]Value, 0, 100)
	for _, file := range pkg.files {
		// Set the state for this run of the walker.
		file.typeName = typeName
		file.values = nil
		if file.file != nil {
			ast.Inspect(file.file, file.genDecl)
			values = append(values, file.values...)
		}
	}
	return values
}

// generate produces the String method for the named type.
func (g *Generator) generate(typeName string, values []Value) {
	// Generate code that will fail if the constants change value.
	g.Printf("func _() {\n")
	g.Printf("\t// An \"invalid array index\" compiler error signifies that the constant values have changed.\n")
	g.Printf("\t// Re-run the stringer command to generate them again.\n")
	g.Printf("\tvar x [1]struct{}\n")
	for _, v := range values {
		g.Printf("\t_ = x[%s - %s]\n", v.originalName, v.str)
	}
	g.Printf("}\n")
	runs := splitIntoRuns(values)
	// The decision of which pattern to use depends on the number of
	// runs in the numbers. If there's only one, it's easy. For more than
	// one, there's a tradeoff between complexity and size of the data
	// and code vs. the simplicity of a map. A map takes more space,
	// but so does the code. The decision here (crossover at 10) is
	// arbitrary, but considers that for large numbers of runs the cost
	// of the linear scan in the switch might become important, and
	// rather than use yet another algorithm such as binary search,
	// we punt and use a map. In any case, the likelihood of a map
	// being necessary for any realistic example other than bitmasks
	// is very low. And bitmasks probably deserve their own analysis,
	// to be done some other day.
	switch {
	case len(runs) == 1:
		g.buildOneRun(runs, typeName)
	case len(runs) <= 10:
		g.buildMultipleRuns(runs, typeName)
	default:
		g.buildMap(runs, typeName)
	}
}

// splitIntoRuns breaks the values into runs of contiguous sequences.
// For example, given 1,2,3,5,6,7 it returns {1,2,3},{5,6,7}.
// The input slice is known to be non-empty.
func splitIntoRuns(values []Value) [][]Value {
	// We use stable sort so the lexically first name is chosen for equal elements.
	sort.Stable(byValue(values))
	// Remove duplicates. Stable sort has put the one we want to print first,
	// so use that one. The String method won't care about which named constant
	// was the argument, so the first name for the given value is the only one to keep.
	// We need to do this because identical values would cause the switch or map
	// to fail to compile.
	j := 1
	for i := 1; i < len(values); i++ {
		if values[i].value != values[i-1].value {
			values[j] = values[i]
			j++
		}
	}
	values = values[:j]
	runs := make([][]Value, 0, 10)
	for len(values) > 0 {
		// One contiguous sequence per outer loop.
		i := 1
		for i < len(values) && values[i].value == values[i-1].value+1 {
			i++
		}
		runs = append(runs, values[:i])
		values = values[i:]
	}
	return runs
}

// format returns the gofmt-ed contents of the Generator's buffer.
func (g *Generator) format() []byte {
	src, err := format.Source(g.buf.Bytes())
	if err != nil {
		// Should never happen, but can arise when developing this code.
		// The user can compile the output to see the error.
		log.Printf("warning: internal error: invalid Go generated: %s", err)
		log.Printf("warning: compile the package to analyze the error")
		return g.buf.Bytes()
	}
	return src
}

// Value represents a declared constant.
type Value struct {
	originalName string // The name of the constant.
	name         string // The name with trimmed prefix.
	// The value is stored as a bit pattern alone. The boolean tells us
	// whether to interpret it as an int64 or a uint64; the only place
	// this matters is when sorting.
	// Much of the time the str field is all we need; it is printed
	// by Value.String.
	value  uint64 // Will be converted to int64 when needed.
	signed bool   // Whether the constant is a signed type.
	str    string // The string representation given by the "go/constant" package.
}

func (v *Value) String() string {
	return v.str
}

// byValue lets us sort the constants into increasing order.
// We take care in the Less method to sort in signed or unsigned order,
// as appropriate.
type byValue []Value

func (b byValue) Len() int      { return len(b) }
func (b byValue) Swap(i, j int) { b[i], b[j] = b[j], b[i] }
func (b byValue) Less(i, j int) bool {
	if b[i].signed {
		return int64(b[i].value) < int64(b[j].value)
	}
	return b[i].value < b[j].value
}

// genDecl processes one declaration clause.
func (f *File) genDecl(node ast.Node) bool {
	decl, ok := node.(*ast.GenDecl)
	if !ok || decl.Tok != token.CONST {
		// We only care about const declarations.
		return true
	}
	// The name of the type of the constants we are declaring.
	// Can change if this is a multi-element declaration.
	typ := ""
	// Loop over the elements of the declaration. Each element is a ValueSpec:
	// a list of names possibly followed by a type, possibly followed by values.
	// If the type and value are both missing, we carry down the type (and value,
	// but the "go/types" package takes care of that).
	for _, spec := range decl.Specs {
		vspec := spec.(*ast.ValueSpec) // Guaranteed to succeed as this is CONST.
		if vspec.Type == nil && len(vspec.Values) > 0 {
			// "X = 1". With no type but a value. If the constant is untyped,
			// skip this vspec and reset the remembered type.
			typ = ""

			// If this is a simple type conversion, remember the type.
			// We don't mind if this is actually a call; a qualified call won't
			// be matched (that will be SelectorExpr, not Ident), and only unusual
			// situations will result in a function call that appears to be
			// a type conversion.
			ce, ok := vspec.Values[0].(*ast.CallExpr)
			if !ok {
				continue
			}
			id, ok := ce.Fun.(*ast.Ident)
			if !ok {
				continue
			}
			typ = id.Name
		}
		if vspec.Type != nil {
			// "X T". We have a type. Remember it.
			ident, ok := vspec.Type.(*ast.Ident)
			if !ok {
				continue
			}
			typ = ident.Name
		}
		if typ != f.typeName {
			// This is not the type we're looking for.
			continue
		}
		// We now have a list of names (from one line of source code) all being
		// declared with the desired type.
		// Grab their names and actual values and store them in f.values.
		for _, name := range vspec.Names {
			if name.Name == "_" {
				continue
			}
			// This dance lets the type checker find the values for us. It's a
			// bit tricky: look up the object declared by the name, find its
			// types.Const, and extract its value.
			obj, ok := f.pkg.defs[name]
			if !ok {
				log.Fatalf("no value for constant %s", name)
			}
			info := obj.Type().Underlying().(*types.Basic).Info()
			if info&types.IsInteger == 0 {
				log.Fatalf("can't handle non-integer constant type %s", typ)
			}
			value := obj.(*types.Const).Val() // Guaranteed to succeed as this is CONST.
			if value.Kind() != constant.Int {
				log.Fatalf("can't happen: constant is not an integer %s", name)
			}
			i64, isInt := constant.Int64Val(value)
			u64, isUint := constant.Uint64Val(value)
			if !isInt && !isUint {
				log.Fatalf("internal error: value of %s is not an integer: %s", name, value.String())
			}
			if !isInt {
				u64 = uint64(i64)
			}
			v := Value{
				originalName: name.Name,
				value:        u64,
				signed:       info&types.IsUnsigned == 0,
				str:          value.String(),
			}
			if c := vspec.Comment; f.lineComment && c != nil && len(c.List) == 1 {
				v.name = strings.TrimSpace(c.Text())
			} else {
				v.name = strings.TrimPrefix(v.originalName, f.trimPrefix)
			}
			f.values = append(f.values, v)
		}
	}
	return false
}

// Helpers

// usize returns the number of bits of the smallest unsigned integer
// type that will hold n. Used to create the smallest possible slice of
// integers to use as indexes into the concatenated strings.
func usize(n int) int {
	switch {
	case n < 1<<8:
		return 8
	case n < 1<<16:
		return 16
	default:
		// 2^32 is enough constants for anyone.
		return 32
	}
}

// declareIndexAndNameVars declares the index slices and concatenated names
// strings representing the runs of values.
func (g *Generator) declareIndexAndNameVars(runs [][]Value, typeName string) {
	var indexes, names []string
	for i, run := range runs {
		index, name := g.createIndexAndNameDecl(run, typeName, fmt.Sprintf("_%d", i))
		if len(run) != 1 {
			indexes = append(indexes, index)
		}
		names = append(names, name)
	}
	g.Printf("const (\n")
	for _, name := range names {
		g.Printf("\t%s\n", name)
	}
	g.Printf(")\n\n")

	if len(indexes) > 0 {
		g.Printf("var (")
		for _, index := range indexes {
			g.Printf("\t%s\n", index)
		}
		g.Printf(")\n\n")
	}
}

// declareIndexAndNameVar is the single-run version of declareIndexAndNameVars
func (g *Generator) declareIndexAndNameVar(run []Value, typeName string) {
	index, name := g.createIndexAndNameDecl(run, typeName, "")
	g.Printf("const %s\n", name)
	g.Printf("var %s\n", index)
}

// createIndexAndNameDecl returns the pair of declarations for the run. The caller will add "const" and "var".
func (g *Generator) createIndexAndNameDecl(run []Value, typeName string, suffix string) (string, string) {
	b := new(bytes.Buffer)
	indexes := make([]int, len(run))
	for i := range run {
		b.WriteString(run[i].name)
		indexes[i] = b.Len()
	}
	nameConst := fmt.Sprintf("_%s_name%s = %q", typeName, suffix, b.String())
	nameLen := b.Len()
	b.Reset()
	fmt.Fprintf(b, "_%s_index%s = [...]uint%d{0, ", typeName, suffix, usize(nameLen))
	for i, v := range indexes {
		if i > 0 {
			fmt.Fprintf(b, ", ")
		}
		fmt.Fprintf(b, "%d", v)
	}
	fmt.Fprintf(b, "}")
	return b.String(), nameConst
}

// declareNameVars declares the concatenated names string representing all the values in the runs.
func (g *Generator) declareNameVars(runs [][]Value, typeName string, suffix string) {
	g.Printf("const _%s_name%s = \"", typeName, suffix)
	for _, run := range runs {
		for i := range run {
			g.Printf("%s", run[i].name)
		}
	}
	g.Printf("\"\n")
}

// buildOneRun generates the vars and String method for a single run of contiguous values.
func (g *Generator) buildOneRun(runs [][]Value, typeName string) {
	values := runs[0]
	g.Printf("\n")
	g.declareIndexAndNameVar(values, typeName)
	// The generated code is simple enough to write as a Printf format.
	lessThanZero := ""
	if values[0].signed {
		lessThanZero = "i < 0 || "
	}
	if values[0].value == 0 { // Signed or unsigned, 0 is still 0.
		g.Printf(stringOneRun, typeName, usize(len(values)), lessThanZero)
	} else {
		g.Printf(stringOneRunWithOffset, typeName, values[0].String(), usize(len(values)), lessThanZero)
	}
}

// Arguments to format are:
//
//	[1]: type name
//	[2]: size of index element (8 for uint8 etc.)
//	[3]: less than zero check (for signed types)
const stringOneRun = `func (i %[1]s) String() string {
	if %[3]si >= %[1]s(len(_%[1]s_index)-1) {
		return "%[1]s(" + strconv.FormatInt(int64(i), 10) + ")"
	}
	return _%[1]s_name[_%[1]s_index[i]:_%[1]s_index[i+1]]
}
`

// Arguments to format are:
//	[1]: type name
//	[2]: lowest defined value for type, as a string
//	[3]: size of index element (8 for uint8 etc.)
//	[4]: less than zero check (for signed types)
/*
 */
const stringOneRunWithOffset = `func (i %[1]s) String() string {
	i -= %[2]s
	if %[4]si >= %[1]s(len(_%[1]s_index)-1) {
		return "%[1]s(" + strconv.FormatInt(int64(i + %[2]s), 10) + ")"
	}
	return _%[1]s_name[_%[1]s_index[i] : _%[1]s_index[i+1]]
}
`

// buildMultipleRuns generates the vars and String method for multiple runs of contiguous values.
// For this pattern, a single Printf format won't do.
func (g *Generator) buildMultipleRuns(runs [][]Value, typeName string) {
	g.Printf("\n")
	g.declareIndexAndNameVars(runs, typeName)
	g.Printf("func (i %s) String() string {\n", typeName)
	g.Printf("\tswitch {\n")
	for i, values := range runs {
		if len(values) == 1 {
			g.Printf("\tcase i == %s:\n", &values[0])
			g.Printf("\t\treturn _%s_name_%d\n", typeName, i)
			continue
		}
		if values[0].value == 0 && !values[0].signed {
			// For an unsigned lower bound of 0, "0 <= i" would be redundant.
			g.Printf("\tcase i <= %s:\n", &values[len(values)-1])
		} else {
			g.Printf("\tcase %s <= i && i <= %s:\n", &values[0], &values[len(values)-1])
		}
		if values[0].value != 0 {
			g.Printf("\t\ti -= %s\n", &values[0])
		}
		g.Printf("\t\treturn _%s_name_%d[_%s_index_%d[i]:_%s_index_%d[i+1]]\n",
			typeName, i, typeName, i, typeName, i)
	}
	g.Printf("\tdefault:\n")
	g.Printf("\t\treturn \"%s(\" + strconv.FormatInt(int64(i), 10) + \")\"\n", typeName)
	g.Printf("\t}\n")
	g.Printf("}\n")
}

// buildMap handles the case where the space is so sparse a map is a reasonable fallback.
// It's a rare situation but has simple code.
func (g *Generator) buildMap(runs [][]Value, typeName string) {
	g.Printf("\n")
	g.declareNameVars(runs, typeName, "")
	g.Printf("\nvar _%s_map = map[%s]string{\n", typeName, typeName)
	n := 0
	for _, values := range runs {
		for _, value := range values {
			g.Printf("\t%s: _%s_name[%d:%d],\n", &value, typeName, n, n+len(value.name))
			n += len(value.name)
		}
	}
	g.Printf("}\n\n")
	g.Printf(stringMap, typeName)
}

// Argument to format is the type name.
const stringMap = `func (i %[1]s) String() string {
	if str, ok := _%[1]s_map[i]; ok {
		return str
	}
	return "%[1]s(" + strconv.FormatInt(int64(i), 10) + ")"
}
`
