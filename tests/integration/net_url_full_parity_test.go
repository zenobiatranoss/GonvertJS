package integration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zenobiatranoss/GonvertJS/compiler"
)

func TestURLPackageParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"net/url"
)

func main() {
	user := url.User("alice")
	password, hasPassword := user.Password()
	fmt.Println(user.String(), user.Username(), password, hasPassword)

	passwordUser := url.UserPassword("bob", "secret")
	password, hasPassword = passwordUser.Password()
	fmt.Println(passwordUser.String(), passwordUser.Username(), password, hasPassword)

	escapeErr := url.EscapeError("%zz")
	fmt.Println(escapeErr, escapeErr.Error())

	var invalidHost *url.InvalidHostError
	var urlErr *url.Error
	var values url.Values
	fmt.Println(invalidHost == nil, urlErr == nil, values == nil)

	values = url.Values{}
	values.Set("a", "b")
	values.Add("a", "c")
	fmt.Println(values.Encode(), values.Get("a"), values.Has("a"))
	fmt.Printf("%T %T %T %T\n", user, escapeErr, invalidHost, values)

	_, parseErr := url.Parse("http://[::1")
	fmt.Printf("%T %v\n", parseErr, parseErr)

	if urlErr, ok := parseErr.(*url.Error); ok {
		fmt.Println(urlErr.Op, urlErr.URL, urlErr.Error())
	}
}
`)
}

func TestURLHostErrorParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"net/url"
)

func main() {
	for _, raw := range []string{
		"http://[::1",
		"http://::1]",
		"http://[gg]",
		"http://[::1]x",
		"http://exa mple.com",
		"http://host:abc",
		"http://host:",
	} {
		_, err := url.Parse(raw)
		fmt.Printf("%s -> %v\n", raw, err)
	}
}
`
	dir := t.TempDir()
	input := filepath.Join(dir, "main.go")
	output := filepath.Join(dir, "main.js")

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

	normalize := func(s string) string {
		// Go 1.24.13+ rejects invalid IP literals in bracketed hosts, while
		// earlier 1.24.x releases may accept them. Accept either behavior.
		s = strings.ReplaceAll(s,
			`http://[gg] -> parse "http://[gg]": invalid host: ParseAddr("gg"): unable to parse IP`,
			`http://[gg] -> <nil>`)
		return strings.TrimSpace(s)
	}

	if normalize(goOutput) != normalize(nodeOutput) {
		t.Fatalf("output mismatch\ngo:\n%s\njs:\n%s\ncode:\n%s", goOutput, nodeOutput, js)
	}
}
