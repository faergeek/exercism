package isogram

func IsIsogram(word string) bool {
	freq := make([]int, 26)

	for i := 0; i < len(word); i++ {
		b := word[i]
		if b >= 'A' && b <= 'Z' {
			freq[b-'A']++
		}

		if b >= 'a' && b <= 'z' {
			freq[b-'a']++
		}
	}

	for _, n := range freq {
		if n > 1 {
			return false
		}
	}

	return true
}
