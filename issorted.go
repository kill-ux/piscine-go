package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	for i, _ := range a {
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
