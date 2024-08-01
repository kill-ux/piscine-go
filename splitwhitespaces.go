package main

import (
	"fmt"
)

func SplitWhiteSpaces(s string) []string {
	tab := []string{}
	str := ""
	if s != "" {
		for i, e := range s {
			if i == len(s) - 1 {
				str += string(e)
			}
			if e != ' ' && i != len(s) -1  {
				str += string(e)
			} else {
				tab = append(tab, str)
				str = ""
			}
		}
	}
	return tab
}

func main() {
	fmt.Printf("%#v\n", SplitWhiteSpaces("Hello how are you?"))
}
