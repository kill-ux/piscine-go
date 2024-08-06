package main

import (
	"fmt"
	"os"
)

func main() {
	le := len(os.Args)
	if le == 1 {
		fmt.Println("File name missing")
	} else if le >= 3 {
		fmt.Println("Too many arguments")
	} else {
		file, err := os.Open(os.Args[1])
		stat, err := file.Stat()
		if err != nil {
			fmt.Println(err.Error())
		}
		Tab := make([]byte, stat.Size())
		file.Read(Tab)
		fmt.Println(string(Tab))
		file.Close()
	}
}
