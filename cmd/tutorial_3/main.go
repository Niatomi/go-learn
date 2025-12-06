package main

import (
	"errors"
	"fmt"
)

func foo(arg string, defaultArg int) int {
	fmt.Println("Function call")
	fmt.Println("There some arg", arg)
	return 1
}

func doubleReturn(a int, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, errors.New("b is zero!")
	}
	return a, a % b, nil
}

func main() {
	retValue := foo("123", 1)
	fmt.Println("Returned value", retValue)

	initial, denomated, err := doubleReturn(13, 10)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Printf("Inital is %v, deno is %v\n", initial, denomated)
	initial, denomated, err = doubleReturn(13, 0)
	reminder := false
	if err != nil {
		fmt.Println(err)
	} else if reminder {
		fmt.Println("Remember or u forget")
	} else {
		fmt.Println("All is good")
	}

	switch {
	case err != nil:
		fmt.Println(err)
	case !reminder:
		fmt.Println("Remember or u forget")
	default:
		fmt.Println("All is good")
	}

	switch reminder {
	case true:
		fmt.Println("Remember or u forget")
	case false:
		fmt.Println("Meow")
	default:
		fmt.Println("Bububebe")
	}
}
