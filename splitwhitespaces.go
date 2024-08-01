package piscine

func SplitWhiteSpaces(s string) []string {
	tab := []string{}
	str := ""
	if s != "" {
		for i, e := range s {
			if i == 0 && e == ' ' || i == len(s) && e == ' ' {
				continue
			}
			if i == len(s)-1 {
				str += string(e)
			}
			if e != ' ' && i != len(s)-1 && e != '\n' && e != '\t' {
				str += string(e)
			} else {
				if str != "" {
					tab = append(tab, str)
					str = ""
				}
			}
		}
	}
	return tab
}
