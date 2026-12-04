package integration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zenobiatranoss/GonvertJS/compiler"
)

func TestGoEmbedStringAndBytesParity(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "main.go")
	output := filepath.Join(dir, "main.js")

	if err := os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hello from embed\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// A byte that is not UTF-8 must survive the trip through the generated
	// JavaScript, which is a string of runes.
	if err := os.WriteFile(filepath.Join(dir, "raw.bin"), []byte{0x00, 0xff, 0x41}, 0644); err != nil {
		t.Fatal(err)
	}

	source := `package main

import (
	_ "embed"
	"fmt"
)

//go:embed hello.txt
var greeting string

//go:embed raw.bin
var raw []byte

func main() {
	fmt.Printf("%q %d\n", greeting, len(greeting))
	fmt.Printf("%q %d %v\n", raw, len(raw), raw[2] == 'A')
}
`

	if err := os.WriteFile(input, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	goOutput := runGoProgram(t, dir, "main.go")

	js, err := compiler.CompileFile(input)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}

	if err := os.WriteFile(output, []byte(js), 0644); err != nil {
		t.Fatal(err)
	}

	nodeOutput := runJavaScript(t, dir, "main.js")

	if strings.TrimSpace(goOutput) != strings.TrimSpace(nodeOutput) {
		t.Fatalf("output mismatch\ngo:\n%s\njs:\n%s\ncode:\n%s", goOutput, nodeOutput, js)
	}
}
