package main

import (
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	_ "image/png" // register PNG decoder
	"io"
	"os"
)

var ALLOWED_TYPES = []string{"jpeg", "png"}
var OUTPUT_FORMAT = flag.String("format", "jpeg", "Output format: allowed only: jpeg, png")

func toPNG(in io.Reader, out io.Writer) error {
	img, _, err := image.Decode(in)
	if err != nil {
		return err
	}
	return png.Encode(out, img)
}
func toJPEG(in io.Reader, out io.Writer) error {
	img, _, err := image.Decode(in)
	if err != nil {
		return err
	}
	return jpeg.Encode(out, img, &jpeg.Options{Quality: 95})
}

func main() {
	flag.Parse()
	contains := false
	for _, arg := range ALLOWED_TYPES {
		if arg == *OUTPUT_FORMAT {
			contains = true
			break
		}
	}
	if !contains {
		panic(fmt.Errorf("Output format %s not supported\n", *OUTPUT_FORMAT))
	}

	switch *OUTPUT_FORMAT {
	case "jpeg":
		if err := toJPEG(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "jpeg: %v\n", err)
			os.Exit(1)
		}
	case "png":
		if err := toPNG(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "jpeg: %v\n", err)
			os.Exit(1)
		}
	}
}
