package main

import (
	"fmt"
)

func main() {
	var intNum int = 1
	fmt.Println("Int num", intNum)

	var floatNum float64 = 1.2
	fmt.Println("Float num", floatNum)

	var valString string = "Hello"
	fmt.Println("String num", valString)

	var valRune rune = 'a'
	fmt.Println("rune num", valRune)

	var valBool bool = true
	fmt.Println("bool num", valBool)

	var inferedType = "This is a string"
	fmt.Println("inffered type", inferedType)

	shortHandVal := false
	fmt.Println("shorthand init", shortHandVal)

	var1, var2 := 1, 2
	fmt.Println("double init", var1, var2)

	const pi float64 = 3.14
	fmt.Println("const init", pi)
}
