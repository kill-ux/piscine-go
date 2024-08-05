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

	var digitsx []rune
	n := points.x
	for _, r := range "x = " {
		z01.PrintRune(r)
	}
	for n > 0 {
		digit := n % 10
		digitsx = append([]rune{rune('0' + digit)}, digitsx...)
		n /= 10
	}
	for _, r := range digitsx {
		z01.PrintRune(r)
	}
	for _, r := range ", y = " {
		z01.PrintRune(r)
	}
	n = points.y
	var digitsy []rune
	for n > 0 {
		digit := n % 10
		digitsy = append([]rune{rune('0' + digit)}, digitsy...)
		n /= 10
	}
	for _, r := range digitsy {
		z01.PrintRune(r)
	}
}
