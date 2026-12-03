package integration_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zenobiatranoss/GonvertJS/compiler"
)

// A struct field whose type is a struct declared in the same package has a type
// that reflect can name and describe, whatever the module path is. The field is
// reached by walking the struct the way a decoder does, and writes through the
// walk reach the value.
func TestReflectNestedStructFieldType(t *testing.T) {
	root := t.TempDir()

	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/nestedfield\n\ngo 1.24.4\n"), 0644); err != nil {
		t.Fatal(err)
	}

	source := `package main

import (
	"fmt"
	"reflect"
)

type Address struct {
	City string
	Zip  string
}

type Person struct {
	Name    string
	Address Address
}

func main() {
	var p Person
	v := reflect.ValueOf(&p).Elem()

	fieldType := v.Type().Field(1)
	fmt.Println(fieldType.Name, fieldType.Type.String(), fieldType.Type.Name(), fieldType.Type.NumField())

	addr := v.Field(1)
	fmt.Println(addr.Kind(), addr.Type().Name(), addr.Type().NumField(), addr.Type().PkgPath())

	city := addr.Field(0)
	fmt.Println(city.Kind(), city.CanSet())
	city.SetString("paris")
	fmt.Println(p.Address.City)

	values := []reflect.Value{v}
	field := values[0].Field(1)
	fmt.Println(field.Type().Name(), field.Type().NumField())
	field.Field(1).SetString("75001")
	fmt.Println(p.Address.Zip)
}
`

	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte(source), 0644); err != nil {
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
