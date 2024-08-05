package main

import (
	"github.com/01-edu/z01"
	"strconv"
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
	
	strA := strconv.Itoa(points.x)
	strB := strconv.Itoa(points.y)
	tab := []string{"x = ", strA, ", ", "y = ", strB}

	for _, str := range tab {
		for _, ch := range str {
			z01.PrintRune(ch)
		}
	}
	z01.PrintRune('\n')
}
