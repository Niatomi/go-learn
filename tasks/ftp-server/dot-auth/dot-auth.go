package dotauth

import (
	"bufio"
	"io"
	"os"
	"strings"
)

type DotAuthStorage struct {
	items map[string]string
}

func MustParse(p string) *DotAuthStorage {
	f, err := os.Open(p)
	if err != nil {
		panic(err)
	}
	rawData, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}
	items := make(map[string]string)
	input := bufio.NewScanner(strings.NewReader(string(rawData)))
	input.Split(bufio.ScanLines)
	for {
		err := input.Scan()
		if !err {
			break
		}
		args := strings.Split(input.Text(), ";")
		if len(args) != 2 {
			continue
		}
		user, pwd := args[0], args[1]
		items[user] = pwd
	}
	return &DotAuthStorage{
		items,
	}
}

func (d *DotAuthStorage) Verify(user string, pwd string) bool {
	res := false
	for k, v := range d.items {
		if user != k {
			continue
		}
		if pwd != v {
			continue
		}
		res = true
		break
	}
	return res
}
