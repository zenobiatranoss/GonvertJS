package integration_test

import "testing"

func TestRegexpIdentityEscapesParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"regexp"
)

func main() {
	r := regexp.MustCompile(`+"`"+`\A\s*(?:export\s+)?([\w\.]+)(?:\s*=\s*|:\s+?)('(?:\'|[^'])*'|"(?:\"|[^"])*"|[^#\n]+)?\s*(?:\s*\#.*)?\z`+"`"+`)
	fmt.Println(r.MatchString("FOO=bar"))
	fmt.Println(r.MatchString("export FOO=bar"))
	fmt.Println(r.MatchString("A=B # comment"))
}
`)
}
