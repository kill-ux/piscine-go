package piscine

func IsPrintable(s string) bool {
	if s != "" {
		count := 0
		for _, e := range s {
			if e >= 32 && e <= 126 {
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
