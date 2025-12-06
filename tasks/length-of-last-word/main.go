package main

import (
	"bufio"
	"bytes"
	"fmt"
)

func lengthOfLastWord(s string) int {
	word := bufio.NewScanner(bytes.NewBuffer([]byte(s)))
	word.Split(bufio.ScanWords)
	var lastWord string
	for {
		err := word.Scan()
		if !err {
			break
		}
		lastWord = word.Text()
	}
	return len(lastWord)
}

func main() {
	s := "Hello World"
	fmt.Println(lengthOfLastWord(s))
}
