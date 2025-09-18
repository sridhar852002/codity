// Sample Go file for testing Function Extractor
// Demonstrates various Go constructs including functions, structs, and imports.

package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

// Person represents a person with name and age
type Person struct {
	Name string
	Age  int
}

// String implements the Stringer interface
func (p Person) String() string {
	return fmt.Sprintf("%s is %d years old", p.Name, p.Age)
}

// GetAge returns the person's age
func (p Person) GetAge() int {
	return p.Age
}

// IsAdult checks if the person is an adult
func (p Person) IsAdult() bool {
	return p.Age >= 18
}

// Calculator represents a simple calculator
type Calculator struct {
	history []string
}

// NewCalculator creates a new calculator instance
func NewCalculator() *Calculator {
	return &Calculator{
		history: make([]string, 0),
	}
}

// Add adds two numbers
func (c *Calculator) Add(a, b float64) float64 {
	result := a + b
	c.history = append(c.history, fmt.Sprintf("%.2f + %.2f = %.2f", a, b, result))
	return result
}

// Subtract subtracts two numbers
func (c *Calculator) Subtract(a, b float64) float64 {
	result := a - b
	c.history = append(c.history, fmt.Sprintf("%.2f - %.2f = %.2f", a, b, result))
	return result
}

// Multiply multiplies two numbers
func (c *Calculator) Multiply(a, b float64) float64 {
	result := a * b
	c.history = append(c.history, fmt.Sprintf("%.2f * %.2f = %.2f", a, b, result))
	return result
}

// Divide divides two numbers
func (c *Calculator) Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	result := a / b
	c.history = append(c.history, fmt.Sprintf("%.2f / %.2f = %.2f", a, b, result))
	return result, nil
}

// GetHistory returns the calculation history
func (c *Calculator) GetHistory() []string {
	return c.history
}

// ClearHistory clears the calculation history
func (c *Calculator) ClearHistory() {
	c.history = make([]string, 0)
}

// AdvancedCalculator represents an advanced calculator with more operations
type AdvancedCalculator struct {
	*Calculator
}

// NewAdvancedCalculator creates a new advanced calculator
func NewAdvancedCalculator() *AdvancedCalculator {
	return &AdvancedCalculator{
		Calculator: NewCalculator(),
	}
}

// Power calculates a raised to the power of b
func (ac *AdvancedCalculator) Power(a, b float64) float64 {
	result := math.Pow(a, b)
	ac.history = append(ac.history, fmt.Sprintf("%.2f ^ %.2f = %.2f", a, b, result))
	return result
}

// Sqrt calculates the square root of a number
func (ac *AdvancedCalculator) Sqrt(a float64) (float64, error) {
	if a < 0 {
		return 0, fmt.Errorf("cannot calculate square root of negative number")
	}
	result := math.Sqrt(a)
	ac.history = append(ac.history, fmt.Sprintf("sqrt(%.2f) = %.2f", a, result))
	return result, nil
}

// Factorial calculates the factorial of a number
func (ac *AdvancedCalculator) Factorial(n int) (int, error) {
	if n < 0 {
		return 0, fmt.Errorf("cannot calculate factorial of negative number")
	}
	if n == 0 || n == 1 {
		return 1, nil
	}
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	ac.history = append(ac.history, fmt.Sprintf("%d! = %d", n, result))
	return result, nil
}

// MathOperations interface defines mathematical operations
type MathOperations interface {
	Add(a, b float64) float64
	Subtract(a, b float64) float64
	Multiply(a, b float64) float64
	Divide(a, b float64) (float64, error)
}

// ProcessNumbers processes a slice of numbers
func ProcessNumbers(numbers []float64, operation func(float64, float64) float64) []float64 {
	result := make([]float64, len(numbers))
	for i, num := range numbers {
		result[i] = operation(num, 2.0) // Example: multiply by 2
	}
	return result
}

// ParseFloat safely parses a string to float64
func ParseFloat(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}

// FormatFloat formats a float64 to string with 2 decimal places
func FormatFloat(f float64) string {
	return fmt.Sprintf("%.2f", f)
}

// main is the entry point of the program
func main() {
	fmt.Println("Go Calculator Demo")
	
	// Create a person
	person := Person{Name: "Alice", Age: 25}
	fmt.Println(person)
	fmt.Printf("Is adult: %t\n", person.IsAdult())
	
	// Create a calculator
	calc := NewCalculator()
	
	// Perform some calculations
	result1 := calc.Add(10, 5)
	fmt.Printf("10 + 5 = %.2f\n", result1)
	
	result2 := calc.Multiply(3, 4)
	fmt.Printf("3 * 4 = %.2f\n", result2)
	
	// Create an advanced calculator
	advCalc := NewAdvancedCalculator()
	
	// Perform advanced calculations
	powerResult := advCalc.Power(2, 3)
	fmt.Printf("2^3 = %.2f\n", powerResult)
	
	sqrtResult, err := advCalc.Sqrt(16)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("sqrt(16) = %.2f\n", sqrtResult)
	}
	
	// Process some numbers
	numbers := []float64{1, 2, 3, 4, 5}
	processed := ProcessNumbers(numbers, func(a, b float64) float64 {
		return a * b
	})
	fmt.Printf("Processed numbers: %v\n", processed)
	
	// Print history
	fmt.Println("\nCalculation History:")
	for _, entry := range calc.GetHistory() {
		fmt.Println(entry)
	}
}
