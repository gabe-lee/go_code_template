package main

type ExprOp uint8

const (
	EX_INVALID ExprOp = iota

	EX_INIT        // @
	EX_G_VAR       // $
	EX_L_VAR       // $$
	EX_ADD         // +
	EX_SUB         // -
	EX_DIV         // /
	EX_MUL         // *
	EX_MOD         // %
	EX_POW         // ^^
	EX_AND         // &&
	EX_OR          // ||
	EX_EQ          // ==
	EX_NE          // !=
	EX_GT          // >
	EX_GTE         // >=
	EX_LT          // <
	EX_LTE         // <=
	EX_NOT         // !
	EX_BIT_AND     // &
	EX_BIT_OR      // |
	EX_BIT_XOR     // ^
	EX_BIT_NOT     // ~
	EX_BIT_RSH     // >>
	EX_BIT_LSH     // <<
	EX_APPEND      // ++
	EX_REPEAT      // **
	EX_OPEN_PAREN  // (
	EX_CLOSE_PAREN // )
	EX_OPEN_BRACK  // [
	EX_CLOSE_BRACK // ]
	EX_COLON       // :
	EX_COMMA       // ,
)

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
