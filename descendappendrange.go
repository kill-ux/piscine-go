package piscine

func DescendAppendRange(max, min int) []int {
	if min < max {
		tab := []int{}
		for i := max; i > (max - min); i-- {
			tab = append(tab, i)
		}
		return tab
	}
	return []int{}
}
