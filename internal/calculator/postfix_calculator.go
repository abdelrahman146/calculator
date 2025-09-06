package calculator

import (
	"fmt"
	"strconv"
	"strings"
)

type PostfixCalculator struct{}

func (c *PostfixCalculator) Calc(expr string) (float64, error) {
	if len(expr) < 3 {
		return 0, fmt.Errorf("invalid expression")
	}
	expr = strings.TrimSpace(expr)
	stack := make([]float64, 0)
	for _, token := range strings.Fields(expr) {
		if val, err := strconv.ParseFloat(token, 64); err == nil {
			stack = append(stack, val)
			continue
		}
		op, err := ParseOperator(token)
		if err != nil {
			return 0, err
		}
		if len(stack) < 2 {
			return 0, fmt.Errorf("unable to evaluate incorrect expression")
		}
		b := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		a := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		val, err := op.Eval(a, b)
		if err != nil {
			return 0, err
		}
		stack = append(stack, val)
	}
	if len(stack) != 1 {
		return 0, fmt.Errorf("unable to evaluate incorrect expression")
	}
	return stack[0], nil
}
