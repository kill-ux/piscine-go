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

	var digitsx []int
	n := points.x
	for _, r := range "x = " {
		z01.PrintRune(r)
	}
	for n != 0 {
		digit := n % 10
		digitsx = append(digitsx, '0'+digit)
		n /= 10
	}
	for _, r := range digitsx {
		z01.PrintRune(rune(r))
	}
	for _, r := range ", y = " {
		z01.PrintRune(r)
	}
	n = points.y
	var digitsy []int
	for n != 0 {
		digit := n % 10
		digitsy = append(digitsx, '0'+digit)
		n /= 10
	}
	for _, r := range digitsy {
		z01.PrintRune(rune(r))
	}
}
