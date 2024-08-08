package piscine

func LoafOfBread(str string) string {
	if len(str) == 0 {
		return "\n"
	} else if len(str) < 5 {
		return "Invalid Output\n"
	}

	var result string
	count := 0
	for i, e := range str {
		if e != ' ' {
			result += string(e)
			count++
		}
		if count == 5 && i != len(str)-1 {
			result += " "
			count = 0
		}
	}

	if result[len(result)-1] != '\n' {
		result += "\n"
	}

	return result
}
