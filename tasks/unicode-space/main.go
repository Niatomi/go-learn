package main

import (
	"fmt"
	"unicode"
)

func main() {
	a := "1 2 3 4 5"
	b := []byte(a)
	fmt.Printf("%c\n", rune(1))
	for idx, arg := range b {
		if unicode.IsSpace(rune(arg)) {
			b[idx] = byte(rune(1))
		}
	}
	containsUniSpace := false
	for _, arg := range b {
		if unicode.IsSpace(rune(arg)) {
			containsUniSpace = true
		}
	}
	fmt.Println("Contains unicode space:", containsUniSpace)
	fmt.Println(a)
}
