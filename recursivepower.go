package main

import "fmt"

func RecursivePower(nb int, power int) int {
	if nb == 0 && power == 0 {
		return 1
	} else if nb == 0 {
		return 0
	}

	if power < 0 {
		return 0
	} else {
		return nb * RecursivePower(nb, power-1)
	}

	/*
	 if power < 0 {
        // Handle negative powers by returning 0 (or handle appropriately)
        return 0
    }
    if power == 0 {
        return 1
    }
    return nb * RecursivePower(nb, power-1)
	*/
}

func main() {
	fmt.Println(RecursivePower(2,3))
}
