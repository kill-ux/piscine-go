package main

import (
	"fmt"
)

func IsPrime(nb int) bool {
	result := false
	if nb <= 1 {
		return result
	}else if nb == 2 {
		return true
	}
	for i := 2; i < nb; i++ {
		if nb % i == 0 {
			return false
		} else {
			result = true
		}
	}
	return result
}

func main() {
	fmt.Println(IsPrime(7))
	fmt.Println(IsPrime(-5))
}
