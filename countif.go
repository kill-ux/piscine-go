package piscine

func CountIf(f func(string) bool, tab []string) int {
    count := 0
    for _, nbr := range a {
		if f(nbr) == true {
			count++
		}
	}
	return count
}
