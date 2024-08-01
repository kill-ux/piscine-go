package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func sort(table []rune) {
	for j := 1; j < len(table); j++ {
		for i := 0; i < len(table)-j; i++ {
			if table[i] > table[i+1] {
				min := table[i+1]
				table[i+1] = table[i]
				table[i] = min
			}
		}
	}
}

func main() {
	if len(os.Args) == 1 || os.Args[1] == "--help" || os.Args[1] == "-h" {
		fmt.Println("--insert")
		fmt.Println("  -i")
		fmt.Println("\t This flag inserts the string into the string passed as argument.")
		fmt.Println("--order")
		fmt.Println("  -o")
		fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
	} else {
		tab := os.Args[1:]
		par1 := ""
		insert := ""

		if tab[0][0] == '-' {
			for i, e := range tab[0] {
				if e != '=' {
					if i == 1 {
						insert = tab[0][:2]
					} else if i == 7 {
						insert = tab[0][:8]
					}
				} else {
					if insert == "--insert" || insert == "-i" {
						for _, x := range tab[0][i+1:] {
							par1 += string(x)
						}
					}
				}
			}

			if len(tab) >= 1 && (insert == "--insert") {
				if tab[1][0] != '-' {
					par1 = tab[1] + par1
				}
			}

			if len(tab) >= 1 && tab[0][:2] == "-i" {
				if tab[1][0] != '-' {
					par1 = tab[1] + par1
				}
			}

			if tab[1] == "-o" || tab[1] == "--order" {
				if len(tab) == 3 {
					par1 += tab[2]
					T := []rune(par1)
					sort(T)
					par1 = string(T)
				} else if len(tab) == 2 {
					par1 += tab[1]
					T := []rune(par1)
					sort(T)
					par1 = string(T)
				}
			}

			if tab[0][1] == 'o' {
				if tab[0][:7] == "--order" || tab[0][:2] == "-o" {
					if len(tab) == 3 {
						par1 += tab[2]
						T := []rune(par1)
						sort(T)
						par1 = string(T)
					} else if len(tab) == 2 {
						par1 += tab[1]
						T := []rune(par1)
						sort(T)
						par1 = string(T)
					}
				}
			}

		} else {
			if len(tab) <= 1 {
				par1 = tab[0]
			} else {
				par1 = tab[1]
			}
		}

		fmt.Print(par1)

	}

	z01.PrintRune('\n')
}
