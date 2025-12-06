package main

import (
	"bufio"
	"bytes"
	"fmt"
	"net/http"
	"os"

	"golang.org/x/net/html"
)

// !+

// findLinks performs an HTTP GET request for url, parses the
// response as HTML, and extracts and returns the links.
func fetch(url string) (*html.Node, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("getting %s: %s", url, resp.Status)
	}
	doc, err := html.Parse(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("parsing %s as HTML: %v", url, err)
	}
	return doc, nil
}

func countWordsAndImages(n *html.Node) (wordsCount int, imgCount int) {
	if n.Type == html.TextNode {
		input := bufio.NewScanner(bytes.NewBuffer([]byte(n.Data)))
		input.Split(bufio.ScanWords)
		for {
			err := input.Scan()
			if !err {
				break
			}
			wordsCount++
		}
	}
	if n.Type == html.ElementNode && n.Data == "img" {
		for _, a := range n.Attr {
			if a.Key == "src" {
				imgCount++
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		w, i := countWordsAndImages(c)
		wordsCount += w
		imgCount += i
	}
	return
}

func main() {
	for _, url := range os.Args[1:] {
		doc, err := fetch(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "findlinks2: %v\n", err)
			continue
		}
		wordsCount, imgCount := countWordsAndImages(doc)
		fmt.Printf("%v: wordsCount - %d; imgCount - %d\n", url, wordsCount, imgCount)
	}
}
