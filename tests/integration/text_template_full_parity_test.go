package integration_test

import "testing"

func TestTextTemplateFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"text/template"
)

func writeFiles() {
	_ = os.Mkdir("tmpl", 0o755)
	_ = os.WriteFile("a.tmpl", []byte("root:{{template \"shared\" .}}\n"), 0o644)
	_ = os.WriteFile("b.tmpl", []byte("{{define \"shared\"}}<{{.}}>{{end}}\n"), 0o644)
	_ = os.WriteFile("tmpl/a.tmpl", []byte("root:{{template \"shared\" .}}\n"), 0o644)
	_ = os.WriteFile("tmpl/b.tmpl", []byte("{{define \"shared\"}}<{{.}}>{{end}}\n"), 0o644)
}

func show(t *template.Template, err error, data any) {
	if err != nil {
		fmt.Println("parse error", err)
		return
	}
	fmt.Println("name", t.Name())
	var out bytes.Buffer
	fmt.Println("execute", t.Execute(&out, data), fmt.Sprintf("%q", out.String()))
	out.Reset()
	fmt.Println("execute template", t.ExecuteTemplate(&out, "shared", data), fmt.Sprintf("%q", out.String()))
}

func main() {
	writeFiles()
	fmt.Printf("types %T %T %T\n", template.ExecError{}, template.FuncMap{}, template.New("x"))

	fmt.Println("html", template.HTMLEscapeString("a&b<>\"'\x00"))
	fmt.Println("html args", template.HTMLEscaper("a", 1, nil, true))
	var out bytes.Buffer
	template.HTMLEscape(&out, []byte("x&<y"))
	fmt.Printf("html writer %q\n", out.String())

	fmt.Println("js", template.JSEscapeString("a\\'\"<>&=\x01é\u2000"))
	fmt.Println("js args", template.JSEscaper("x", 2, false))
	out.Reset()
	template.JSEscape(&out, []byte("a\\'b"))
	fmt.Printf("js writer %q\n", out.String())
	fmt.Println("url", template.URLQueryEscaper("a b&c", 3))

	var truth bool
	var ok bool
	values := []any{nil, false, true, 0, 1, "", "x", []int{}, []int{1}, map[string]int{}, map[string]int{"a": 1}, struct{}{}}
	for _, value := range values {
		truth, ok = template.IsTrue(value)
		fmt.Println("truth", truth, ok)
	}
	var pointer *int
	truth, ok = template.IsTrue(pointer)
	fmt.Println("truth pointer", truth, ok)

	broken := template.Must(template.New("bad").Parse("{{.Missing}}"))
	var failure error
	failure = broken.Execute(&out, struct{}{})
	fmt.Printf("exec error %T %v\n", failure, failure)
	var execError template.ExecError
	fmt.Println("as", errors.As(failure, &execError), execError.Name, errors.Is(failure, errors.Unwrap(failure)))

	parsed, err := template.ParseFiles("a.tmpl", "b.tmpl")
	show(parsed, err, "v")
	parsed, err = template.ParseGlob("tmpl/*.tmpl")
	show(parsed, err, "g")
	parsed, err = template.ParseFS(os.DirFS("tmpl"), "*.tmpl")
	show(parsed, err, "f")

	_, err = template.ParseGlob("tmpl/*.nope")
	fmt.Println("glob none", err)
	_, err = template.ParseFiles()
	fmt.Println("files none", err)
	_, err = template.ParseFiles("missing.tmpl")
	fmt.Println("files missing", err != nil)

	base := template.Must(template.New("base").Parse("base"))
	_, err = base.ParseFiles("a.tmpl")
	fmt.Println("method files", err, base.Name())
	_, err = base.ParseGlob("*.tmpl")
	fmt.Println("method glob", err)
	_, err = base.ParseFS(os.DirFS("tmpl"), "*.tmpl")
	fmt.Println("method fs", err)
}`)
}
