package piscine

func EightQueens() {
	TabJ := make(map[int]bool)
	TabJplusI := make(map[int]bool)
	TabJmoinI := make(map[int]bool)
	result := []rune{}
	for i := 0; i < 4; i++ {
		for j := 0; j < 9; j++ {
			if !TabJ[j] || !TabJplusI[j+i] || TabJmoinI[j-i] {
				TabJ[j] = true
				TabJplusI[j+i] = true
				TabJmoinI[j-i] = true
				result = append(result, rune(j+48))
			} else {
			}
		}
	}
}
