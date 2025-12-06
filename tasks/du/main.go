package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"sync"
	"time"
)

type FileInfo struct {
	Name      string
	FileCount int
	FileSize  int
}

func walkDir(name string, wg *sync.WaitGroup, fileInfo chan<- FileInfo) {
	wg.Add(1)
	defer wg.Done()

	entry, err := os.ReadDir(name)
	if err != nil {
		log.Fatal(err)
		return
	}
	fileSize := 0
	fileCount := 0
	for _, e := range entry {
		//time.Sleep(100 * time.Millisecond)
		fullPath := path.Join(name, e.Name())
		fileCount++
		if e.IsDir() {
			go walkDir(fullPath, wg, fileInfo)
		} else {
			stat, err := os.Stat(fullPath)
			if err != nil {
				log.Fatal(err)
				continue
			}
			fileSize += int(stat.Size())
		}
	}
	fileInfo <- FileInfo{
		Name:      name,
		FileCount: fileCount,
		FileSize:  fileSize,
	}
}

func main() {
	root := "."
	if len(os.Args) >= 2 {
		root = os.Args[1]
	}

	fileInfoChan := make(chan FileInfo, 10)

	wg := sync.WaitGroup{}
	go walkDir(root, &wg, fileInfoChan)
	go func() {
		for {
			fileInfo, ok := <-fileInfoChan
			if !ok {
				break
			}
			fmt.Println(fileInfo.Name, fileInfo.FileSize, fileInfo.FileCount)
		}
	}()
	time.Sleep(10 * time.Millisecond)
	wg.Wait()
	close(fileInfoChan)
}
