package main

import (
	"fmt"
	"os"
	"time"
)

var done = make(chan bool)

func main() {
	go func() {
		os.Stdin.Read(make([]byte, 1))
		close(done)
	}()
	intsChan := make(chan int)
	go func() {
		for i := 0; ; i++ {
			intsChan <- i
			time.Sleep(2 * time.Second)
		}
	}()
	go func() {
		val, ok := <-done
		fmt.Println(val, ok)
		fmt.Println("Галя, у нас отмена 2")
	}()

outer:
	for {
		select {
		case val, ok := <-done:
			fmt.Println(val, ok)
			fmt.Println("Галя, у нас отмена")
			break outer
		case i, ok := <-intsChan:
			fmt.Println(i, ok)
		}
	}
}
