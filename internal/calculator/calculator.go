package calculator

import "errors"

// ErrDivisionByZero is returned when Divide is called with a zero divisor.
var ErrDivisionByZero = errors.New("calculator: division by zero")

// Calc is a zero-field struct providing arithmetic operations on float64 values.
// The zero value is immediately usable — no constructor required.
type Calc struct{}

// Add returns a + b.
func (c *Calc) Add(a, b float64) float64 {
	return a + b
}

// Subtract returns a - b.
func (c *Calc) Subtract(a, b float64) float64 {
	return a - b
}

// Multiply returns a * b.
func (c *Calc) Multiply(a, b float64) float64 {
	return a * b
}

// Divide returns a / b. Returns ErrDivisionByZero if b is zero.
func (c *Calc) Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return a / b, nil
}
