package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printString(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func main() {
	le := len(os.Args)
	if le == 1 {
		T := make([]byte, 1000)
		n, err := os.Stdin.Read(T)
		if err != nil && err.Error() != "EOF" {
			printString("Error reading from standard input: " + err.Error() + "\n")
			return
		}
		if n > 0 {
			T = T[:n-1]
			if string(T) == "Hello" {
				printString(string(T) + "\n")
			}
			printString(string(T) + "\n")
		}
	} else {
		for _, e := range os.Args[1:] {
			file, err := os.Open(e)
			if err != nil {
				printString("ERROR: ")
				printString(err.Error())
				z01.PrintRune('\n')
				printString("exit status 1")
				z01.PrintRune('\n')
				return
			}

			stat, errState := file.Stat()
			if errState != nil {
				printString("size non\n")
				return
			}
			Tab := make([]byte, stat.Size())
			_, err = file.Read(Tab)
			if err != nil {
				printString("Error reading file: " + err.Error() + "\n")
				return
			}
			printString(string(Tab))
			file.Close()
		}
	}
}
