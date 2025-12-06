package main

import "fmt"

func rotate(s []int) {
	firstVar := 0
	for i := len(s) - 1; i >= 0; i-- {
		if i == len(s)-1 {
			firstVar = s[i]
		}
		if i == 0 {
			s[i] = firstVar
			break
		}
		s[i] = s[i-1]
	}
}

func main() {
	a := []int{1, 2, 3}
	fmt.Println(a)
	rotate(a)
	fmt.Println(a)
}
