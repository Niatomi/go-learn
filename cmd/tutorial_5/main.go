package main

import (
	"fmt"
	"strings"
)

func main() {
	myString := "quéue"
	fmt.Println(myString, " = ", len(myString))
	fmt.Printf("Last rune: %v %T\n", myString[2], myString[2])
	for idx, v := range myString {
		fmt.Printf("Last rune: %v %v %T\n", idx, v, v)
	}
	runeArr := []rune("quéue")
	fmt.Println(runeArr, " = ", len(runeArr))

	a := "123"
	b := "456"
	c := ""
	c += a
	c += b

	fmt.Println("Conc string ", c)

	var stringBuilder strings.Builder
	for _, letter := range c {
		stringBuilder.WriteRune(rune(letter))
	}
	result := stringBuilder.String()
	fmt.Println("Write with srting builder ", result)

}
