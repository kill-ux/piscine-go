package piscine

func Sqrt(nb int) int {
	if nb == 0 {
		return 0
	}
	for i := 1; i <= nb; i++ {
		result := nb / i
		carer := result * result
		if carer == nb {
			return result
		}
	}
	return 0
}
