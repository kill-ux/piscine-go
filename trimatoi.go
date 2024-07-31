package piscine

func TrimAtoi(s string) int {
	str := ""

	if s != "" {
		for _, e := range s {
			if e == '-' && len(str) == 0 {
				str += "-"
				if e >= '0' && e <= '9' {
					str += string(e)
				}
			} else if e >= '0' && e <= '9' {
				str += string(e)
			}
		}
	}

	num := 0
	sign := 1
	for _, element := range str {
		if element == '-' {
			sign = -1
			continue
		}
		basic := int(element - '0')
		num = num*10 + basic
	}
	return num * sign
}
