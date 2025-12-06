package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

func LimitReader(r io.Reader, n int64) io.Reader {
	b, _ := io.ReadAll(r)
	return bytes.NewBuffer(b[:n])
}

func main() {
	r := strings.NewReader("1234")
	newR := LimitReader(r, 2)
	b, err := io.ReadAll(newR)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
}
