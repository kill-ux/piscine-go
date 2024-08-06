package main

import (
	"github.com/01-edu/z01"
)

type IntToString struct {
	Value int
}

func (its IntToString) ToString() string {
	const maxDigits = 10
	if its.Value == 0 {
		return "0"
	}
	digits := [maxDigits]rune{}
	i := 0
	for its.Value > 0 {
		digits[i] = rune('0' + its.Value%10)
		its.Value /= 10
		i++
	}
	for j := 0; j < i/2; j++ {
		digits[j], digits[i-1-j] = digits[i-1-j], digits[j]
	}
	return string(digits[:i])
}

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
	x := IntToString{Value: points.x}
	y := IntToString{Value: points.y}

	strX := x.ToString()
	strY := y.ToString()
	
	str := "x = " + strX + ", y = " + strY
	for _, r := range str {
		z01.PrintRune(r)
	}
	
	z01.PrintRune('\n') 
}
