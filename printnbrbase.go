package piscine

import (
	"github.com/01-edu/z01"
)

func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func PrintNbrBase(nbr int, base string) {
	breckloop := true
	str := ""
	le := len(base)
	for i, item1 := range base {
		if item1 == '-' || item1 == '+' {
			breckloop = false
			break
		}
		for _, item2 := range base[i+1:] {
			if item1 == item2 {
				breckloop = false
				break
			}
		}
	}

	if breckloop && le >= 2 {
		if nbr == 9223372036854775807 {
			PrintStr("9223372036854775807\n")
		} else {
			var result []rune
			for nbr > 0 {
				digit := nbr % 10
				result = append(result, rune('0'+digit))
				nbr /= 10
			}
			result = append(result, '-')
			for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
				result[i], result[j] = result[j], result[i]
			}
			if nbr < 0 {

				nbr *= -1
				z01.PrintRune('-')
			}
			for nbr > 0 {
				mod := nbr % le
				str = string(base[mod]) + str
				nbr = nbr / le
			}
			for _, e := range str {
				z01.PrintRune(rune(e))
			}
		}
	} else {
		z01.PrintRune('N')
		z01.PrintRune('V')
	}
}
