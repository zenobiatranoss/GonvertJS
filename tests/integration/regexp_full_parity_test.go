package integration_test

import "testing"

func TestRegexpPosixReaderAndTypeParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"fmt"
	"regexp"
)

func main() {
	compiled, err := regexp.CompilePOSIX("a|ab")
	fmt.Println(err == nil, compiled.FindString("ab"), compiled.String())

	var typed *regexp.Regexp = compiled
	fmt.Println(typed.MatchString("ab"), typed.NumSubexp())

	must := regexp.MustCompilePOSIX("a|ab")
	must.Longest()
	fmt.Println(must.FindString("ab"))

	var text bytes.Buffer
	text.WriteString("abc")

	matched, err := regexp.MatchReader("b.", &text)
	fmt.Println(matched, err == nil)

	bad, err := regexp.MatchReader("[", &text)
	fmt.Println(bad, err != nil)
}
`)
}
