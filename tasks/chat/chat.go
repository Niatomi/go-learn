package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"time"
)

const SILENT_TIMEOUT = 5 * time.Second

type clientInChan chan<- string // an outgoing message channel

type Client struct {
	Username string
	C        clientInChan
}

type ClientManger struct {
	Messages chan string
	Leaving  chan Client
	Entering chan Client

	Clients map[string]Client

	Len int
}

var (
	cm = ClientManger{
		Messages: make(chan string, 32),
		Leaving:  make(chan Client, 32),
		Entering: make(chan Client, 32),

		Clients: make(map[string]Client),

		Len: 0,
	}
)

func broadcaster() {
	for {
		select {
		case msg := <-cm.Messages:
			for _, cli := range cm.Clients {
				cli.C <- msg
			}
		case cli := <-cm.Entering:
			cm.Len++
			cm.Clients[cli.Username] = cli
			cli.C <- fmt.Sprintf("INFO: Welcome %v!", cli.Username)
			cli.C <- fmt.Sprintf("INFO: Currently online users - %v", cm.Len)
			cm.Messages <- cli.Username + " has arrived"
		case cli := <-cm.Leaving:
			cm.Len--
			cm.Messages <- cli.Username + " has left"
			delete(cm.Clients, cli.Username)
		}
	}
}

//!-broadcaster

// !+handleConn
func handleConn(conn net.Conn) {
	defer conn.Close()
	ch := make(chan string) // outgoing client messages
	go clientWriter(conn, ch)

	conn.Write([]byte("Name yourself: "))
	client := Client{
		Username: "unknown",
		C:        ch,
	}
	silentTimeout := time.NewTicker(10 * time.Second)
	go func(clientInfo *Client) {
		<-silentTimeout.C
		fmt.Printf("Kill silent user %v\n", client.Username)
		cm.Leaving <- *clientInfo
		conn.Close()
		close(client.C)
	}(&client)

	usernameSet := false
	input := bufio.NewScanner(conn)
	for input.Scan() {
		silentTimeout.Reset(SILENT_TIMEOUT)
		if !usernameSet {
			client.Username = input.Text()
			usernameSet = true
			cm.Entering <- client
			continue
		}
		cm.Messages <- client.Username + ": " + input.Text()
	}

	cm.Leaving <- client
}

func clientWriter(conn net.Conn, ch <-chan string) {
	for {
		msg, ok := <-ch
		if !ok {
			break
		}
		fmt.Fprintln(conn, msg) // NOTE: ignoring network errors
	}
}

//!-handleConn

// !+main
func main() {
	listener, err := net.Listen("tcp", "localhost:8000")
	if err != nil {
		log.Fatal(err)
	}

	go broadcaster()
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go handleConn(conn)
	}
}

//!-main
