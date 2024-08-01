package main

import (
	"fmt"
)

func MakeRange(min, max int) []int {
	if min < max {
		tab := make([]int, max-min)
		for i := 0; i < (max - min); i++ {
			tab[i] = i + min
		}
		return tab
	}
	return nil
}

func main() {
	fmt.Println(MakeRange(5, 10))
	fmt.Println(MakeRange(10, 5))
}
