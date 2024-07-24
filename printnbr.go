package piscine

import (
	"github.com/01-edu/z01"
)

func PrintNbr(n int) {
	num := n
	moin := num
	result := ""
	for num != 0 {
		m := num % 10
		if m < 0 {
			m = -m
		}
		str := string('0' + m)
		result = str + result
		num = num / 10
	}
	if moin < 0 {
		z01.PrintRune('-')
	}
	for i := 0; i < len(result); i++ {
		z01.PrintRune(rune(result[i]))
	}
	z01.PrintRune('\n')
}
