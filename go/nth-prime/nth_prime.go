package nthprime

import (
	"errors"
)

// Nth returns the nth prime number. An error must be returned if the nth prime number can't be calculated ('n' is equal or less than zero)
func Nth(n int) (int, error) {
	if n < 1 {
		return 0, errors.New("n must be positive")
	}

	if n == 1 {
		return 2, nil
	}

	if n == 2 {
		return 3, nil
	}

	n -= 2
outer:
	for i := 4; ; i++ {
		if i%2 == 0 || i%3 == 0 {
			continue
		}

		rem := i % 6
		if rem != 1 && rem != 5 {
			continue
		}

		for j := 2; j < i/2; j++ {
			if i%j == 0 {
				continue outer
			}
		}

		n--

		if n == 0 {
			return i, nil
		}
	}
}
