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

func main() {
	points := &point{}
	setPoint(points)
	strA := ""
	a := points.x
	for a != 0 {
		mod := a % 10
		a = a / 10
		strA = string(mod+48) + strA
	}
	a = points.y
	strB := ""
	for a != 0 {
		mod := a % 10
		a = a / 10
		strB = string(mod+48) + strB
	}
	tab := []string{"x = ", strA, ", ", "y = ", strB}

	for _, str := range tab {
		for _, ch := range str {
			z01.PrintRune(ch)
		}
	}
	z01.PrintRune('\n')
}
