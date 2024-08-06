package piscine

func Any(f func(string) bool, a []string) bool {
	for _, nbr := range a {
		if f(nbr) == true {
			return true
		}
	}
	return false
}
