package main

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/net/html"
)

func ElementsByTagName(doc *html.Node, name ...string) []*html.Node {
	var result []*html.Node

	var walkClosure func(node *html.Node)
	walkClosure = func(node *html.Node) {
		if node.FirstChild != nil {
			walkClosure(node.FirstChild)
		}
		if node.NextSibling != nil {
			walkClosure(node.NextSibling)
		}
		if node.Type == html.ElementNode {
			for _, elem := range name {
				if node.Data == elem {
					result = append(result, node)
					break
				}
			}
		}
	}
	walkClosure(doc)

	return result
}

func GetDoc(source io.Reader) (*html.Node, error) {
	doc, err := html.Parse(source)
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func main() {
	doc, err := GetDoc(os.Stdin)
	if err != nil {
		panic(err)
	}
	headings := ElementsByTagName(doc, "h1", "h2", "h3", "h4")
	fmt.Println(len(headings))
	images := ElementsByTagName(doc, "img")
	fmt.Println(len(images))
}
