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

// Helper function to convert an integer to a string representation
func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	
	digits := []rune{}
	for n > 0 {
		digits = append([]rune{rune('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func main() {
	points := &point{}
	setPoint(points)

	// Printing x = followed by the value of x
	for _, r := range "x = " {
		z01.PrintRune(r)
	}
	xStr := intToStr(points.x)
	for _, r := range xStr {
		z01.PrintRune(r)
	}

	// Printing , y = followed by the value of y
	for _, r := range ", y = " {
		z01.PrintRune(r)
	}
	yStr := intToStr(points.y)
	for _, r := range yStr {
		z01.PrintRune(r)
	}
}
