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

	EX_END
)

type ExprStack struct {
	stack []Expr
}

func (e *ExprStack) OpenFrame(comma1 ExprOp, comma2 ExprOp) {
	e.stack = append(e.stack, Expr{
		cOp1: comma1,
		cOp2: comma2,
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

type Expr struct {
	left     Value
	right    Value
	op       ExprOp
	cOp1     ExprOp
	cOp2     ExprOp
	hasleft  bool
	hasright bool
	hasop    bool
	hasc1    bool
	hasc2    bool
}

func (e *Expr) Eval() (resultVal Value, isDone bool, isValid bool) {
	switch e.op {
	case EX_INVALID:
		isValid = !e.hasop
		return
	case EX_ADD:
		if !e.hasright {
			isValid = true
			return
		} else if !e.hasleft {
			isValid = false
			return
		}

	}
	return
}

func PromoteTypes(a Value, op ExprOp, b Value) (aa Value, bb Value, valid bool) {
	//CHECKPOINT
	return
}
