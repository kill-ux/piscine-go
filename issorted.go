package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	for i, nbr := range tab {
		if i != len(a)-1 {
			if f(nbr, a[i+1]) > 0 {
				return false
			}
		}
	}
	return count
}
