package piscine

func BasicAtoi(s string) int {
	num := 0
	for _, element := range s {
		basic := int(element - '0')
		num = num*10 + basic
	}
	return num
}
