package piscine

func DescendAppendRange(max, min int) []int {
	tab := []int{}
	for i := max; i > min; i-- {
		tab = append(tab, i)
	}
	return tab
}
