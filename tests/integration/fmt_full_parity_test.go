package integration_test

import "testing"

func TestFmtPackageParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"fmt"
)

type named struct {
	Value string
}

func (n named) String() string {
	return "S:" + n.Value
}

type goNamed struct{}

func (goNamed) GoString() string {
	return "G"
}

type state struct{}

func (state) Write(data []byte) (int, error) {
	return len(data), nil
}

func (state) Flag(flag int) bool {
	return flag == int('+')
}

func (state) Width() (int, bool) {
	return 8, true
}

func (state) Precision() (int, bool) {
	return 3, true
}

func main() {
	count, err := fmt.Print("a", 1, "\n")
	fmt.Println(count, err)

	count, err = fmt.Printf("%s=%d\n", "b", 2)
	fmt.Println(count, err)

	count, err = fmt.Println("c", 3)
	fmt.Println(count, err)

	fmt.Println(fmt.Sprintf("%v", named{Value: "x"}))
	fmt.Println(fmt.Sprint(named{Value: "y"}, 4))
	fmt.Println(fmt.Sprintln("z", 5))
	fmt.Println(fmt.Sprintf("%#v", goNamed{}))

	var appended []byte
	appended = fmt.Append(appended, "z", 5)
	fmt.Println(string(appended))
	appended = fmt.Appendf(appended, "%d", 6)
	fmt.Println(string(appended))
	appended = fmt.Appendln(appended, "q", 7)
	fmt.Println(string(appended))

	var sink bytes.Buffer
	count, err = fmt.Fprint(&sink, "f", 1)
	fmt.Println(count, err, sink.String())
	sink.Reset()
	count, err = fmt.Fprintf(&sink, "%d-%s", 2, "g")
	fmt.Println(count, err, sink.String())
	sink.Reset()
	count, err = fmt.Fprintln(&sink, "h", 3)
	fmt.Println(count, err, sink.String())

	var stringer fmt.Stringer = named{Value: "s"}
	fmt.Println(stringer.String(), fmt.Sprintf("%v", stringer))
	var goStringer fmt.GoStringer = goNamed{}
	fmt.Println(goStringer.GoString())
	var formatter fmt.Formatter
	var scanState fmt.ScanState
	var scanner fmt.Scanner
	var formatState fmt.State
	fmt.Println(formatter == nil, scanState == nil, scanner == nil, formatState == nil)
	fmt.Println(fmt.FormatString(state{}, 'f'))
}
`)
}
