package main

import (
	"fmt"

	"github.com/01-edu/z01"
)

func PrintRune(arr [8]int) {
	for _, e := range arr {
		z01.PrintRune(rune(e + 48))
	}
	z01.PrintRune('\n')
}

func Solve(row int, TabJ map[int]bool, TabJplusI map[int]bool, TabJmoinI map[int]bool, result [8]int) bool {
	if row == 9 {
		if result[0] != 1 {
			return true
		}
		PrintRune(result)
		return false
	}
	for col := 1; col < 9; col++ {
		if !TabJ[col] && !TabJplusI[col+row] && !TabJmoinI[col-row] {
			TabJ[col] = true
			TabJplusI[col+row] = true
			TabJmoinI[col-row] = true
			result[row-1] = col
			if Solve(row+1, TabJ, TabJplusI, TabJmoinI, result) {
				return true
			}
			TabJ[col] = false
			TabJplusI[col+row] = false
			TabJmoinI[col-row] = false
		}
	}
	return false
}

func SolveEightQueens() bool {
	TabJ := make(map[int]bool)
	TabJplusI := make(map[int]bool)
	TabJmoinI := make(map[int]bool)
	result := [8]int{}
	if Solve(1, TabJ, TabJplusI, TabJmoinI, result) {
		return true
	}
	return false
}

func EightQueens() {
	if !SolveEightQueens() {
		fmt.Print("No solution found")
	}
}

func main() {
	EightQueens()
}
