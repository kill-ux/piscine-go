package piscine

func AdvancedSortWordArr(a []string, f func(a, b string) int) {
	for j := range a {
		for i := range a[:len(a)-j] {
			if i != len(a)-1 {
				if f(a[i+1], a[i]) < 0 {
					a[i+1], a[i] = a[i], a[i+1]
				}
			}
		}
	}
}
