package piscine

import (
	"strconv"

	"github.com/01-edu/z01"
)

func PrintNbr(n int) {
	result := strconv.Itoa(n)
    for i := 0; i < len(result); i++ {
		z01.PrintRune(rune(result[i]))
	}
	z01.PrintRune('\n')
}
