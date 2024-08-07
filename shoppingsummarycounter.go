package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	TableMap := make(map[string]int)
	Table := SplitWhiteSpaces(str)
	for i, e := range Table {
		count := 1
		for j, ele := range Table {
			if i != j {
				if e == ele {
					count++
				}
			}
		}
		TableMap[e] = count
	}
	return TableMap
}
