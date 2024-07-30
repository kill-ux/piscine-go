package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	var mSlice []int
	i := n
	for true {
		mod := i % 10
		i /= 10
		mSlice = append(mSlice, mod)
		if i == 0 {
			break
		}
	}
	for j := 1; j < len(mSlice); j++ {
		for i := 0; i < len(mSlice)-j; i++ {
			if mSlice[i] > mSlice[i+1] {
				min := mSlice[i+1]
				mSlice[i+1] = mSlice[i]
				mSlice[i] = min
			}
		}
	}
	for _, e := range mSlice {
		z01.PrintRune(rune(e + 48))
	}
}
