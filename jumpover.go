package piscine

func JumpOver(str string) string {
	if len(str) >= 3 {
		s := ""
		for i := 2; i < len(str); i += 3 {
			s += string(str[i])
		}
		return s + "\n"
	}
	return "\n"
}
