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
		if count == 5 {
			if i != len(str)-2 {
				result += " "
			}
			count = 0
		} else if e != ' ' {
			count++
			result += string(e)
		}
	}

	if result[len(result)-1] != '\n' {
		result += "\n"
	}

	return result
}
