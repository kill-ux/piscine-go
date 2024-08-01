package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	tab := os.Args[1:]

	for j := 1; j < len(tab); j++ {
		for i := 0; i < len(tab)-j; i++ {
			if tab[i] > tab[i+1] {
				min := tab[i+1]
				tab[i+1] = tab[i]
				tab[i] = min
			}
		}
	}

	for _, v := range tab {
		for _, i := range v {
			z01.PrintRune(i)
		}
		z01.PrintRune('\n')
	}
}
