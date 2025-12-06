package tar

import (
	"io"

	"gopl.io/draft/archieve-reader/archive"
)

func init() {
	archive.KnownDecoders = append(archive.KnownDecoders, TarDecoder{})
}

type TarDecoder struct{}

func (z TarDecoder) Suffix() string {
	return "tar"
}
func (z TarDecoder) Decode(r io.Reader) archive.Archieve {
	b, _ := io.ReadAll(r)
	return archive.Archieve{
		Data: b,
	}
}
