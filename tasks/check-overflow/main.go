package main

import "fmt"

func main() {
	var a uint8 = 255
	fmt.Printf("%08b\n", a)
	a++
	fmt.Printf("%08b\n", a)
	a = 255
	fmt.Printf("%08b\n", a*a)
	b := 255 * 255
	fmt.Printf("%0b %[1]d\n", b)

}
