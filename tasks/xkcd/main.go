package main

import (
	"fmt"
	"os"
	"strconv"
	localstorage "xkcd/local_storage"
	"xkcd/xkcd"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Enter comic number!")
		return
	}
	comicsNumberRaw := os.Args[1]
	comicsNumber, err := strconv.Atoi(comicsNumberRaw)
	if err != nil {
		fmt.Printf("Incorrect number: %v\n", err)
		return
	}
	fmt.Println(comicsNumberRaw)

	if !localstorage.IsDbExists() {
		items, err := xkcd.DownloadAll()
		if err != nil {
			panic(err)
		}
		localstorage.Save(items)
	}
	items, err := localstorage.GetAllData[[]xkcd.Item]()
	if err != nil {
		panic(err)
	}
	itemsMap := make(map[int]*xkcd.Item)

	for _, item := range *items {
		itemsMap[item.Num] = &item
	}

	probComic := itemsMap[comicsNumber]
	if probComic == nil {
		fmt.Printf("No comics with by number: %v\n", comicsNumber)
		return
	}
	fmt.Println(probComic.Transcript)
}
