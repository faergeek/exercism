package nthprime

import (
	"errors"
	"math"
)

// Nth returns the nth prime number. An error must be returned if the nth prime number can't be calculated ('n' is equal or less than zero)
func Nth(n int) (int, error) {
	if n < 1 {
		return 0, errors.New("n must be positive")
	}

	if n < 3 {
		return n + 1, nil
	}

	n -= 2
	for i := 5; ; i += 2 {
		rem := i % 6
		if rem != 1 && rem != 5 {
			continue
		}

		divides := false
		end := int(math.Sqrt(float64(i)))
		for j := 2; !divides && j <= end; j++ {
			divides = i%j == 0
		}

		if divides {
			continue
		}

		n--

		if n == 0 {
			return i, nil
		}
	}
}
