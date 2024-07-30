package piscine

func NRune(s string, n int) rune {
	if n < 0 {
		return '\x00'
	} else if n <= len(s) {
		return []rune(s)[n-1]
	}
	return '\x00'
}
