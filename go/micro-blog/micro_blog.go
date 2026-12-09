package microblog

import "unicode/utf8"

func Truncate(phrase string) string {
	count := 0
	for i, r := range phrase {
		count++

		if count == 5 {
			return phrase[:i+utf8.RuneLen(r)]
		}
	}

	return phrase
}
