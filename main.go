package main

import "fmt"

import cal "git.0lab.ir/aligh/testproject/internal/calculator"

// Calculator interface defined at the consumer site (not in the package).
type Calculator interface {
	Add(a, b float64) float64
	Subtract(a, b float64) float64
	Multiply(a, b float64) float64
	Divide(a, b float64) (float64, error)
}

// Compile-time interface check.
var _ Calculator = (*cal.Calc)(nil)

func main() {
	c := cal.Calc{}

	fmt.Println("Add:", c.Add(2, 3))
	fmt.Println("Subtract:", c.Subtract(5, 3))
	fmt.Println("Multiply:", c.Multiply(4, 3))

	result, err := c.Divide(10, 2)
	if err != nil {
		fmt.Println("Divide error:", err)
	} else {
		fmt.Println("Divide:", result)
	}

	// Division by zero
	_, err = c.Divide(10, 0)
	if err != nil {
		fmt.Println("Divide by zero error:", err)
	}
}
