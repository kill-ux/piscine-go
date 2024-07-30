package piscine

func IsAlpha(s string) bool {
	count := 0
	for _, e := range s {
		if e >= 'a' && e <= 'z' || e >= 'A' && e <= 'Z' || e >= '0' && e <= '9' || e == ' ' {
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
