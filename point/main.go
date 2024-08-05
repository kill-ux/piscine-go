package main

import (
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func intToStr(a int) string {
	str := ""
	for a != 0 {
		mod := a % 10
		a = a / 10
		str = string(mod+48) + str
	}
	return str
}

func printStr(a, b int) {
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	for _, e := range intToStr(a) {
		z01.PrintRune(e)
	}
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	for _, e := range intToStr(b) {
		z01.PrintRune(e)
	}
	z01.PrintRune('\n')
}

func main() {
	points := &point{}

	setPoint(points)
	printStr(points.x, points.y)
}
