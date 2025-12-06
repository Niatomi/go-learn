package main

import "fmt"

func removeDups(s []string) []string {
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			if s[i] == s[j] {
				copy(s[j:], s[j+1:])
				s = s[:len(s)-1]
				i--
				break
			}
		}
	}
	return s
}

func main() {
	a := []string{
		"THIS",
		"THIS1",
		"is",
		"THIS",
		"some",
		"text",
		"THIS",
		"without",
		"THIS1",
		"THIS1",
		"THIS1",
		"THIS1",
		"THIS1",
		"THIS",
		"THIS",
		"THIS1",
		"duplication",
	}
	fmt.Println(a)
	a = removeDups(a)
	fmt.Println(a)
}
