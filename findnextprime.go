package main

import (
	"fmt"
)

func FindNextPrime(nb int) int {
	result := true
	res := 
	if nb <= 1 {
		return 1
	} else if nb == 2 {
		return 2
	} else if nb == 3 {
		return 3
	}
	for j := nb ; result ; j++ {
		for i := 2; i < j; i++ {
			if j%i == 0 {
				result = false
			} else {
				result = true
			}
		}
		if result {

		}
	}


	i := nb
	for nb%i != 0 {
		i = i + 1
	}
	return i
}

func main() {
	fmt.Println(FindNextPrime(5))
	fmt.Println(FindNextPrime(4))
}
