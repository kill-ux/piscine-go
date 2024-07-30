package piscine

func AlphaCount(s string) int {
	count := 0
	for _, e := range s {
		if (e >= 'A' && e <= 'Z') || (e >= 'a' && e <= 'z') {
			count++
		}
	}
	return count
}
