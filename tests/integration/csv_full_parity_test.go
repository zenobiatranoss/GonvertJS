package integration_test

import "testing"

func TestCSVFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
)

func readAll(text string, setup func(*csv.Reader)) {
	reader := csv.NewReader(strings.NewReader(text))
	if setup != nil {
		setup(reader)
	}
	records, err := reader.ReadAll()
	fmt.Printf("all %q %#v %v\n", text, records, err)
}

func main() {
	fmt.Println("sentinels", csv.ErrBareQuote, csv.ErrQuote, csv.ErrFieldCount, csv.ErrTrailingComma)
	fmt.Println("sentinel identity", errors.Is(csv.ErrFieldCount, csv.ErrFieldCount),
		csv.ErrBareQuote == csv.ErrBareQuote, csv.ErrQuote == csv.ErrQuote)

	fmt.Printf("types %T %T %T %T\n", &csv.Reader{}, &csv.Writer{}, &csv.ParseError{}, csv.ErrQuote)

	readAll("a,b\n1,2\n", nil)
	readAll("a,b\r\n1,\"two\r\nlines\"\r\n", nil)
	readAll("# note\na,b\n\n1,2\n", nil)
	readAll("  a, b\n", func(r *csv.Reader) { r.TrimLeadingSpace = true })
	readAll("a;b\n", func(r *csv.Reader) { r.Comma = ';' })
	readAll("a,b\nc\n", nil)
	readAll("a,b\nc\n", func(r *csv.Reader) { r.FieldsPerRecord = -1 })
	readAll("a,b\nc\n", func(r *csv.Reader) { r.FieldsPerRecord = 1 })
	readAll("a\"b,c\n", nil)
	readAll("a\"b,c\n", func(r *csv.Reader) { r.LazyQuotes = true })
	readAll("a,\"b\"x\n", nil)
	readAll("a,\"b\"x\n", func(r *csv.Reader) { r.LazyQuotes = true })
	readAll("a,\"b\n", nil)
	readAll("a,\"b\n", func(r *csv.Reader) { r.LazyQuotes = true })
	readAll("a;b\n", func(r *csv.Reader) { r.Comma = '\n' })

	reader := csv.NewReader(strings.NewReader("a;b;c\n"))
	reader.Comma = ';'
	record, err := reader.Read()
	fmt.Printf("one %q %v\n", record, err)
	l0, c0 := reader.FieldPos(0)
	l1, c1 := reader.FieldPos(1)
	l2, c2 := reader.FieldPos(2)
	fmt.Println("fieldpos", l0, c0, l1, c1, l2, c2)
	fmt.Println("offset", reader.InputOffset())
	_, err = reader.Read()
	fmt.Println("eof", err == io.EOF, err)
	fmt.Println("after eof offset", reader.InputOffset())

	reused := csv.NewReader(strings.NewReader("a,b\nc,d\n"))
	reused.ReuseRecord = true
	first, _ := reused.Read()
	second, _ := reused.Read()
	fmt.Println("reuse", reflect.DeepEqual(first, second), first, second)

	var problem *csv.ParseError
	broken := csv.NewReader(strings.NewReader("a,b\nc\"d,e\n"))
	_, _ = broken.Read()
	_, err = broken.Read()
	fmt.Println("as", errors.As(err, &problem), problem != nil)
	if problem != nil {
		fmt.Println("parse fields", problem.StartLine, problem.Line, problem.Column, problem.Err, problem.Error())
		fmt.Println("parse unwrap", errors.Is(err, csv.ErrBareQuote), errors.Unwrap(err) == csv.ErrBareQuote)
	}

	var builder strings.Builder
	writer := csv.NewWriter(&builder)
	fmt.Println("write", writer.Write([]string{"a", "b\"c", "d,e", "f\ng", ""}))
	fmt.Println("held", builder.String() == "")
	writer.Flush()
	fmt.Printf("flushed %q %v\n", builder.String(), writer.Error())

	builder.Reset()
	writer = csv.NewWriter(&builder)
	writer.UseCRLF = true
	fmt.Println("crlf write", writer.WriteAll([][]string{{"a", "x\ry\nz"}, {"\\.", "plain"}}))
	fmt.Printf("crlf %q %v\n", builder.String(), writer.Error())

	builder.Reset()
	writer = csv.NewWriter(&builder)
	writer.Comma = ';'
	fmt.Println("comma write", writer.Write([]string{"a", "b;c"}))
	writer.Flush()
	fmt.Printf("comma %q %v\n", builder.String(), writer.Error())

	builder.Reset()
	writer = csv.NewWriter(&builder)
	writer.Comma = '"'
	fmt.Println("bad delim", writer.Write([]string{"a"}))
	fmt.Println("bad delim error", writer.Error(), errors.Is(writer.Error(), writer.Error()))

	fmt.Printf("final %q\n", builder.String())
}`)
}
