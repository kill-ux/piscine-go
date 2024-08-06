package main

import (
	"fmt"
	"os"
)

func main() {
	le := len(os.Args)
	if le == 1 {
		T := make([]byte, 1000)
		n, err := os.Stdin.Read(T)
		if err != nil && err.Error() != "EOF" {
			fmt.Println("Error reading from standard input:", err)
			return
		}
		if n > 0 {
			T = T[:n-1]
			for string(T) == "Hello" {
				fmt.Println(string(T))
			}
			fmt.Println(string(T))
		}
	} else {
		for _, e := range os.Args[1:] {
			file, err := os.Open(e)
			if err != nil {
				fmt.Println("ERROR: open " + os.Args[1] + ": no such file or directory")
				return
			}

			stat, errState := file.Stat()
			if errState != nil {
				fmt.Println("size non")
			}
			Tab := make([]byte, stat.Size())
			file.Read(Tab)
			fmt.Print(string(Tab))
			file.Close()
			fmt.Println()
		}
	}
}
