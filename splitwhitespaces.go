package main

import (
	"fmt"
)

func SplitWhiteSpaces(s string) []string {
	tab := []string{}
	str := ""
	if s != "" {
		for i, e := range s {
			if e == ' ' || i == len(s)-1 {
				tab = append(tab, str)
				str = ""
			} else {
				str += string(e)
			}
		}
	}
	return tab
}

func main() {
	fmt.Printf("%#v\n", SplitWhiteSpaces(""))
}
