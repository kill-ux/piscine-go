package main

import (
	"fmt"
)

func FindNextPrime(nb int) int {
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
