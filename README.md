# cppl
### Comment Pre-Processing Language
A code generation tool that transforms native language files with special comment commands into generated files 

```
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
```

```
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
```
