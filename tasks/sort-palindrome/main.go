package main

import (
	"fmt"
	"sort"
)

type String []rune

func (x String) Len() int           { return len(x) }
func (x String) Less(i, j int) bool { return x[i] < x[j] }
func (x String) Swap(i, j int)      { x[i], x[j] = x[j], x[i] }

func IsPalindrome(s sort.Interface) bool {
	for i, j := 0, s.Len()-1; i < s.Len(); i, j = i+1, j-1 {
		if !(!s.Less(i, j) && !s.Less(j, i)) {
			return false
		}
	}
	return true
}

func main() {
	r := IsPalindrome(String("121"))
	fmt.Println(r)
}
