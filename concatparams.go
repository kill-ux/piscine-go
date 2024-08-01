package piscine

func ConcatParams(args []string) string {
	str := ""
	for i, e := range args {
		str += e
		if i != len(args)-1 {
			str += "\n"
		}
	}
	return str
}
