package wordcount

import "strings"

type Frequency map[string]int

func WordCount(phrase string) Frequency {
	freq := make(Frequency)

	alnumStart := -1
	alnumEnd := -1
	for i := range len(phrase) + 1 {
		var b byte
		if i < len(phrase) {
			b = phrase[i]
		} else {
			b = 0
		}

		if b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9' {
			if alnumStart == -1 {
				alnumStart = i
				alnumEnd = i + 1
			} else {
				alnumEnd = i + 1
			}
		} else if b != '\'' && alnumStart != -1 {
			word := strings.ToLower(phrase[alnumStart:alnumEnd])
			freq[word]++
			alnumStart = -1
		}
	}

	return freq
}
