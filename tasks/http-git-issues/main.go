package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"gopl.io/ch4/github"
)

const BAD_RESPONSE_TEMPLATE = "Bad response"

var MAIN_PAGE_TEMPLATE = template.Must(template.New("mainPage").Parse(`
	<h1>Issues by terms: {{ .Terms }}</h1>
	<table style="text-align: left">
	<tr>
		<th>Number</th>
		<th>Title</th>
		<th>By</th>
	</tr>
	{{ range .Issues }}
	<tr>
		<th>
			<a href={{.HTMLURL}}>{{.Number}}</a>
		</th>
		<th>{{.Title}}</th>
		<th>
			<a href={{.User.HTMLURL}}>{{.User.Login}}</a>
		</th>
	</tr>
	{{ end }}
	</table>
`))

func gitHandle(w http.ResponseWriter, r *http.Request) {
	url, err := r.URL.Parse(r.URL.RawPath)
	if err != nil {
		fmt.Fprintf(w, "%v\n", err)
		w.WriteHeader(500)
		return
	}
	vals := url.Query()
	fmt.Println(vals["t"])
	if len(vals["t"]) == 0 {
		fmt.Fprintf(w, "%s\n", "No terms provided")
		w.WriteHeader(500)
		return
	}
	terms := vals["t"]
	issuesGitRes, err := github.SearchIssues(terms)
	if err != nil {
		fmt.Fprintf(w, "%v\n", err)
		w.WriteHeader(500)
		return
	}
	pageItems := struct {
		Terms  []string
		Issues []*github.Issue
	}{
		terms, issuesGitRes.Items,
	}

	if err := MAIN_PAGE_TEMPLATE.Execute(w, pageItems); err != nil {
		fmt.Fprintf(w, "%v\n", err)
		w.WriteHeader(500)
		return
	}
}

func main() {
	http.HandleFunc("/issues", gitHandle)
	log.Fatal(http.ListenAndServe("localhost:8000", nil))
}
