package piscine

import (
	"math"
)

func IterativePower(nb int, power int) int {
	result := 0
	if nb < 0 {
		return 0
	} else {
		if power == 0 {
			if nb == 0 {
				return 0
			} else {
				return 1
			}
		} else {
			result = nb * IterativePower(nb, power-1)
			if result <= IterativePower(2,63) {
				return result
			} else {
				return 0
			}
		}
	}
}
