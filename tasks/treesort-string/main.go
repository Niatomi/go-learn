package main

import (
	"fmt"

	"gopl.io/draft/treesort-string/treesort"
)

func main() {
	a := []int{4, 1, 2, 3, 5, 6}
	s := treesort.Sort(a)

	fmt.Println(s)
}
