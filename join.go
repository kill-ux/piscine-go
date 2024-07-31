package piscine

func Join(strs []string, sep string) string {
	str := ""
	for i, e := range strs {
		str += e
		if i != len(strs)-1 {
			str += sep
		}
	}
	return str
}
