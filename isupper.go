package piscine

func IsUpper(s string) bool {
	count := 0
	for _, e := range s {
		if e >= 'A' && e <= 'Z' {
			count++
		} else {
			return false
		}
	}
	if count == len(s) {
		return true
	}
	return false
}
