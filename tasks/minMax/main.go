package main

import (
	"fmt"
	"log"
)

func min(args ...int) (int, bool) {
	if len(args) == 0 {
		return 0, false
	}
	result := args[0]
	for _, val := range args {
		if val < result {
			result = val
		}
	}
	return result, true
}

func max(args ...int) (int, bool) {
	if len(args) == 0 {
		return 0, false
	}
	result := args[0]
	for _, val := range args {
		if val > result {
			result = val
		}
	}
	return result, true
}

func main() {
	res, ok := min(5, 4, 3, 2, 1)
	fmt.Println(res)
	res, ok = min(10, -1, 2, 34, 5)
	fmt.Println(res)

	res, ok = max(5, 4, 3, 2, 1)
	fmt.Println(res)

	res, ok = max(10, -1, 2, 34, 5)
	fmt.Println(res)

	res, ok = min()
	if !ok {
		log.Fatal("No ok to find min")
	}
	fmt.Println(res)
	res, ok = max()
	if !ok {
		log.Fatal("No ok to find min")
	}
	fmt.Println(res)
}
