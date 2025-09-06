package calculator

import "fmt"

type Calculator interface {
	Calc(expr string) (float64, error)
}

type Operator rune

var (
	Minus    Operator = '-'
	Plus     Operator = '+'
	Divide   Operator = '/'
	Multiply Operator = '*'
)

func (o Operator) Valid() bool {
	switch o {
	case Minus, Plus, Divide, Multiply:
		return true
	default:
		return false
	}
}

func ParseOperator(s string) (Operator, error) {
	if len(s) != 1 {
		return 0, fmt.Errorf("invalid operator %q", s)
	}
	switch s[0] {
	case '+':
		return Plus, nil
	case '-':
		return Minus, nil
	case '*':
		return Multiply, nil
	case '/':
		return Divide, nil
	default:
		return 0, fmt.Errorf("invalid operator %q", s)
	}
}

func (o Operator) Eval(a, b float64) (float64, error) {
	switch o {
	case Minus:
		return a - b, nil
	case Plus:
		return a + b, nil
	case Multiply:
		return a * b, nil
	case Divide:
		if b == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return a / b, nil
	}
	return 0, fmt.Errorf("invalid Operator")
}

type ExprFormat string

var (
	Postfix ExprFormat = "postfix"
)

func NewCalculator(format ExprFormat) (Calculator, error) {
	switch format {
	case Postfix:
		return &PostfixCalculator{}, nil
	}
	return nil, fmt.Errorf("invalid expression format")
}
