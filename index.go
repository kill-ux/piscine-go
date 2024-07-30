package main

import (
	"fmt"
)

func Index(s string, toFind string) int {
	if toFind != "" {
		nothing := 0
		for i := range s {
			if s[i] == toFind[0] {
				return i
			} else {
				nothing = -1
			}
		}
		return nothing
	}
	return 0
}

func main() {
	fmt.Println(Index("Hello!", "l"))
	fmt.Println(Index("Salut!", "alu"))
	fmt.Println(Index("Ola!", "hOl"))
}
