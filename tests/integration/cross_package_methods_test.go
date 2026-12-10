package integration_test

import (
	"os"
	"path/filepath"
	"testing"
)

// methods of named numbers, strings, slices and maps that another package of the
// program declares are called by the package that uses them
func TestMethodsOfNamedTypesAcrossPackages(t *testing.T) {
	dir := t.TempDir()

	files := map[string]string{
		"go.mod": "module example.com/pk\n\ngo 1.24\n",
		"enc/enc.go": `package enc

import "strings"

type WordEncoder byte

const (
	B WordEncoder = 'b'
	Q WordEncoder = 'q'
)

func (e WordEncoder) Encode(s string) string { return string(rune(e)) + ":" + strings.ToUpper(s) }

var Default = Q

type Level int

func (l Level) String() string { return [...]string{"low", "high"}[l] }

const High Level = 1

type Names []string

func (n Names) Join() string {
	out := ""
	for _, s := range n {
		out += s + ","
	}
	return out
}

type Set map[string]bool

func (s Set) Has(k string) bool { return s[k] }

var Common = Names{"a", "b"}
`,
		"main.go": `package main

import (
	"fmt"

	"example.com/pk/enc"
)

type Stringer interface{ String() string }

func main() {
	fmt.Println(enc.B.Encode("x"), enc.Q.Encode("y"), enc.Default.Encode("z"))
	fmt.Println(enc.High, enc.High.String())
	var e enc.WordEncoder = enc.B
	fmt.Println(e.Encode("w"))
	f := e.Encode
	fmt.Println(f("v"), enc.WordEncoder.Encode(enc.Q, "u"))
	fmt.Println(enc.Common.Join(), enc.Names{"x"}.Join(), enc.Set{"k": true}.Has("k"))
	var s Stringer = enc.High
	fmt.Println(s.String(), s)
	fmt.Printf("%v %d %s\n", enc.High, enc.High, enc.High)
}
`,
	}

	for name, content := range files {
		path := filepath.Join(dir, name)

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	runParityTestInDir(t, dir)
}
