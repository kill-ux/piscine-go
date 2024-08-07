package piscine

func StringToIntSlice(str string) []int {
	if str != "" {
		Tab := []int{}
		for _, e := range str {
			Tab = append(Tab, int(e))
		}
		return Tab
	}
	return nil
}
