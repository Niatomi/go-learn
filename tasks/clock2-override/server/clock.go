// Copyright © 2016 Alan A. A. Donovan & Brian W. Kernighan.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

// See page 222.

// Clock is a TCP server that periodically writes the time.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

var PORT = flag.Int("port", 8000, "Port")

func handleConn(c net.Conn) {
	fmt.Println("New conn: ", c.RemoteAddr().String())
	defer c.Close()
	for {
		_, err := io.WriteString(c, time.Now().Format("15:04:05\n"))
		if err != nil {
			return // e.g., client disconnected
		}
		fmt.Println("Wrote time for: ", c.RemoteAddr().String())
		time.Sleep(1 * time.Second)
	}
}

func main() {
	flag.Parse()
	addr := fmt.Sprintf("localhost:%v", *PORT)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	//!+
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Print(err) // e.g., connection aborted
			continue
		}
		go handleConn(conn) // handle connections concurrently
	}
	//!-
}
