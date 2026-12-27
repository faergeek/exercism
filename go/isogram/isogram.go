package isogram

func IsIsogram(word string) bool {
	freq := make([]int, 26)

	for i := 0; i < len(word); i++ {
		b := int(word[i])
		i := 255
		if b >= 'A' && b <= 'Z' {
			i = b - 'A'
		}

		if b >= 'a' && b <= 'z' {
			i = b - 'a'
		}

		if i < len(freq) {
			if freq[i] != 0 {
				return false
			}

			freq[i]++
		}
	}

	return true
}
