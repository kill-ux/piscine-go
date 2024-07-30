package piscine

func ToUpper(s string) string {
	str := []rune(s)
	for i, e := range s {
		if e >= 'a' && e <= 'z' {
			str[i] = e - 32
		}
	}
	return string(str)
}
