package piscine

func DescendAppendRange(max, min int) []int {
	tab := []int{}
	if min < max {
		for i := max; i > (max - min); i-- {
			tab = append(tab, i)
		}
		return tab
	}
	return tab
}
