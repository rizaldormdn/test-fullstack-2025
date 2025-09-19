package factorial

import (
	"errors"
	"math"
)

var (
	// ErrNegativeInput indicates negative input which is invalid
	ErrNegativeInput = errors.New("input tidak boleh negatif")
)

// Divide calculates ceil(n! / 2^n)
func Divide(n int) (int64, error) {
	if n < 0 {
		return 0, ErrNegativeInput
	}

	// Calculate factorial
	factorial := int64(1)
	for i := 2; i <= n; i++ {
		factorial *= int64(i)
	}

	// Calculate 2^n using bit shifting
	powerOfTwo := int64(1) << uint(n)

	// Calculate division and round up
	result := float64(factorial) / float64(powerOfTwo)
	return int64(math.Ceil(result)), nil
}
