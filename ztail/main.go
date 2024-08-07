package main

import (
	"fmt"
	"os"
)

// AtoiZ converts a string to an integer, similar to strconv.Atoi but handles errors differently.
func AtoiZ(s string) int {
	num := 0
	sign := 1
	for i, element := range s {
		if i == 0 {
			if element == '+' {
				sign = 1
				continue
			} else if element == '-' {
				sign = -1
				continue
			}
		}
		if element < '0' || element > '9' {
			return 0
		}
		basic := int(element - '0')
		num = num*10 + basic
	}
	return num * sign
}

// PrintTableOfByte prints the contents of the table (either error messages or file contents).
func PrintTableOfByte(Table map[string]bool) {
	for key, isError := range Table {
		if isError {
			fmt.Print(key) // Error messages
		} else {
			fmt.Print(key) // File contents
		}
	}
}

func main() {
	args := os.Args
	le := len(args)

	if le == 1 {
		os.Exit(1)
	}

	if args[1] == "-c" && args[2] >= "0" && args[2] <= "9" {
		size := AtoiZ(args[2])
		if le == 4 {
			// Single file operation
			file, err := os.Open(args[3])
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			defer file.Close()

			stat, _ := file.Stat()
			Tab := make([]byte, stat.Size())
			_, err = file.Read(Tab)
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}

			if size >= len(Tab) {
				fmt.Print(string(Tab))
			} else {
				fmt.Print(string(Tab[len(Tab)-size:]))
			}
		} else if le > 4 {
			// Multiple files operation
			T := make(map[string]bool, le-3)
			errorCount := 0
			for i, e := range args[3:] {
				file, err := os.Open(e)
				if err != nil {
					T[err.Error()+"\n"] = true
					errorCount++
				} else {
					stat, _ := file.Stat()
					Tab := make([]byte, stat.Size())
					_, err = file.Read(Tab)
					if err != nil {
						T[err.Error()+"\n"] = true
						errorCount++
					}
					file.Close()

					str := ""
					if size >= len(Tab) {
						str = string(Tab)
					} else {
						str = string(Tab[len(Tab)-size:])
					}

					if len(args[3:])-1 == i {
						T["==> "+e+" <==\n"+str] = false
					} else {
						T["==> "+e+" <==\n"+str+"\n"] = false
					}
				}
			}
			PrintTableOfByte(T)
			if errorCount > 0 {
				os.Exit(1)
			}
		}
	}
}
