package piscine

func FindNextPrime(nb int) int {
	result := true
	res := false
	if nb <= 1 {
		return 1
	} else if nb == 2 {
		return 2
	} else if nb == 3 {
		return 3
	}
	for j := nb; result; j++ {
		for i := 2; i < j; i++ {
			if j%i == 0 {
				res = false
				break
			} else {
				res = true
			}
		}
		if res {
			return j
		}
	}
	return 1
}
