package integration_test

import "testing"

func TestBufioPackageParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
)

func main() {
	fmt.Println(bufio.MaxScanTokenSize)
	fmt.Println(bufio.ErrInvalidUnreadByte, bufio.ErrInvalidUnreadRune, bufio.ErrBufferFull, bufio.ErrNegativeCount)

	sentinels := []error{
		bufio.ErrAdvanceTooFar,
		bufio.ErrBadReadCount,
		bufio.ErrFinalToken,
		bufio.ErrNegativeAdvance,
		bufio.ErrTooLong,
	}

	for _, err := range sentinels {
		fmt.Println(err, errors.Is(err, err))
	}

	var reader *bufio.Reader = bufio.NewReader(strings.NewReader("hello world"))
	fmt.Println(reader.Size(), reader.Buffered())

	peeked, err := reader.Peek(5)
	fmt.Println(string(peeked), err)

	first, err := reader.ReadByte()
	fmt.Println(string(first), err)
	fmt.Println(reader.UnreadByte())

	word, err := reader.ReadString(' ')
	fmt.Println(word, err)

	runeValue, runeSize, err := reader.ReadRune()
	fmt.Println(string(runeValue), runeSize, err)
	fmt.Println(reader.UnreadRune())

	rest, err := reader.ReadBytes('\n')
	fmt.Println(string(rest), err == io.EOF)

	sliceReader := bufio.NewReaderSize(strings.NewReader("abcdef"), 4)
	slice, err := sliceReader.ReadSlice('c')
	fmt.Println(string(slice), err, sliceReader.Buffered())

	lineReader := bufio.NewReader(strings.NewReader("first\r\nsecond"))
	line, prefix, err := lineReader.ReadLine()
	fmt.Println(string(line), prefix, err)

	skipReader := bufio.NewReader(strings.NewReader("abcdef"))
	discarded, err := skipReader.Discard(2)
	fmt.Println(discarded, err, skipReader.Buffered())

	var sink bytes.Buffer
	var writer *bufio.Writer = bufio.NewWriterSize(&sink, 8)
	fmt.Println(writer.Size(), writer.Available(), writer.Buffered())

	written, err := writer.Write([]byte("ab"))
	fmt.Println(written, err)
	written, err = writer.WriteString("cd")
	fmt.Println(written, err)
	written, err = writer.WriteRune('é')
	fmt.Println(written, err)
	err = writer.WriteByte('!')
	fmt.Println(err)
	fmt.Println(writer.Buffered(), writer.Flush(), sink.String(), writer.Buffered())

	var readWriter *bufio.ReadWriter = bufio.NewReadWriter(
		bufio.NewReader(strings.NewReader("hi there")),
		bufio.NewWriter(&bytes.Buffer{}),
	)
	joined, err := readWriter.ReadString(' ')
	fmt.Println(joined, err)
	written, err = readWriter.WriteString("ok")
	fmt.Println(written, err, readWriter.Writer.Flush())

	var split bufio.SplitFunc = bufio.ScanWords
	var scanner *bufio.Scanner = bufio.NewScanner(strings.NewReader("one two\nthree"))
	scanner.Split(split)
	scanner.Buffer(make([]byte, 8), 32)

	for scanner.Scan() {
		fmt.Println(scanner.Text(), len(scanner.Bytes()))
	}
	fmt.Println(scanner.Err())

	lineScanner := bufio.NewScanner(strings.NewReader("a\nb"))
	for lineScanner.Scan() {
		fmt.Println(lineScanner.Text())
	}
	fmt.Println(lineScanner.Err())

	byteScanner := bufio.NewScanner(strings.NewReader("xy"))
	byteScanner.Split(bufio.ScanBytes)
	for byteScanner.Scan() {
		fmt.Println(byteScanner.Text())
	}

	runeScanner := bufio.NewScanner(strings.NewReader("éz"))
	runeScanner.Split(bufio.ScanRunes)
	for runeScanner.Scan() {
		fmt.Println(runeScanner.Text())
	}

	advance, token, err := bufio.ScanLines([]byte("last"), true)
	fmt.Println(advance, string(token), err)
}
`)
}
