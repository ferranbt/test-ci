// Package mathutil provides small arithmetic helpers used to exercise CI.
package mathutil

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}

// Multiply returns the product of a and b.
func Multiply(a, b int) int {
	return a * b
}

// IsEven reports whether n is even.
func IsEven(n int) bool {
	return n%2 == 0
}
