package main

import (
	"fmt"
)

func Capitalize(s string) string {
	str := []rune(s)
	if s != "" {
		if str[0] >= 'a' && str[0] <= 'z' {
			str[0] = str[0] - 32
		}

		for i, e := range str {
			if i > 0 {
				if e >= 'a' && e <= 'z' {
					if (str[i-1] < 'a' || str[i-1] > 'z') && (str[i-1] < 'A' || str[i-1] > 'Z') && (str[i-1] < '0' || str[i-1] > '9') {
						str[i] = e - 32
					}
				} else if (e >= 'A' && e <= 'Z') && ((str[i-1] >= 'A' && str[i-1] <= 'Z') || (str[i-1] >= '0' && str[i-1] <= '9') ||  (str[i-1] >= 'a' && str[i-1] <= 'z'))  {
					str[i] = e + 32
				}
			}
		}

		return string(str)
	}
	return string(str)
}

func main() {
	fmt.Println(Capitalize(":FB{Y!nhT6UVL)m"))
}
