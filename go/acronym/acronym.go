// Package acronym provides functions for working with acronyms.
package acronym

// Abbreviate a phrase s and returns an acronym for it.
func Abbreviate(s string) string {
	buf := make([]byte, 0, 16)

	insideWord := false
	for i := 0; i < len(s); i++ {
		c := s[i]

		if insideWord {
			if c == ' ' || c == '-' {
				insideWord = false
			}
		} else {
			if c >= 'a' && c <= 'z' {
				c = c - 'a' + 'A'
			}

			if c >= 'A' && c <= 'Z' {
				buf = append(buf, c)
				insideWord = true
			}
		}
	}

	return string(buf)
}
