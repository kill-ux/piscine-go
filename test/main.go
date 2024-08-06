package main

import (
	"fmt"

	"piscine"
)

func Compare(a, b int) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	}
	return 0
}

func main() {
	a1 := []int{0, 1, 2, 3, 4, 5}
	a2 := []int{0, 2, 1, 3}

	result1 := piscine.IsSorted(Compare, a1)
	result2 := piscine.IsSorted(Compare, a2)

	fmt.Println(result1)
	fmt.Println(result2)
}
