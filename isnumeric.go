package piscine

func IsNumeric(s string) bool {
	if s != "" {
		count := 0
		for _, e := range s {
			if e >= '0' && e <= '9' {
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
	return false
}
