package piscine

func Unmatch(a []int) int {
	for _, e := range a {
		count := 0
		for _, element := range a {
			if e == element {
				count++
				if count == 2 {
					break
				}
			}
		}
		if count == 1 {
			return e
		}
	}
	return -1
}
