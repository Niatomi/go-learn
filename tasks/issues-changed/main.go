// Copyright © 2016 Alan A. A. Donovan & Brian W. Kernighan.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

// See page 112.
//!+

// Issues prints a table of GitHub issues matching the search terms.
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"gopl.io/ch4/github"
)

const MAX_SHOW_ISSUES = 3

// !+
func main() {
	result, err := github.SearchIssues(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d issues:\n", result.TotalCount)
	now := time.Now()
	intervals := []time.Time{
		now.Add(-time.Hour),
		now.Add(-time.Hour * 24),
		now.Add(-time.Hour * 24 * 30),
	}
	dateCategories := map[time.Time][]*github.Issue{}
	for _, interval := range intervals {
		dateCategories[interval] = []*github.Issue{}
	}

	for _, item := range result.Items {
		for _, timeBorder := range intervals {
			if item.CreatedAt.After(timeBorder) {
				if len(dateCategories[timeBorder]) > MAX_SHOW_ISSUES {
					break
				}
				dateCategories[timeBorder] = append(dateCategories[timeBorder], item)
				break
			}
		}
	}
	for _, interval := range intervals {
		fmt.Printf("=== Before %v ===\n", interval.Format(time.DateTime))
		for _, item := range dateCategories[interval] {
			fmt.Printf(
				"#%d %v %v\n",
				item.Number,
				item.User.Login,
				item.CreatedAt.Format(time.DateTime),
			)
		}
		fmt.Println()
	}
}

//!-

/*
//!+textoutput
$ go build gopl.io/ch4/issues
$ ./issues repo:golang/go is:open json decoder
13 issues:
#5680    eaigner encoding/json: set key converter on en/decoder
#6050  gopherbot encoding/json: provide tokenizer
#8658  gopherbot encoding/json: use bufio
#8462  kortschak encoding/json: UnmarshalText confuses json.Unmarshal
#5901        rsc encoding/json: allow override type marshaling
#9812  klauspost encoding/json: string tag not symmetric
#7872  extempora encoding/json: Encoder internally buffers full output
#9650    cespare encoding/json: Decoding gives errPhase when unmarshalin
#6716  gopherbot encoding/json: include field name in unmarshal error me
#6901  lukescott encoding/json, encoding/xml: option to treat unknown fi
#6384    joeshaw encoding/json: encode precise floating point integers u
#6647    btracey x/tools/cmd/godoc: display type kind of each named type
#4237  gjemiller encoding/base64: URLEncoding padding is optional
//!-textoutput
*/
