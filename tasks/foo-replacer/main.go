package main

import "fmt"

const REPLACE_SEQ = "$foo"

func expand(s string, f func(string) string) string {
	symbols := []rune(s)
	appendSeq := []rune(f("meow"))
	for i := 0; i < len(symbols); i++ {
		if symbols[i] != '$' {
			continue
		}
		if i+len(REPLACE_SEQ) > len(symbols) {
			break
		}
		for idx, c := range "$foo" {
			if symbols[i+idx] != c {
				continue
			}
		}
		tail := symbols[i+len(REPLACE_SEQ):]
		symbols = append(symbols[:i], appendSeq[:]...)
		symbols = append(symbols, tail...)

	}
	return string(symbols)
}

func wordProcess(s string) string {
	return s
}

func main() {
	result := expand("asdf$fooqwer$foo", wordProcess)
	fmt.Println(result)
}
