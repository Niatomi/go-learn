package archive

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type Decoder interface {
	Decode(r io.Reader) Archieve
	Suffix() string
}

var KnownDecoders = []Decoder{}

type Archieve struct {
	Data []byte
}

func OpenArchieve(path string) (*Archieve, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	for _, decoder := range KnownDecoders {
		if !strings.HasSuffix(f.Name(), decoder.Suffix()) {
			continue
		}
		arch := decoder.Decode(f)
		return &arch, nil
	}
	return nil, fmt.Errorf("%s not supported", f.Name())
}
