package main

import (
	"fmt"
	"math"
)

func passagAddress (b *int) {
	var c int = *b
	*b = math.Pow(c,2)
}

func main() {
	/*
		aStr := "Hello"
		aStrChange := []rune(aStr)
		aStrChange[1] = 420
		aStr2 := string(aStrChange)
		fmt.Println(aStrChange)
		fmt.Println(aStr2)
	*/

	/*
	TabStr := []string{"Mustapha", "Rachid", "Gon"}

	str := []byte(TabStr[0])
	str[0] = 'M'
	changstr := string(str)
	TabStr[0] = changstr

	fmt.Println(TabStr[0])
	fmt.Println(str)

	for i, elm := range TabStr {
		fmt.Printf("T[%v] : %v", i, elm)
		fmt.Println()
	}
	*/
	/*
	a := 10
	fmt.Println(a)
	fmt.Printf("the addres is %v\n",&a)
	var pointer *int = &a 

	fmt.Println(&a)
	fmt.Println(pointer)
	*/

	a := 10
	passagAddress(&a)
	fmt.Println(a)

}


