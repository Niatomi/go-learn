package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"unicode"
	"unicode/utf8"
)

func main() {
	counts := make(map[string]int)  // counts of Unicode characters
	var utflen [utf8.UTFMax + 1]int // count of lengths of UTF-8 encodings
	invalid := 0                    // count of invalid UTF-8 characters

	in := bufio.NewReader(os.Stdin)
	for {
		r, n, err := in.ReadRune() // returns rune, nbytes, error
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "charcount: %v\n", err)
			os.Exit(1)
		}
		if r == unicode.ReplacementChar && n == 1 {
			counts["InvalidSymbols"]++
			invalid++
			continue
		} else if unicode.IsControl(r) {
			counts["ControlSymbols"]++
		} else if unicode.IsDigit(r) {
			counts["Digit"]++
		} else if unicode.IsSymbol(r) {
			counts["Symbols"]++
		} else if unicode.IsLetter(r) {
			counts["Letter"]++
		} else {
			counts["Other"]++
		}
		utflen[n]++
	}
	fmt.Printf("Type\t\tcount\n")
	for c, n := range counts {
		fmt.Printf("%q\t%d\n", c, n)
	}
	if invalid > 0 {
		fmt.Printf("\n%d invalid UTF-8 characters\n", invalid)
	}
}

//!-
