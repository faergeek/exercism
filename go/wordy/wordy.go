package wordy

import (
	"regexp"
	"strconv"
	"strings"
)

var bin = regexp.MustCompile(`^(.+) (plus|minus|multiplied by|divided by) (-?\d+)$`)

func eval(expr string) (int, bool) {
	if matches := bin.FindStringSubmatch(expr); len(matches) != 0 {
		n1, ok := eval(matches[1])
		if !ok {
			return 0, false
		}

		n2, ok := eval(matches[3])
		if !ok {
			return 0, false
		}

		switch matches[2] {
		case "plus":
			return n1 + n2, true
		case "minus":
			return n1 - n2, true
		case "multiplied by":
			return n1 * n2, true
		case "divided by":
			return n1 / n2, true
		default:
			return 0, false
		}
	}

	n, err := strconv.ParseInt(expr, 10, 32)
	if err != nil {
		return 0, false
	}

	return int(n), true
}

func Answer(question string) (int, bool) {
	if !strings.HasPrefix(question, "What is ") || !strings.HasSuffix(question, "?") {
		return 0, false
	}

	question = strings.TrimPrefix(question, "What is ")
	question = strings.TrimSuffix(question, "?")

	return eval(question)
}
