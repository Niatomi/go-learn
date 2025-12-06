package main

import (
	"fmt"

	intset "gopl.io/draft/intset-override/intest"
)

func main() {
	//!+main
	var a intset.IntSet
	a.Add(1)
	a.Add(2)
	a.Add(3)
	fmt.Println("A set")
	fmt.Println(a.StringRaw()) // "{1 9 144}"

	var b intset.IntSet
	b.Add(1)
	b.Add(2)
	b.Add(3)
	b.Add(4)
	b.Add(255)
	fmt.Println("B set")
	fmt.Println(b.StringRaw()) // "{1 9 144}"

	//a.SymmertricDifference(&b)
	for _, val := range b.Elems() {
		fmt.Println(val)
	}

	// y.Add(9)
	// y.Add(42)
	// fmt.Println(y.String()) // "{9 42}"

	// x.UnionWith(&y)
	// fmt.Println(x.String()) // "{1 9 42 144}"

	// fmt.Println(x.Has(9), x.Has(123)) // "true false"
	//!-main

	// Output:
	// {1 9 144}
	// {9 42}
	// {1 9 42 144}
	// true false
}
