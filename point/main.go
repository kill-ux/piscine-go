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
	if x == 0 {
		z01.PrintRune('0')
	} else {
		digitsX := 0
		tempX := x
		for tempX > 0 {
			digitsX++
			tempX /= 10
		}

		digitRunesX := [10]rune{}
		indexX := digitsX - 1

		for x > 0 {
			digit := x % 10
			var runeDigit rune
			switch digit {
			case 0:
				runeDigit = '0'
			case 1:
				runeDigit = '1'
			case 2:
				runeDigit = '2'
			case 3:
				runeDigit = '3'
			case 4:
				runeDigit = '4'
			case 5:
				runeDigit = '5'
			case 6:
				runeDigit = '6'
			case 7:
				runeDigit = '7'
			case 8:
				runeDigit = '8'
			case 9:
				runeDigit = '9'
			}
			digitRunesX[indexX] = runeDigit
			x /= 10
			indexX--
		}

		for i := 0; i < digitsX; i++ {
			z01.PrintRune(digitRunesX[i])
		}
	}

	for _, r := range ", y = " {
		z01.PrintRune(r)
	}

	y := points.y
	if y == 0 {
		z01.PrintRune('0')
	} else {
		digitsY := 0
		tempY := y
		for tempY > 0 {
			digitsY++
			tempY /= 10
		}

		digitRunesY := [10]rune{}
		indexY := digitsY - 1

		for y > 0 {
			digit := y % 10
			var runeDigit rune
			switch digit {
			case 0:
				runeDigit = '0'
			case 1:
				runeDigit = '1'
			case 2:
				runeDigit = '2'
			case 3:
				runeDigit = '3'
			case 4:
				runeDigit = '4'
			case 5:
				runeDigit = '5'
			case 6:
				runeDigit = '6'
			case 7:
				runeDigit = '7'
			case 8:
				runeDigit = '8'
			case 9:
				runeDigit = '9'
			}
			digitRunesY[indexY] = runeDigit
			y /= 10
			indexY--
		}

		// Print the digits
		for i := 0; i < digitsY; i++ {
			z01.PrintRune(digitRunesY[i])
		}
	}
}
