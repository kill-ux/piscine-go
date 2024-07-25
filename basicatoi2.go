package piscine

func BasicAtoi2(s string) int {
	num := 0
	for _, element := range s {
		if element < '0' || element > '9' {
			return 0
		}
		basic := int(element - '0')
		num = num*10 + basic
	}
	return num
}
