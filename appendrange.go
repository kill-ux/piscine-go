package piscine

func AppendRange(min, max int) []int {
	tab := []int{}

	if min < max {
		for i := min; i < max; i++ {
			tab = append(tab, i)
		}
		return tab
	}
	return nil
}
