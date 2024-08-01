package main

import (
	"os"

	"github.com/01-edu/z01"
)

func Vowel(r rune) bool {
	if r == 'a' || r == 'i' || r == 'e' || r == 'u' || r == 'o' || r == 'A' || r == 'I' || r == 'E' || r == 'U' || r == 'O' {
		return true
	}
	return false
}

func PrintStr(s string) {
	for _, e := range s {
		z01.PrintRune(rune(e))
	}
}

func main() {
	slic := []rune{}
	if len(os.Args[1:]) >= 1 {
		for i, a := range os.Args[1:] {
			for _, e := range a {
				slic = append(slic, rune(e))
			}
			if i != len(os.Args[1:])-1 {
				slic = append(slic, ' ')
			}
		}
		lastRune := len(slic)
		for i := 0; i <= len(slic)/2; i++ {
			if Vowel(slic[i]) {
				for j := lastRune - 1; j >= len(slic)/2; j-- {
					if Vowel(slic[j]) {
						slic[i], slic[j] = slic[j], slic[i]
						lastRune = j
						break
					}
				}
			}
		}
		PrintStr(string(slic))
	}
	z01.PrintRune('\n')
}
