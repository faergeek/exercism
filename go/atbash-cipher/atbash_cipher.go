package atbashcipher

func Atbash(s string) string {
	groups := 0
	result := make([]byte, 0, 64)
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b >= 'A' && b <= 'Z' {
			b = 'z' - (b - 'A')
		} else if b >= 'a' && b <= 'z' {
			b = 'z' - (b - 'a')
		} else if b < '0' || b > '9' {
			continue
		}

		l := len(result)
		if l != 0 && (l-groups)%5 == 0 {
			groups++
			result = append(result, ' ')
		}

		result = append(result, b)
	}

	return string(result)
}
