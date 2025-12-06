package zip

import (
	"io"

	"gopl.io/draft/archieve-reader/archive"
)

func init() {
	archive.KnownDecoders = append(archive.KnownDecoders, ZipDecoder{})
}

type ZipDecoder struct{}

func (z ZipDecoder) Suffix() string {
	return "zip"
}
func (z ZipDecoder) Decode(r io.Reader) archive.Archieve {
	b, _ := io.ReadAll(r)
	return archive.Archieve{
		Data: b,
	}
}
