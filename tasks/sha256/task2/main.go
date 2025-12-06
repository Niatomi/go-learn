package main

import (
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) <= 1 {
		fmt.Println("No command provided!")
		os.Exit(1)
		return
	}
	cmd := os.Args[1]
	cmd = strings.ToLower(cmd)

	if len(os.Args) <= 2 {
		fmt.Println("No data provided!")
		os.Exit(2)
		return
	}
	data := os.Args[2]
	switch cmd {
	case "sha256":
		d1 := sha256.Sum256([]byte(data))
		fmt.Printf("%x\n", d1)
	case "sha384":
		d1 := sha512.Sum384([]byte(data))
		fmt.Printf("%x\n", d1)
	case "sha512":
		d1 := sha512.Sum512([]byte(data))
		fmt.Printf("%x\n", d1)
	default:
		fmt.Println("Unkown command")
	}
}
