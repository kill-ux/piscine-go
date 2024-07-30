package piscine

func ToLower(s string) string {
	str := []rune(s)
	for i, e := range s {
		if e >= 'A' && e <= 'Z' {
			str[i] = e + 32
		}
	}
	return string(str)
}
