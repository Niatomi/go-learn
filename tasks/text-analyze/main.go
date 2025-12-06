package main

import (
	"bufio"
	"bytes"
	"fmt"
)

type Text struct {
	words int
	lines int
}

func (t *Text) Write(p []byte) (int, error) {
	lines_input := bufio.NewScanner(bytes.NewBuffer([]byte(p)))
	lines_input.Split(bufio.ScanLines)
	for {
		err := lines_input.Scan()
		if !err {
			break
		}
		t.lines++
		words_input := bufio.NewScanner(bytes.NewBuffer(lines_input.Bytes()))
		words_input.Split(bufio.ScanWords)
		for {
			err := words_input.Scan()
			if !err {
				break
			}
			t.words++
		}
	}
	return 0, nil
}

func main() {
	var a Text
	fmt.Fprintf(&a, "hello, this is a text\n")
	fmt.Println(a)
}
