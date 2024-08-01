package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	str := ""
	for _, v := range os.Args[1:] {
		str = v + " " + str
	}
	for _, e := range str {
		z01.PrintRune(rune(e))
		if e == ' ' {
			z01.PrintRune('\n')
		}
	}
}
