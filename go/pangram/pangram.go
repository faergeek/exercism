package pangram

func IsPangram(input string) bool {
	seen := make([]bool, 'z'-'a'+1)

	for i := 0; i < len(input); i++ {
		c := input[i]
		if c >= 'A' && c <= 'Z' {
			seen[c-'A'] = true
		}

		if c >= 'a' && c <= 'z' {
			seen[c-'a'] = true
		}
	}

	for _, s := range seen {
		if !s {
			return false
		}
	}

	return true
}
