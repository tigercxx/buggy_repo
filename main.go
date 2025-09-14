package main

import (
	"fmt"
	"math"
)

// Calculator provides basic arithmetic operations
type Calculator struct{}

// Add performs addition
func (c *Calculator) Add(a, b float64) float64 {
	return a + b
}

// Subtract performs subtraction
func (c *Calculator) Subtract(a, b float64) float64 {
	return a - b
}

// Multiply performs multiplication
func (c *Calculator) Multiply(a, b float64) float64 {
	return a * b
}

// Divide performs division
func (c *Calculator) Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// ComplexCalculation performs a complex calculation with a bug
func (c *Calculator) ComplexCalculation(x, y float64) float64 {
	// This function has a deliberate bug for testing purposes
	result := c.Add(x, y) * 2
	// Bug: should be + 1, but we're subtracting 1
	return result - 1
}

// Power calculates x raised to the power of y
func (c *Calculator) Power(x, y float64) float64 {
	return math.Pow(x, y)
}

func main() {
	calc := &Calculator{}

	fmt.Println("Calculator Demo")
	fmt.Printf("5 + 3 = %.2f\n", calc.Add(5, 3))
	fmt.Printf("5 - 3 = %.2f\n", calc.Subtract(5, 3))
	fmt.Printf("5 * 3 = %.2f\n", calc.Multiply(5, 3))

	result, err := calc.Divide(10, 2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}

	fmt.Printf("Complex calculation (2, 3) = %.2f\n", calc.ComplexCalculation(2, 3))
}
