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

	// Print x coordinate
	for _, r := range "x = " {
		z01.PrintRune(r)
	}

	// Handle x coordinate digits
	x := points.x
	if x == 0 {
		z01.PrintRune('0')
	} else {
		// Determine the number of digits in x
		digitsX := 0
		tempX := x
		for tempX > 0 {
			digitsX++
			tempX /= 10
		}

		// Create a slice to hold the digits
		digitRunesX := make([]rune, digitsX)

		// Fill the slice with digit runes from right to left
		indexX := digitsX - 1
		for x > 0 {
			digit := x % 10
			digitRunesX[indexX] = '0' + rune(digit)
			x /= 10
			indexX--
		}

		// Print the digits
		for _, r := range digitRunesX {
			z01.PrintRune(r)
		}
	}

	// Print y coordinate
	for _, r := range ", y = " {
		z01.PrintRune(r)
	}

	// Handle y coordinate digits
	y := points.y
	if y == 0 {
		z01.PrintRune('0')
	} else {
		// Determine the number of digits in y
		digitsY := 0
		tempY := y
		for tempY > 0 {
			digitsY++
			tempY /= 10
		}

		// Create a slice to hold the digits
		digitRunesY := make([]rune, digitsY)

		// Fill the slice with digit runes from right to left
		indexY := digitsY - 1
		for y > 0 {
			digit := y % 10
			digitRunesY[indexY] = '0' + rune(digit)
			y /= 10
			indexY--
		}

		// Print the digits
		for _, r := range digitRunesY {
			z01.PrintRune(r)
		}
	}
}
