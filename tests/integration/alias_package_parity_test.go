package integration_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zenobiatranoss/GonvertJS/compiler"
)

// An alias of a type another package declares is the same type as far as the
// program is concerned, so a value built through the alias has the fields and
// methods of the type it names, even when the alias names another alias of
// that type.
func TestTypeAliasAcrossPackages(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib")

	if err := os.MkdirAll(libDir, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/aliasproject\n\ngo 1.24.4\n"), 0644); err != nil {
		t.Fatal(err)
	}

	libSource := `package lib

type Base struct {
	A int
}

func (b Base) Value() int { return b.A }
func (b *Base) Set(v int) { b.A = v }

type Wrapped = Base
`

	if err := os.WriteFile(filepath.Join(libDir, "lib.go"), []byte(libSource), 0644); err != nil {
		t.Fatal(err)
	}

	mainSource := `package main

import (
	"fmt"

	"example.com/aliasproject/lib"
)

type Alias = lib.Wrapped
type Chain = Alias
type Pointer = *lib.Base

func main() {
	a := Alias{A: 3}
	fmt.Println(a.Value(), a.A)

	c := Chain{A: 4}
	fmt.Printf("%T %v %d\n", c, c, c.Value())

	p := Pointer(&c)
	p.Set(9)
	fmt.Println(c.A)

	var held any = c
	switch v := held.(type) {
	case Chain:
		fmt.Println("chain", v.A)
	default:
		fmt.Println("other")
	}

	if v, ok := held.(Alias); ok {
		fmt.Println("assert", v.A)
	}
}
`

	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte(mainSource), 0644); err != nil {
		t.Fatal(err)
	}

	goRun := exec.Command("go", "run", ".")
	goRun.Dir = root
	goOutput, err := goRun.CombinedOutput()
	if err != nil {
		t.Fatalf("go run failed: %v\n%s", err, goOutput)
	}

	output, err := compiler.CompileProject(root)
	if err != nil {
		t.Fatalf("compile project: %v", err)
	}

	jsPath := filepath.Join(root, "main.js")
	if err := os.WriteFile(jsPath, []byte(output), 0644); err != nil {
		t.Fatal(err)
	}

	jsOutput, err := exec.Command("node", jsPath).CombinedOutput()
	if err != nil {
		t.Fatalf("generated JavaScript failed: %v\n%s", err, jsOutput)
	}

	if strings.TrimSpace(string(goOutput)) != strings.TrimSpace(string(jsOutput)) {
		t.Fatalf("output mismatch\ngo:\n%s\njs:\n%s", goOutput, jsOutput)
	}
}
