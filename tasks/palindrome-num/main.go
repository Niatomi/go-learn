package main

import (
	"fmt"
)

func isPalindrome(x int) bool {
	if x < 0 {
		return false
	}
	leftSideMul := 10
	for {
		if x%leftSideMul == x {
			leftSideMul = leftSideMul / 10
			break
		}
		leftSideMul *= 10
	}
	for left, right := leftSideMul, 1; left > right; left, right = left/10, right*10 {
		l := (x / left) % 10
		r := (x / right) % 10
		if l != r {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(isPalindrome(1221))
	fmt.Println(isPalindrome(1234))
	fmt.Println(isPalindrome(123))
	fmt.Println(isPalindrome(123321))
}
