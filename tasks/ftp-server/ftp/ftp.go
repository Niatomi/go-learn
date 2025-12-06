package ftp

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path"
	"strconv"
	"strings"
)

const endMsg = "\r\n"

type DataType int

const (
	ASCII DataType = iota
	Blob
)

type FTPClient struct {
	conn           net.Conn
	chosenPath     string
	ActiveConnInfo *string
	dt             DataType
}
type Credentials struct {
	User string
	Pwd  string
}
type Command struct {
	Cmd string
	Arg *string
}

func NewClient(conn net.Conn, ftpRoot string) *FTPClient {
	return &FTPClient{
		conn,
		ftpRoot,
		nil,
		Blob,
	}
}

func (f *FTPClient) SendData(code int, desc string) error {
	msg := fmt.Sprintf("%v %v%v", code, desc, endMsg)
	if _, err := f.conn.Write([]byte(msg)); err != nil {
		return err
	}
	return nil
}

func (f *FTPClient) Welcome() error {
	err := f.SendData(220, "Фури Тут Пиздец client MGE edition")
	if err != nil {
		return err
	}
	return nil
}

func (f *FTPClient) GetCommand() (*Command, error) {
	buf := bytes.NewBuffer([]byte(""))
	for {
		if _, err := io.CopyN(buf, f.conn, 1); err != nil {
			return nil, err
		}
		if strings.HasSuffix(buf.String(), endMsg) {
			break
		}
	}
	s := buf.String()
	s = strings.ReplaceAll(s, endMsg, "")
	args := strings.Split(s, " ")
	cmd := Command{
		Cmd: args[0],
		Arg: nil,
	}
	if len(args) == 2 {
		cmd.Arg = &args[1]
	}
	return &cmd, nil
}

func (f *FTPClient) GetCreds() (*Credentials, error) {
	userCmd, err := f.GetCommand()
	if err != nil {
		return nil, err
	}
	err = f.SendData(331, "Сука, что делает этот тип?")
	pwdCmd, err := f.GetCommand()
	if err != nil {
		return nil, err
	}
	fmt.Println(userCmd, pwdCmd, *pwdCmd.Arg)
	creds := Credentials{
		User: *userCmd.Arg,
		Pwd:  *pwdCmd.Arg,
	}
	return &creds, nil
}

func (f *FTPClient) AuthOk() error {
	return f.SendData(230, "Саня, они тебя боятся")
}
func (f *FTPClient) AuthBad() error {
	return f.SendData(531, "ИДИ НАХУЙ ФУРИЁБ!")
}

func (f *FTPClient) Close() {
	err := f.conn.Close()
	if err != nil {
		log.Fatal(err)
	}
}

func SendOverActiveConn(dst string, data []byte) error {
	conn, err := net.Dial("tcp", dst)
	if err != nil {
		return err
	}
	defer conn.Close()
	buf := bytes.NewBuffer(data)
	if _, err = io.Copy(conn, buf); err != nil {
		return err
	}
	return nil
}

func (f *FTPClient) HandleRETR(cmd *Command) error {
	filePath := path.Join(f.chosenPath, *cmd.Arg)
	file, err := os.Open(filePath)
	if err != nil {
		return f.SendData(410, err.Error())
	}
	bytes, err := io.ReadAll(file)
	if err != nil {
		return f.SendData(410, err.Error())
	}
	stat, _ := os.Stat(filePath)
	out := fmt.Sprintf("Opening BINARY mod for %v (%v)", file.Name(), stat.Size())
	err = f.SendData(150, out)
	if err != nil {
		return f.SendData(410, err.Error())
	}
	err = SendOverActiveConn(*f.ActiveConnInfo, bytes)
	if err != nil {
		log.Fatal(err)
		return f.SendData(410, err.Error())
	}
	return f.SendData(210, "Файлы отправлены")
}
func (f *FTPClient) HandleLIST(cmd *Command) error {
	de, err := os.ReadDir(f.chosenPath)
	if err != nil {
		return err
	}
	buf := bytes.NewBuffer([]byte(""))
	for _, entry := range de {
		fullPath := path.Join(f.chosenPath, entry.Name())
		fi, err := os.Stat(fullPath)
		if err != nil {
			log.Fatal(err)
			continue
		}

		if entry.IsDir() {
			buf.WriteString("d")
		} else if entry.Type().IsRegular() {
			buf.WriteString("-")
		} else {
			buf.WriteString("|")
		}
		perm := fi.Mode().Perm().String()
		buf.WriteString(perm)
		buf.WriteString(" ")
		buf.WriteString("nia ")
		buf.WriteString("nia ")

		buf.WriteString(strconv.FormatInt(int64(fi.Size()), 10))
		buf.WriteString(" ")

		mt := fi.ModTime()
		month := strings.ToLower(mt.Month().String())[:3]
		buf.WriteString(month)
		buf.WriteString(" ")

		buf.WriteString(strconv.Itoa(mt.Day()))
		buf.WriteString(" ")

		buf.WriteString(strconv.Itoa(mt.Year()))
		buf.WriteString(" ")

		buf.WriteString(fi.Name())
		buf.WriteString(" ")

		buf.WriteString(endMsg)
	}
	fmt.Println(*f.ActiveConnInfo)
	err = f.SendData(150, "Opening BINARY mode")
	if err != nil {
		log.Fatal(err)
		return f.SendData(410, "Файлы не были отправлены")
	}
	err = SendOverActiveConn(*f.ActiveConnInfo, buf.Bytes())
	if err != nil {
		log.Fatal(err)
		return f.SendData(410, "Файлы не были отправлены")
	}
	return f.SendData(210, "Файлы отправлены")
}
func (f *FTPClient) HandleSYST(cmd *Command) error {
	return f.SendData(215, "UNIX Type: L8")
}
func (f *FTPClient) HandleQUIT(cmd *Command) error {
	return f.SendData(221, "Bye Bye")
}
func (f *FTPClient) HandleCWD(cmd *Command) error {
	f.chosenPath = path.Join(f.chosenPath, *cmd.Arg)
	return f.SendData(220, "Дверь в МГЕ не открывай")
}
func (f *FTPClient) HandleTYPE(cmd *Command) error {
	if cmd.Arg == nil {
		return fmt.Errorf("no args for TYPE req")
	}
	switch *cmd.Arg {
	case "A":
		f.dt = ASCII
	case "I":
		f.dt = Blob
	default:
		return fmt.Errorf("Unkown type")
	}
	return f.SendData(220, "Я в шоке, он меня уничтожил")
}
func (f *FTPClient) HandlePORT(cmd *Command) error {
	if cmd.Arg == nil {
		return fmt.Errorf("no args for PORT req")
	}
	ipRaw := *cmd.Arg
	ipInfo := strings.Split(ipRaw, ",")
	port := 0
	val, err := strconv.Atoi(ipInfo[4])
	if err != nil {
		return err
	}
	port += 256 * val
	val, err = strconv.Atoi(ipInfo[5])
	if err != nil {
		return err
	}
	port += val
	fullAddr := strings.Join(ipInfo[:4], ".") + ":" + strconv.FormatInt(int64(port), 10)
	f.ActiveConnInfo = &fullAddr
	return f.SendData(200, "Я в шкафу прячусь")
}
