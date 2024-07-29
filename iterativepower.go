package piscine

func IterativePower(nb int, power int) int {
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
			result := 1
			for i := 1; i <= power; i++ {
				result *= nb
			}
			if result <= 9223372036854775807 {
				return result
			} else {
				return 0
			}
		}
	}
}
