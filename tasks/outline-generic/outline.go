package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"golang.org/x/net/html"
)

var depth int

func forEachNode(n *html.Node, pre, post func(n *html.Node)) {
	if pre != nil {
		pre(n)
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		forEachNode(c, pre, post)
	}

	if post != nil {
		post(n)
	}
}

func startElement(n *html.Node) {
	if n.Type == html.ElementNode {
		fmt.Printf("%*s<%s ", depth*2, "", n.Data)
		itemAttrs := make(map[string][]string)
		for _, attr := range n.Attr {
			itemAttrs[attr.Key] = append(itemAttrs[attr.Key], attr.Val)
		}
		var attributeItems []string
		for attrKey, attrVal := range itemAttrs {
			formatedAttr := fmt.Sprintf("%s=%s", attrKey, `"`+strings.Join(attrVal, " ")+`"`)
			attributeItems = append(attributeItems, formatedAttr)
		}
		if len(attributeItems) != 0 {
			fmt.Printf("%s", strings.Join(attributeItems, " "))
		}
		if n.FirstChild == nil {
			fmt.Printf(" />\n")
		} else {
			fmt.Printf(">\n")
		}
		depth++
	}
	if n.Type == html.TextNode {
		for _, line := range strings.Split(n.Data, "\n") {
			writeLine := line != "" && line != " " && line != "  "
			for _, r := range line {
				if r == '\u00a0' {
					writeLine = false
					break
				}
			}
			if writeLine {
				fmt.Printf("%*s%s\n", depth*2, "", line)
			}
		}
	}
}

func endElement(n *html.Node) {
	if n.Type == html.ElementNode {
		depth--
		if n.FirstChild != nil {
			fmt.Printf("%*s</%s>\n", depth*2, "", n.Data)
		}
	}
}

func outline(url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return err
	}

	//!+call
	forEachNode(doc, startElement, endElement)
	//!-call

	return nil
}

func main() {
	for _, url := range os.Args[1:] {
		outline(url)
	}
}
