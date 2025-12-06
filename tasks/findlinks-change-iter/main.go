// Copyright © 2016 Alan A. A. Donovan & Brian W. Kernighan.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

// See page 122.
//!+main

// Findlinks1 prints the links in an HTML document read from standard input.
package main

import (
	"fmt"
	"os"

	"golang.org/x/net/html"
)

func main() {
	doc, err := html.Parse(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "findlinks1: %v\n", err)
		os.Exit(1)
	}
	for _, link := range visit(nil, doc) {
		fmt.Println(link)
	}
	fmt.Println(len(visit(nil, doc)))
	fmt.Println()

	statMap := statistics(nil, doc)
	fmt.Println("=== Doc stat ===")
	for k, v := range statMap {
		fmt.Printf("%v: %d\n", k, v)
	}
	fmt.Println("===          ===")

	// printText(doc)
}

//!-main

// !+visit
// visit appends to links each link found in n and returns the result.
func visit(links []string, n *html.Node) []string {
	linkTypes := map[string]string{
		"a":      "href",
		"link":   "href",
		"img":    "src",
		"script": "src",
	}

	if n.Type == html.ElementNode {
		for attr, linkWord := range linkTypes {
			if n.Data != attr {
				continue
			}
			for _, a := range n.Attr {
				if a.Key == linkWord {
					links = append(links, a.Val)
				}
			}
		}
	}
	if n.FirstChild != nil {
		links = visit(links, n.FirstChild)
	}
	if n.NextSibling != nil {
		links = visit(links, n.NextSibling)
	}
	return links
}

func statistics(stat map[string]int, n *html.Node) map[string]int {
	if stat == nil {
		stat = make(map[string]int)
	}

	if n.Type == html.ElementNode {
		stat[n.Data]++
	}

	if n.FirstChild != nil {
		statistics(stat, n.FirstChild)
	}
	if n.NextSibling != nil {
		statistics(stat, n.NextSibling)
	}
	return stat
}

func printText(n *html.Node) {
	if n.Type == html.TextNode && n.Data != "script" && n.Data != "style" {
		if n.Data != "" {
			fmt.Print(n.Data)
		}
	}
	if n.FirstChild != nil {
		printText(n.FirstChild)
	}
	if n.NextSibling != nil {
		printText(n.NextSibling)
	}
}

//!-visit

/*
//!+html
package html

type Node struct {
	Type                    NodeType
	Data                    string
	Attr                    []Attribute
	FirstChild, NextSibling *Node
}

type NodeType int32

const (
	ErrorNode NodeType = iota
	TextNode
	DocumentNode
	ElementNode
	CommentNode
	DoctypeNode
)

type Attribute struct {
	Key, Val string
}

func Parse(r io.Reader) (*Node, error)
//!-html
*/
