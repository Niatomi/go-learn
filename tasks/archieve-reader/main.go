package main

import (
	"fmt"
	"os"

	"gopl.io/draft/archieve-reader/archive"
	_ "gopl.io/draft/archieve-reader/archive/tar"
	_ "gopl.io/draft/archieve-reader/archive/zip"
)

func main() {
	if len(os.Args) <= 1 {
		panic("not enought args")
	}
	path := os.Args[1]
	_, err := archive.OpenArchieve(path)
	fmt.Println(err)
}
