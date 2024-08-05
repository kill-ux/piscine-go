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
	for _, r := range "x = " {
		z01.PrintRune(r)
	}

	x := points.x
	digitsX := 0
	tempX := x
	for tempX > 0 {
		digitsX++
		tempX /= 10
	}

	digitRunesX := make([]rune, digitsX)

	indexX := digitsX - 1
	for x > 0 {
		digit := x % 10
		digitRunesX[indexX] = '0' + rune(digit)
		x /= 10
		indexX--
	}

	for _, r := range digitRunesX {
		z01.PrintRune(r)
	}

	for _, r := range ", y = " {
		z01.PrintRune(r)
	}

	y := points.y
	digitsY := 0
	tempY := y
	for tempY > 0 {
		digitsY++
		tempY /= 10
	}

	digitRunesY := make([]rune, digitsY)

	indexY := digitsY - 1
	for y > 0 {
		digit := y % 10
		digitRunesY[indexY] = '0' + rune(digit)
		y /= 10
		indexY--
	}
	for _, r := range digitRunesY {
		z01.PrintRune(r)
	}
}
