package main

import "fmt"

func reverse(ptr_a *[]int) {
	s := *ptr_a
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func main() {
	a := []int{1, 2, 3}
	fmt.Println(a)
	reverse(&a)
	fmt.Println(a)
}
