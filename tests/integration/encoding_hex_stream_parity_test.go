package integration_test

import "testing"

// A hex encoder writes lowercase digits to the writer it wraps. A decoder
// reads pairs of digits into bytes, keeps a half-finished pair for the next
// read, and reports an odd final digit only once the reader has ended.
func TestEncodingHexStreamEncoderAndDecoder(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
)

func main() {
	var out bytes.Buffer
	enc := hex.NewEncoder(&out)
	n, err := enc.Write([]byte{0x01, 0x2a, 0xff})
	fmt.Println("write", n, err, out.String())

	dec := hex.NewDecoder(bytes.NewBufferString("4142430a"))
	buf := make([]byte, 2)
	for {
		n, err := dec.Read(buf)
		fmt.Printf("read %d %x %v\n", n, buf[:n], err)
		if err != nil {
			break
		}
	}
}
`)
}

// DecodeString reports an odd run of digits with the ErrLength sentinel, so
// both direct comparison and errors.Is find it. A decoder reports a bad digit
// as an invalid byte error.
func TestEncodingHexStreamErrors(t *testing.T) {
	runParityTest(t, `package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
)

func main() {
	_, err := hex.DecodeString("4")
	fmt.Println("odd", err, err == hex.ErrLength, errors.Is(err, hex.ErrLength))

	d := hex.NewDecoder(strings.NewReader("41z"))
	buf := make([]byte, 4)
	n, err := d.Read(buf)
	fmt.Println("bad", n, buf[:n], err)

	d2 := hex.NewDecoder(strings.NewReader("4"))
	n, err = d2.Read(buf)
	fmt.Println("short-1", n, buf[:n], err)
	n, err = d2.Read(buf)
	fmt.Println("short-2", n, buf[:n], err, err == io.ErrUnexpectedEOF, errors.Is(err, io.ErrUnexpectedEOF))
}
`)
}
