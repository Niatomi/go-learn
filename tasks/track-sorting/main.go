package main

import (
	"html/template"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"
)

type SortType int32

const (
	DESC SortType = iota
	ASC
)

type Track struct {
	Title  string
	Artist string
	Album  string
	Year   int
	Length time.Duration
}

var tracks = []*Track{
	{"Go", "Delilah", "From the Roots Up", 2012, length("3m38s")},
	{"Go", "Moby", "Moby", 1992, length("3m37s")},
	{"Go Ahead", "Alicia Keys", "As I Am", 2007, length("4m36s")},
	{"Ready 2 Go", "Martin Solveig", "Smash", 2011, length("4m24s")},
}

func length(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		panic(s)
	}
	return d
}

type TrackMeta struct {
	Tr      *Track
	SortUrl string
}

type Result struct {
	Items []TrackMeta
}

var TRACKS_TEMPLATE = template.Must(template.New("tracksList").Parse(`
<h1>Tracks</h1>
<table style='text-align: left'>
	<tr style='text-align: left'>
		<th>Title</th>
		<th>Artist</th>
		<th>Album</th>
		<th>Year</th>
		<th>Length</th>
	</tr>
	{{range .Items}}
	<tr>
		<td><p>{{.Tr.Title}}</p></td>
		<td><p>{{.Tr.Artist}}</p></td>
		<td><p>{{.Tr.Album}}</p></td>
		<td><p>{{.Tr.Year}}</p></td>
		<td><p>{{.Tr.Length}}</p></td>
	</tr>
	{{end}}
</table>
`))

func handler(w http.ResponseWriter, r *http.Request) {
	sortMap := make(map[string]SortType)
	args := r.URL.Query()
	for _, arg := range args["sort"] {
		sp := strings.Split(arg, "_")
		t := sp[0]
		a := sp[1]
		if strings.ToLower(t) == "desc" {
			sortMap[a] = DESC
		} else {
			sortMap[a] = ASC
		}
	}
	sort.Sort(customSort{tracks, func(x, y *Track) bool {
		for k, v := range sortMap {
			kl := strings.ToLower(k)
			if kl == "artist" {
				if x.Artist != y.Artist {
					if v == DESC {
						return x.Artist > y.Artist
					}
					return x.Artist < y.Artist
				}
			}
			if kl == "title" {
				if x.Title != y.Title {
					if v == DESC {
						return x.Title > y.Title
					}
					return x.Title < y.Title
				}
			}
			if kl == "album" {
				if x.Album != y.Album {
					if v == DESC {
						return x.Album > y.Album
					}
					return x.Album < y.Album
				}
			}
			if kl == "year" {
				if x.Year != y.Year {
					if v == DESC {
						return x.Year > y.Year
					}
					return x.Year < y.Year
				}
			}
			if kl == "length" {
				if x.Length != y.Length {
					if v == DESC {
						return x.Length > y.Length
					}
					return x.Length < y.Length
				}
			}
		}
		return false
	}})
	res := Result{}
	for _, track := range tracks {
		tm := TrackMeta{Tr: track}
		res.Items = append(res.Items, tm)
	}
	TRACKS_TEMPLATE.Execute(w, res)
}

func main() {
	http.HandleFunc("/tracks", handler)
	log.Fatal(
		http.ListenAndServe("localhost:8000", nil),
	)
}

type customSort struct {
	t    []*Track
	less func(x, y *Track) bool
}

func (x customSort) Len() int           { return len(x.t) }
func (x customSort) Less(i, j int) bool { return x.less(x.t[i], x.t[j]) }
func (x customSort) Swap(i, j int)      { x.t[i], x.t[j] = x.t[j], x.t[i] }
