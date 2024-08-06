package piscine

func Map(f func(int) bool, a []int) []bool {
	Tab := []bool{}
	for _, nbr := range a {
		Tab = append(Tab, f(nbr))
	}
	return Tab
}
