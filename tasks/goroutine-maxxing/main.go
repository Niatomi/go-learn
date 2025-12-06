package main

import (
	"fmt"
	"time"
)

func BypassConv(in <-chan int) chan int {
	c := make(chan int, 1000)
	go func() {
		for {
			msg := <-in
			//fmt.Println(i, msg)
			c <- msg
		}
	}()
	return c
}

func main() {
	goRoutinesCount := 0
	firstInput := make(chan int, 1000)
	lastOutput := firstInput
	var convTime time.Duration

	go func() {
		for {
			time.Sleep(200 * time.Millisecond)
			fmt.Printf("Current ammount of gouroutines: %v\n", goRoutinesCount)
			fmt.Printf("Conveiur time: %s\n\n", convTime)
		}
	}()

	for {
		lastOutput = BypassConv(lastOutput)
		goRoutinesCount++
		start := time.Now()
		firstInput <- 1
		<-lastOutput
		convTime = time.Since(start)

	}

}
