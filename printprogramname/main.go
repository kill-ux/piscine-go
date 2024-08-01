package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	str := ""
	arg := []rune(os.Args[0])
	for i := len(arg) - 1; i >= 0; i-- {
		if arg[i] == '/' {
			break
		}
		str = string(arg[i]) + str
	}
	for _, v := range str {
		z01.PrintRune(rune(v))
	}
	z01.PrintRune('\n')
}
