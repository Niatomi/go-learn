package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"gopl.io/ch5/links"
)

func breadthFirst(f func(item string) []string, worklist []string) {
	seen := make(map[string]bool)
	for len(worklist) > 0 {
		items := worklist
		worklist = nil
		for _, item := range items {
			if !seen[item] {
				seen[item] = true
				worklist = append(worklist, f(item)...)
			}
		}
	}
}

//!-breadthFirst

// !+crawl
func crawl() func(url string) []string {
	docs := make(map[string][]byte)
	return func(url string) []string {
		list, err := links.Extract(url)
		if err != nil {
			log.Fatal(err)
		}
		for _, foundUrl := range list {
			if !strings.HasPrefix(foundUrl, url) {
				continue
			}
			resp, err := http.Get(foundUrl)
			if err != nil {
				log.Fatal(err)
				continue
			}
			defer resp.Body.Close()
			b, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Fatal(err)
				continue
			}
			docs[foundUrl] = b
			fmt.Println(len(docs))
		}
		return list
	}
}

//!-crawl

// !+main
func main() {
	breadthFirst(crawl(), os.Args[1:])
}

//!-main
