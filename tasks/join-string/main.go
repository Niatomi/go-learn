package main

import (
	"fmt"
	"strconv"
)

func Join(args ...string) string {
	sep := ""
	var result string
	for _, arg := range args {
		result += sep + arg
		sep = " "
	}
	return result
}

func main() {
	strs := []string{"1", "2", "3"}
	res := Join(strs...)
	fmt.Println(strconv.Quote(res))
}
