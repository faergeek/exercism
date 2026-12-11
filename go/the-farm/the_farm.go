package thefarm

import (
	"errors"
	"fmt"
)

func DivideFood(calc FodderCalculator, nCows int) (float64, error) {
	amount, err := calc.FodderAmount(nCows)
	if err != nil {
		return 0, err
	}

	factor, err := calc.FatteningFactor()
	if err != nil {
		return 0, err
	}

	return factor * amount / float64(nCows), nil
}

func ValidateInputAndDivideFood(calc FodderCalculator, nCows int) (float64, error) {
	if nCows <= 0 {
		return 0, errors.New("invalid number of cows")
	}

	return DivideFood(calc, nCows)
}

type InvalidCowsError struct {
	nCows   int
	message string
}

func (i *InvalidCowsError) Error() string {
	return fmt.Sprintf("%d cows are invalid: %s", i.nCows, i.message)
}

func ValidateNumberOfCows(nCows int) error {
	if nCows < 0 {
		return &InvalidCowsError{nCows: nCows, message: "there are no negative cows"}
	}

	if nCows == 0 {
		return &InvalidCowsError{nCows: nCows, message: "no cows don't need food"}
	}

	return nil
}
