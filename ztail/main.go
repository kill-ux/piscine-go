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
func PrintTableOfByte(errors []string, files map[string]string) {
	for _, err := range errors {
		fmt.Print(err) // Print all errors
	}
	for header, content := range files {
		fmt.Print(header)  // Print file headers
		fmt.Print(content) // Print file contents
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
			errors := []string{}
			files := make(map[string]string)
			for i, e := range args[3:] {
				file, err := os.Open(e)
				if err != nil {
					errors = append(errors, err.Error())
				} else {
					stat, _ := file.Stat()
					Tab := make([]byte, stat.Size())
					_, err = file.Read(Tab)
					if err != nil {
						errors = append(errors, err.Error())
					}
					file.Close()

					str := ""
					if size >= len(Tab) {
						str = string(Tab)
					} else {
						str = string(Tab[len(Tab)-size:])
					}

					files["==> "+e+" <==\n"] = str
				}
			}

			// Print errors with the last one ending with a newline
			if len(errors) > 0 {
				for i := 0; i < len(errors)-1; i++ {
					fmt.Print(errors[i] + "\n")
				}
				fmt.Print(errors[len(errors)-1]) // Last error without newline
			}

			// Print file contents
			PrintTableOfByte([]string{}, files)

			// Exit status based on error count
			if len(errors) > 0 {
				os.Exit(1)
			}
		}
	}
}
