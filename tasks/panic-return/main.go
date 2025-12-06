package main

import "fmt"

type ReturnType struct {
	value string
}

func panicReturn(arg ReturnType) {
	panic(arg)
}

func main() {

	val := ReturnType{value: "yeah!"}
	defer func() {
		switch p := recover(); p {
		case nil:
		case val:
			fmt.Println(val)
		default:
			panic(p)
		}
	}()
	panicReturn(val)
}
