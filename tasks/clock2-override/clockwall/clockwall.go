package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"text/tabwriter"
	"time"
)

var timeTable = make(map[string]time.Time)

func handleServer(name string, addr string) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer conn.Close()
	buf := bytes.NewBuffer([]byte(""))
	for {
		buf.Reset()
		if _, err := io.CopyN(buf, conn, 9); err != nil {
			log.Fatal(err)
			return
		}
		t, err := time.Parse("15:04:05\n", buf.String())
		if err != nil {
			log.Fatal(err)
			continue
		}
		timeTable[name] = t
		time.Sleep(1 * time.Millisecond)
	}
}

func printTimeTable() {
	fmt.Println("\033[2J")
	const format = "%v\t%v\n"
	tw := new(tabwriter.Writer).Init(os.Stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintf(tw, format, "Location", "Time")
	fmt.Fprintf(tw, format, "-----", "------")
	for loc, t := range timeTable {
		fmt.Fprintf(tw, format, loc, t.Format("15:04:05\n"))
	}
	tw.Flush()
}

func main() {
	args := os.Args[1:]
	for _, arg := range args {
		s := strings.Split(arg, "=")
		name, addr := s[0], s[1]
		go handleServer(name, addr)
	}
	for {
		printTimeTable()
		time.Sleep(100 * time.Millisecond)
	}
}
