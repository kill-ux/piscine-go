package piscine

func LoafOfBread(str string) string {
	if len(str) == 0 {
		return "\n"
	} else if len(str) < 5 {
		return "Invalid Output\n"
	}
	strString := ""
	count := 0
	for _, e := range str {
		if count == 5 {
			strString += " "
			count = 0
		} else if e != ' ' {
			count++
			strString += string(e)
		}
	}
	return strString + "\n"
}
