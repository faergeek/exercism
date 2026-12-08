package robotname

import (
	"errors"
	"math/rand"
)

var taken = make(map[string]bool)

type Robot struct {
	name string
}

func randLetter() byte {
	return byte(rand.Intn('Z'-'A'+1)) + 'A'
}

func randDigit() byte {
	return byte(rand.Intn('9'-'0'+1)) + '0'
}

func generateName() string {
	return string([]byte{
		randLetter(), randLetter(),
		randDigit(), randDigit(), randDigit(),
	})
}

func (r *Robot) Name() (string, error) {
	if r.name != "" {
		return r.name, nil
	}

	if len(taken) >= 26*26*10*10*10 {
		return "", errors.New("All names are already taken")
	}

	newName := generateName()
	for taken[newName] {
		newName = generateName()
	}

	taken[newName] = true
	r.name = newName

	return r.name, nil
}

func (r *Robot) Reset() {
	r.name = ""
}
