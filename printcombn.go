package piscine

import (
	"github.com/01-edu/z01"
)

func printCombNRecursive(n int, current string, start int) {
	if n == 0 {
		for nbr := 0; nbr < len(current); nbr++ {
			z01.PrintRune(rune(current[nbr]))
		}
		if current != "" {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
		return
	}
	for i := start; i <= 9; i++ {
		printCombNRecursive(n-1, current+string('0'+i), i+1)
	}
}

func PrintCombN(n int) {
	printCombNRecursive(n, "", 0)
	z01.PrintRune('\n')
}
