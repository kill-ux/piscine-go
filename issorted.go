package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	cas1 := true
	cas2 := true
	for i := 0; i < len(a)-1; i++ {
		if f(a[i], a[i+1]) < 0 {
			cas1 = false
		}
		if f(a[i], a[i+1]) > 0 {
			cas2 = false
		}
	}
	return cas1 || cas2
}
