package piscine

func IsLower(s string) bool {
	count := 0
	for _, e := range s {
		if e >= 'a' && e <= 'z' {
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
