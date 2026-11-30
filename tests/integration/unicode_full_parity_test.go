package integration_test

import "testing"

func TestUnicodeFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"unicode"
)

func main() {
	fmt.Println("version", unicode.Version)
	fmt.Println("classes", unicode.IsLetter('A'), unicode.IsDigit('7'), unicode.IsSpace(' '))
	fmt.Println("tables", unicode.Is(unicode.Latin, 'é'), unicode.In('a', unicode.L, unicode.Latin))
	fmt.Println("limits", unicode.MaxCase, unicode.MaxRune)

	var special unicode.SpecialCase
	var orbit unicode.CaseRange
	var small unicode.Range16
	var wide unicode.Range32
	var table unicode.RangeTable
	fmt.Printf("types %T %T %T %T %T\n", special, orbit, small, wide, table)
}`)
}
