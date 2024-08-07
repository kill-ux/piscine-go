package main

import (
	"fmt"
	"os"
)

func Atoi(s string) int {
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

func numberOfBytes(args []string) (int, []string) {
	n := len(args)
	nbytes := 0
	var files []string
	for i, v := range args {
		if v == "-c" {
			if i >= n-1 {
				fmt.Printf("tail: option requires an argument -- 'c'\nTry 'tail --help' for more information.\n")
				os.Exit(1)
			}
			arg := args[i+1]
			nbytes = Atoi(arg)
			if nbytes == 0 && arg != "0" {
				fmt.Printf("tail: invalid number of bytes: %s\n", arg)
				os.Exit(1)
			}
			continue
		}

		if Atoi(v) == 0 && v != "0" {
			files = append(files, v)
		}
	}
	return nbytes, files
}

func fileSize(fi *os.File) int64 {
	fil, err := fi.Stat()
	if err != nil {
		fmt.Println(err.Error())
		return 0
	}
	return fil.Size()
}

func main() {
	n := len(os.Args)
	if n < 4 {
		fmt.Println("Not enough arguments")
		os.Exit(1)
	}

	nbytes, files := numberOfBytes(os.Args[1:])

	printName := len(files) > 1

	for j, f := range files {
		fi, err := os.Open(f)
		if err != nil {
			fmt.Printf("tail: cannot open '%s' for reading: No such file or directory\n", f)
			os.Exit(1)
		}
		if printName {
			fmt.Printf("==> %s <==\n", f)
		}

		read := make([]byte, nbytes)
		_, er := fi.ReadAt(read, fileSize(fi)-int64(nbytes))
		if er != nil {
			fmt.Println(er.Error())
		}

		for _, c := range read {
			fmt.Printf("%c", c)
		}

		if j < len(files)-1 {
			fmt.Println()
		}

		fi.Close()
	}
}
