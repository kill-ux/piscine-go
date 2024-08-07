package piscine

func StringToIntSlice(str string) []int {
	Tab := []int{}
	for _, e := range str {
		Tab = append(Tab, int(e))
	}
	return Tab
}
