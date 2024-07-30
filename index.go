package piscine

func Index(s string, toFind string) int {
	if toFind != "" {
		nothing := 0
		for i := range s {
			if s[i] == toFind[0] {
				return i
			} else {
				nothing = -1
			}
		}
		return nothing
	}
	return 0
}
