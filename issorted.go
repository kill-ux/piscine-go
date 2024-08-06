package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	for i := 0; i < len(a); i++ {
		if a[0] < a[1] {
			if i != len(a)-1 {
				if f(a[i], a[i+1]) > 0 {
					return false
				}
			}
		} else {
			if i != len(a)-1 {
				if f(a[i], a[i+1]) < 0 {
					return false
				}
			}
		}
	}
	return true
}
