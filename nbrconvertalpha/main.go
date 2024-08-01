package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	tab := os.Args[1:]

	upper := 48

	if tab[0] == "--upper" {
		upper = 16
	}

	for _, v := range tab {
		if len(v) == 1 {
			for _, i := range v {
				z01.PrintRune(i + rune(upper))
			}
		} else {
			over := (v[0]-48)*10 + (v[1] - 48)
			if over <= 26 {
				z01.PrintRune(rune(((v[0] - 48) * 10) + (v[1] - 48) + 48 + byte(upper)))
			} else if upper == 48 {
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}
