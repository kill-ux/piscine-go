package piscine

func ReverseMenuIndex(menu []string) []string {
	slice := make([]string, len(menu))
	for j := len(menu) - 1; j >= 0; j-- {
		slice[len(menu)-j-1] = menu[j]
	}
	return slice
}
