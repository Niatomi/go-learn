package main

import (
	"dls/dls"
	"fmt"
)

func main() {
	arr := dls.NewDLS[int]()
	arr.Append(1)
	arr.Append(2)
	arr.Append(3)
	fmt.Println(*arr.First())
	fmt.Println(*arr.Last())
	fmt.Println(arr.String())
	arr.RemoveAt(1)
	fmt.Println(arr.String())
	arr.Remove(3)
	fmt.Println(arr.String())
}
