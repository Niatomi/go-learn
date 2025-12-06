package main

import (
	"fmt"
	"sync"
	"time"
)

var counterMutex = sync.Mutex{}

func pingPong(counter *int, playerChan chan<- string, enemyChan <-chan string, runFirst bool) {
	if runFirst {
		playerChan <- "PING"
	}
	for {
		counterMutex.Lock()
		*counter++
		counterMutex.Unlock()

		val := <-enemyChan
		if val == "PONG" {
			playerChan <- "PING"
			continue
		}
		playerChan <- "PONG"
	}
}
func main() {

	counterAmmount := 0
	player1 := make(chan string)
	player2 := make(chan string)

	go pingPong(&counterAmmount, player1, player2, true)
	go pingPong(&counterAmmount, player2, player1, false)

	t := time.NewTicker(time.Second)
	for {
		<-t.C
		fmt.Printf("Throughput: %v i/s\n", counterAmmount)
		counterAmmount = 0
	}
}
