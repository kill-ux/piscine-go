package main

import "fmt"

func IterativePower(nb int, power int) int {
	if power == 0 {
		if nb == 0 {
			return 0
		} else {
			return 1
		}
	} else if power < 0 {
		return 0
	} else {
		result := 1
		for i := 1; i <= power; i++ {
			result *= nb
		}
		return result
	}
}

func main() {
	fmt.Print(IterativePower(-7, -9))
}
