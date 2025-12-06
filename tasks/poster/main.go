package main

import (
	"fmt"
	"os"
	"poster/omdb"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Enter film title!")
		return
	}
	filmTitle := os.Args[1]
	year := time.Now().Year()

	img, err := omdb.GetPoster(filmTitle, year)
	if err != nil {
		panic(err)
	}
	f, err := os.OpenFile("./poster.jpg", os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	f.Write(img)
}
