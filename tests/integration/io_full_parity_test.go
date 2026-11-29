package integration_test

import "testing"

func TestIOPackageParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
)

type writerAt struct {
	data []byte
}

func (w *writerAt) WriteAt(p []byte, off int64) (int, error) {
	if off < 0 || int(off) > len(w.data) {
		return 0, io.EOF
	}

	for index, value := range p {
		w.data[int(off)+index] = value
	}

	return len(p), nil
}

func main() {
	var reader io.Reader = strings.NewReader("hello")
	var writer io.Writer = &bytes.Buffer{}

	data, err := io.ReadAll(reader)
	fmt.Println(string(data), err == nil)

	written, err := io.Copy(writer, strings.NewReader("copy"))
	fmt.Println(written, err == nil, writer.(*bytes.Buffer).String())

	written, err = io.CopyBuffer(writer, strings.NewReader("buf"), make([]byte, 2))
	fmt.Println(written, err == nil)

	written, err = io.CopyN(writer, strings.NewReader("limit"), 3)
	fmt.Println(written, err == nil)

	full := make([]byte, 3)
	count, err := io.ReadFull(strings.NewReader("abcdef"), full)
	fmt.Println(count, err == nil, string(full))

	count, err = io.ReadAtLeast(strings.NewReader("abcdef"), full, 2)
	fmt.Println(count, err == nil)

	fmt.Println(io.SeekStart, io.SeekCurrent, io.SeekEnd, io.EOF.Error(), io.ErrClosedPipe.Error())

	section := io.NewSectionReader(strings.NewReader("abcdef"), 2, 3)
	sectionData, err := io.ReadAll(section)
	fmt.Println(string(sectionData), err)

	target := &writerAt{data: make([]byte, 4)}
	offsetWriter := io.NewOffsetWriter(target, 0)
	count, err = offsetWriter.Write([]byte("at"))
	fmt.Println(count, err, string(target.data))

	pr, pw := io.Pipe()
	go func() {
		pw.Write([]byte("pipe"))
		pw.Close()
	}()
	pipeData, err := io.ReadAll(pr)
	fmt.Println(string(pipeData), err == nil)

	pr2, pw2 := io.Pipe()
	cause := errors.New("reader stopped")
	pr2.CloseWithError(cause)
	_, err = pw2.Write([]byte("after"))
	fmt.Println(errors.Is(err, cause), err == io.ErrClosedPipe)

	pr3, pw3 := io.Pipe()
	writerCause := errors.New("writer stopped")
	pw3.CloseWithError(writerCause)
	_, err = pr3.Read(make([]byte, 2))
	fmt.Println(errors.Is(err, writerCause))
}
`)
}
