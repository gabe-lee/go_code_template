package main

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

/* PATTERNS

//LITERALS

true
false
"<utf8>"
'<utf8 codepoint>'
[0-9]+[.][0-9]+
-[0-9]+[.][0-9]+
-0b[0-1, _]+
-0o[0-7, _]+
-0x[0-F, _]+
[0-9]+
-[0-9]+
*/

type ExprOp uint8

const (
	EX_INVALID ExprOp = iota

	// UNARY

	EX_G_VAR   // $<var>
	EX_L_VAR   // $$<var>
	EX_NEGATE  // -<expr>
	EX_NOT     // !<expr>
	EX_BIT_NOT // ~<expr>
	EX_FLOAT   // float(<expr>)
	EX_CHAR    // char(<expr>)
	EX_UINT    // uint(<expr>)
	EX_INT     // int(<expr>)
	EX_BOOL    // bool(<expr>)
	EX_STR     // str(<expr>)
	EX_ABS     // abs(<expr>)
	EX_FLOOR   // floor(<expr>)
	EX_CEIL    // ceil(<expr>)
	EX_ROUND   // round(<expr>)
	EX_UPPER   // upper(<expr>)
	EX_LOWER   // lower(<expr>)
	EX_LEN     // len(<expr>)
	EX_CHARLEN // charlen(<expr>)

	//BINARY

	EX_ADD              // <expr> + <expr>
	EX_SUBTRACT         // <expr> - <expr>
	EX_DIVIDE           // <expr> / <expr>
	EX_MULTIPLY         // <expr> * <expr>
	EX_MODULO           // <expr> % <expr>
	EX_POWER            // <expr> ^^ <expr>
	EX_AND              // <expr> && <expr>
	EX_OR               // <expr> || <expr>
	EX_EQUAL            // <expr> == <expr>
	EX_NOT_EQUAL        // <expr> != <expr>
	EX_GREATER_THAN     // <expr> > <expr>
	EX_GREATER_OR_EQUAL // <expr> >= <expr>
	EX_LESS_THAN        // <expr> < <expr>
	EX_LESS_OR_EQUAL    // <expr> <= <expr>
	EX_BIT_AND          // <expr> & <expr>
	EX_BIT_OR           // <expr> | <expr>
	EX_BIT_XOR          // <expr> ^ <expr>
	EX_BIT_RSH          // <expr> >> <expr>
	EX_BIT_LSH          // <expr> << <expr>
	EX_APPEND           // <expr> ++ <expr>
	EX_REPEAT           // <expr> ** <expr>
	EX_INDEX            // <expr> [ <expr> ]
	EX_SLICE_START      // <expr> [>= <expr> ]
	EX_SLICE_AFTER      // <expr> [> <expr> ]
	EX_SLICE_END        // <expr> [<= <expr> ]
	EX_SLICE_BEFORE     // <expr> [< <expr> ]
	EX_MIN              // <expr> min <expr>
	EX_MAX              // <expr> max <expr>
)

type Expr struct {
	val    Value
	col    uint32
	row    uint32
	op     ExprOp
	valset bool
	opset  bool
	term   uint8
}

func (e Expr) OpInvalid() bool {
	return e.op == EX_INVALID
}
func (e Expr) ValInvalid() bool {
	return e.val.val_type == T_INVALID
}

func (e Expr) IsUnary() bool {
	return e.op < EX_ADD
}

type ExprStack struct {
	varmap          *VarMap
	root            Value
	stack           []Expr
	terminalStack   []byte
	commentTerminal []byte
	strCache        []string
	listCache       []uint64
	depth           uint64
	tempop          string
	file            string
	col             uint32
	row             uint32
	strict          bool
	scanner         bufio.Scanner
}

func (e *ExprStack) StartFrame(col uint32, row uint32) {
	e.stack = append(e.stack, Expr{
		col: col,
		row: row,
	})
}
func (e *ExprStack) StartFrameWithOp(op ExprOp, col uint32, row uint32) {
	e.stack = append(e.stack, Expr{
		op:    op,
		col:   col,
		row:   row,
		opset: true,
	})
}
func (e *ExprStack) CloseFrame(val Value) (valid bool) {
	if len(e.stack) == 1 {
		e.stack[0] = Expr{
			left:    val,
			hasleft: true,
		}
		valid = true
	} else {
		e.stack = e.stack[:len(e.stack)-1]
		valid = e.AddValue(val)
	}
	return
}

func (e *ExprStack) EvalUnary(op ExprOp, val Value, col uint32, row uint32) (result Value, valid bool) {
	switch op {
	case EX_G_VAR:
		var varName string
		varName, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
		result, valid = e.varmap.GetGlobal(varName)
		if !valid {
			LogError(e.tempop, e.file, col, row, "variable %s does not exist in this scope", varName)
			return
		}
		return
	case EX_L_VAR:
		var varName string
		varName, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
		result, valid = e.varmap.GetLocal(varName, e.depth)
		if !valid {
			LogError(e.tempop, e.file, col, row, "variable %s does not exist in this scope", varName)
			return
		}
		return
	case EX_NEGATE:
		switch val.val_type {
		case T_FLOAT:
			v := val.AsFloat()
			result.FromFloat(-v)
			valid = true
			return
		case T_UINT:
			if e.strict {
				LogError(e.tempop, e.file, col, row, "cannot negate en unsigned integer in strict mode")
				return
			}
			v := val.AsUint()
			if v > MAX_UINT_FOR_NEGATION {
				LogError(e.tempop, e.file, col, row, "uint %d > %d, cannot be negated", v, MAX_UINT_FOR_NEGATION)
				return
			}
			result.FromInt(-int64(v))
			valid = true
			return
		case T_INT:
			v := val.AsInt()
			if v == math.MinInt64 {
				LogError(e.tempop, e.file, col, row, "cannot negate an int with the minimum negative value: integer overflow")
				return
			}
			result.FromInt(-v)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "type %s cannot be arithmetic negated", TYPE_NAME[val.val_type])
			return
		}
	case EX_NOT:
		switch val.val_type {
		case T_BOOL:
			v := val.AsBool()
			result.FromBool(!v)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "type %s cannot be logically negated", TYPE_NAME[val.val_type])
			return
		}
	case EX_BIT_NOT:
		switch val.val_type {
		case T_UINT:
			v := val.AsUint()
			result.FromUint(^v)
			valid = true
			return
		case T_INT:
			v := val.AsInt()
			result.FromInt(^v)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "type %s cannot be bitwise inverted", TYPE_NAME[val.val_type])
			return
		}
	case EX_FLOAT:
		switch val.val_type {
		case T_UINT:
			v := val.AsUint()
			result.FromFloat(float64(v))
			valid = true
			return
		case T_CHAR:
			v := val.AsChar()
			result.FromFloat(float64(v))
			valid = true
			return
		case T_INT:
			v := val.AsInt()
			result.FromFloat(float64(v))
			valid = true
			return
		case T_FLOAT:
			result = val
			valid = true
			return
		case T_BOOL:
			v := val.AsBool()
			var vv float64 = 0.0
			if v {
				vv = 1.0
			}
			result.FromFloat(vv)
			valid = true
			return
		case T_STRING:
			var str string
			str, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
			if !valid {
				return
			}
			v, err := strconv.ParseFloat(str, 64)
			if err != nil {
				LogError(e.tempop, e.file, col, row, "error parsing float from '%s' : %s", str, err)
				return
			}
			result.FromFloat(v)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "cannot convert type %s to float", TYPE_NAME[val.val_type])
			return
		}
	case EX_UINT:
		switch val.val_type {
		case T_UINT:
			result = val
			valid = true
			return
		case T_CHAR:
			v := val.AsChar()
			result.FromUint(uint64(v))
			valid = true
			return
		case T_INT:
			v := val.AsInt()
			result.FromUint(uint64(v))
			valid = true
			return
		case T_FLOAT:
			v := val.AsFloat()
			result.FromUint(uint64(v))
			result = val
			valid = true
			return
		case T_BOOL:
			v := val.AsBool()
			var vv uint64 = 0
			if v {
				vv = 1
			}
			result.FromUint(vv)
			valid = true
			return
		case T_STRING:
			var str string
			str, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
			if !valid {
				return
			}
			v, err := strconv.ParseInt(str, 0, 64)
			if err != nil {
				LogError(e.tempop, e.file, col, row, "error parsing integer from '%s': %s", str, err)
				return
			}
			result.FromUint(uint64(v))
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "cannot convert type %s to uint", TYPE_NAME[val.val_type])
			return
		}
	case EX_INT:
		switch val.val_type {
		case T_UINT:
			v := val.AsUint()
			result.FromInt(int64(v))
			valid = true
			return
		case T_CHAR:
			v := val.AsChar()
			result.FromInt(int64(v))
			valid = true
			return
		case T_INT:
			result = val
			valid = true
			return
		case T_FLOAT:
			v := val.AsFloat()
			result.FromInt(int64(v))
			result = val
			valid = true
			return
		case T_BOOL:
			v := val.AsBool()
			var vv int64 = 0
			if v {
				vv = 1
			}
			result.FromInt(vv)
			valid = true
			return
		case T_STRING:
			var str string
			str, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
			if !valid {
				return
			}
			v, err := strconv.ParseInt(str, 0, 64)
			if err != nil {
				LogError(e.tempop, e.file, col, row, "error parsing integer from '%s': %s", str, err)
				return
			}
			result.FromInt(v)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "cannot convert type %s to int", TYPE_NAME[val.val_type])
			return
		}
	case EX_BOOL:
		switch val.val_type {
		case T_UINT, T_INT, T_FLOAT, T_CHAR:
			if e.strict && val.val != 0 && val.val != 1 {
				LogError(e.tempop, e.file, col, row, "cannot convert a value to a bool whose raw uint64 value does not strictly equal 0 or 1 in strict mode, got %d", val.val)
				return
			}
			result.FromBool(val.val != 0)
			valid = true
			return
		case T_BOOL:
			result = val
			valid = true
			return
		case T_STRING:
			var str string
			str, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
			if !valid {
				return
			}
			v, err := strconv.ParseBool(str)
			if err != nil {
				LogError(e.tempop, e.file, col, row, "error parsing bool from '%s': %s", str, err)
				return
			}
			result.FromBool(v)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "cannot convert type %s to bool", TYPE_NAME[val.val_type])
			return
		}
	case EX_STR:
		switch val.val_type {
		case T_UINT:
			v := val.AsUint()
			str := fmt.Sprintf("%d", v)
			result.FromStringUseExCache(str, &e.strCache)
			valid = true
			return
		case T_INT:
			v := val.AsInt()
			str := fmt.Sprintf("%d", v)
			result.FromStringUseExCache(str, &e.strCache)
			valid = true
			return
		case T_CHAR:
			v := val.AsChar()
			var b [4]byte
			n := utf8.EncodeRune(b[:], v)
			result.FromStringUseExCache(string(b[:n]), &e.strCache)
			valid = true
			return
		case T_FLOAT:
			v := val.AsFloat()
			str := fmt.Sprintf("%f", v)
			result.FromStringUseExCache(str, &e.strCache)
			valid = true
			return
		case T_BOOL:
			v := val.AsBool()
			var str string
			if v {
				str = "true"
			} else {
				str = "false"
			}
			result.FromStringUseExCache(str, &e.strCache)
			valid = true
			return
		case T_STRING:
			result = val
			valid = true
			return
		// case T_LIST:
		// //FIXME NOT IMPLEMENTED
		default:
			LogError(e.tempop, e.file, col, row, "cannot convert type %s to string", TYPE_NAME[val.val_type])
			return
		}
	case EX_CHAR:
		switch val.val_type {
		case T_UINT:
			v := val.AsUint()
			result.FromChar(rune(v))
			valid = true
			return
		case T_INT:
			v := val.AsInt()
			result.FromChar(rune(v))
			valid = true
			return
		case T_CHAR:
			result = val
			valid = true
			return
		case T_FLOAT:
			v := val.AsFloat()
			result.FromChar(rune(v))
			valid = true
			return
		case T_BOOL:
			v := val.AsBool()
			var r rune
			if v {
				r = rune('1')
			} else {
				r = rune('0')
			}
			result.FromChar(r)
			valid = true
			return
		case T_STRING:
			var str string
			str, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
			if !valid {
				return
			}
			r, n := utf8.DecodeRune([]byte(str))
			if n != len(str) {
				LogError(e.tempop, e.file, col, row, "cannot convert a string with byte-length %d to char", len(str))
				return
			}
			result.FromChar(r)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "cannot convert type %s to char", TYPE_NAME[val.val_type])
			return
		}
	case EX_ABS:
		switch val.val_type {
		case T_UINT:
			if e.strict {
				LogError(e.tempop, e.file, col, row, "cannot take the absolute value of an unsigned integer in strict mode")
				return
			}
			result = val
			valid = true
			return
		case T_INT:
			v := val.AsInt()
			if v == math.MinInt64 {
				LogError(e.tempop, e.file, col, row, "cannot negate an int with the minimum negative value: integer overflow")
				return
			}
			if v < 0 {
				v = -v
			}
			result.FromInt(v)
			valid = true
			return
		case T_FLOAT:
			v := val.AsFloat()
			v = math.Abs(v)
			result.FromFloat(v)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "type %s does not have an absolute value", TYPE_NAME[val.val_type])
			return
		}
	case EX_FLOOR:
		switch val.val_type {
		case T_UINT, T_INT:
			if e.strict {
				LogError(e.tempop, e.file, col, row, "cannot floor an integer in strict mode")
				return
			}
			result = val
			valid = true
			return
		case T_FLOAT:
			v := val.AsFloat()
			v = math.Floor(v)
			result.FromFloat(v)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "cannot floor a value of type %s", TYPE_NAME[val.val_type])
			return
		}
	case EX_CEIL:
		switch val.val_type {
		case T_UINT, T_INT:
			if e.strict {
				LogError(e.tempop, e.file, col, row, "cannot ceil an integer in strict mode")
				return
			}
			result = val
			valid = true
			return
		case T_FLOAT:
			v := val.AsFloat()
			v = math.Ceil(v)
			result.FromFloat(v)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "cannot ceil a value of type %s", TYPE_NAME[val.val_type])
			return
		}
	case EX_ROUND:
		switch val.val_type {
		case T_UINT, T_INT:
			if e.strict {
				LogError(e.tempop, e.file, col, row, "cannot round an integer in strict mode")
				return
			}
			result = val
			valid = true
			return
		case T_FLOAT:
			v := val.AsFloat()
			v = math.Round(v)
			result.FromFloat(v)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "cannot round a value of type %s", TYPE_NAME[val.val_type])
			return
		}
	case EX_UPPER:
		switch val.val_type {
		case T_STRING:
			var str string
			str, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
			if !valid {
				return
			}
			str = strings.ToUpper(str)
			result.FromStringUseExCache(str, &e.strCache)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "cannot string uppercase a value of type %s", TYPE_NAME[val.val_type])
			return
		}
	case EX_LOWER:
		switch val.val_type {
		case T_STRING:
			var str string
			str, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
			if !valid {
				return
			}
			str = strings.ToLower(str)
			result.FromStringUseExCache(str, &e.strCache)
			valid = true
			return
		default:
			LogError(e.tempop, e.file, col, row, "cannot string lowercase a value of type %s", TYPE_NAME[val.val_type])
			return
		}
	case EX_LEN:
		switch val.val_type {
		case T_STRING:
			var str string
			str, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
			if !valid {
				return
			}
			result.FromUint(uint64(len(str)))
			valid = true
			return
		// case T_LIST:
		// 	FIXME NOT IMPLEMENTED
		default:
			LogError(e.tempop, e.file, col, row, "cannot get length of a value of type %s", TYPE_NAME[val.val_type])
			return
		}
	case EX_CHARLEN:
		switch val.val_type {
		case T_STRING:
			var str string
			str, valid = val.AsString(e.varmap, e.strCache, e.tempop, e.file, e.col, e.row)
			if !valid {
				return
			}
			n := utf8.RuneCountInString(str)
			result.FromUint(uint64(n))
			valid = true
			return
		// case T_LIST:
		// 	FIXME NOT IMPLEMENTED
		default:
			LogError(e.tempop, e.file, col, row, "cannot get char-length of a value of type %s", TYPE_NAME[val.val_type])
			return
		}
	default:
		LogError(e.tempop, e.file, col, row, "invalid operation")
		return
	}
}

func (e *ExprStack) AddValue(val Value) (valid bool) {
	frame := &e.stack[len(e.stack)-1]
	if frame.hasleft && frame.hasright {
		return false
	} else if !frame.hasleft {
		frame.left = val
		return true
	} else {
		frame.right = val
		result, done, valid := frame.Eval()
		if !valid {
			return valid
		}
		if done {
			valid = e.CloseFrame(result)
		}
		return valid
	}
}

func (e *ExprStack) AddComma(val Value) (valid bool) {
	frame := &e.stack[len(e.stack)-1]
	if frame.hasop || (frame.hasc1 && frame.hasc2) {
		return false
	} else if frame.hasc1 {
		frame.op = frame.cOp2
		frame.hasc2 = true
		if frame.op == EX_INVALID {
			return false
		}
		result, done, valid := frame.Eval()
		if !valid {
			return valid
		}
		if done {
			valid = e.CloseFrame(result)
		}
		return valid
	} else {
		frame.op = frame.cOp1
		frame.hasc1 = true
		if frame.op == EX_INVALID {
			return false
		}
		result, done, valid := frame.Eval()
		if !valid {
			return valid
		}
		if done {
			valid = e.CloseFrame(result)
		}
		return valid
	}
}

// func (e *Expr) Eval() (resultVal Value, isDone bool, isValid bool) {
// 	switch e.op {
// 	case EX_INVALID:
// 		isValid = !e.hasop
// 		return
// 	case EX_ADD:
// 		if !e.hasright {
// 			isValid = true
// 			return
// 		} else if !e.hasleft {
// 			isValid = false
// 			return
// 		}

// 	}
// 	return
// }

func PromoteTypes(a Value, op ExprOp, b Value) (aa Value, bb Value, valid bool) {
	//CHECKPOINT
	return
}
