package piscine

import "github.com/01-edu/z01"

func PrintWordsTables(a []string) {
	for _, e := range ConcatParams(a) {
		z01.PrintRune(rune(e))
	}
	z01.PrintRune('\n')
}
