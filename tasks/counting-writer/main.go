package main

import (
	"fmt"
	"io"
	"os"
)

type CWriter struct {
	Count *int64
	FW    io.Writer
}

func (cw CWriter) Write(p []byte) (n int, err error) {
	n, err = cw.FW.Write(p)
	*cw.Count += int64(n)
	return
}

func CountingWriter(w io.Writer) (io.Writer, *int64) {
	count := int64(0)
	cw := CWriter{Count: &count, FW: w}
	cw.FW = w
	return cw, &count
}

func main() {
	w, wrote := CountingWriter(os.Stderr)
	fmt.Fprint(w, "1234\n")
	fmt.Println(*wrote)
	fmt.Fprint(w, "456\n")
	fmt.Println(*wrote)
}
