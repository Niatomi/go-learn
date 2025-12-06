package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"

	dotauth "gopl.io/draft/ftp-server/dot-auth"
	"gopl.io/draft/ftp-server/ftp"
)

var AUTH_STORAGE = dotauth.MustParse("./.auth")
var FTP_STORAGE_ROOT = flag.String("root", "./ftp-storage", "Root folder of ftp")

func mustCopy(dst io.Writer, src io.Reader) error {
	if _, err := io.Copy(dst, src); err != nil {
		return err
	}
	return nil
}

func handleConn(conn net.Conn) {
	client := ftp.NewClient(conn, *FTP_STORAGE_ROOT)
	defer client.Close()
	err := client.Welcome()
	if err != nil {
		log.Fatal(err)
		return
	}
	creds, err := client.GetCreds()
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println(strconv.Quote(creds.Pwd), strconv.Quote(creds.User))
	if !AUTH_STORAGE.Verify(creds.User, creds.Pwd) {
		client.AuthBad()
		return
	}
	err = client.AuthOk()
	if err != nil {
		log.Fatal(err)
		return
	}
	for {
		cmd, err := client.GetCommand()
		if err != nil {
			log.Fatal(err)
			return
		}
		if cmd.Arg != nil {
			fmt.Println(cmd, *cmd.Arg)
		}
		switch cmd.Cmd {
		case "SYST":
			client.HandleSYST(cmd)
		case "PORT":
			client.HandlePORT(cmd)
		case "LIST":
			client.HandleLIST(cmd)
		case "CWD":
			client.HandleCWD(cmd)
		case "TYPE":
			client.HandleTYPE(cmd)
		case "RETR":
			client.HandleRETR(cmd)
		case "QUIT":
			client.HandleQUIT(cmd)
			return
		default:
			log.Fatal("Unknown cmd: ", cmd.Cmd)
		}
	}
}

func main() {
	serv, err := net.Listen("tcp", "localhost:7171")
	if err != nil {
		log.Fatal(err)
	}
	for {
		conn, err := serv.Accept()
		if err != nil {
			log.Fatal(err)
			continue
		}
		go handleConn(conn)
	}
}
