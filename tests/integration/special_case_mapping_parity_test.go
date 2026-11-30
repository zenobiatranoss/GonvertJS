package integration_test

import "testing"

func TestSpecialCaseMappingParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
)

func main() {
	var special unicode.SpecialCase
	text := "IiİıABC"
	fmt.Println("strings", strings.ToLowerSpecial(special, text), strings.ToTitleSpecial(special, text), strings.ToUpperSpecial(special, text))
	fmt.Println("turkish", strings.ToLowerSpecial(unicode.TurkishCase, text), strings.ToTitleSpecial(unicode.TurkishCase, text), strings.ToUpperSpecial(unicode.TurkishCase, text))
	fmt.Println("azeri", strings.ToLowerSpecial(unicode.AzeriCase, "Iİiı"), strings.ToUpperSpecial(unicode.AzeriCase, "Iİiı"))

	custom := unicode.SpecialCase{unicode.CaseRange{Lo: 'A', Hi: 'A', Delta: [unicode.MaxCase]rune{0, 'B' - 'A', 0}}}
	fmt.Println("custom", strings.ToLowerSpecial(custom, "aA"), strings.ToUpperSpecial(custom, "aA"))

	raw := []byte(text)
	fmt.Println("bytes", string(bytes.ToLowerSpecial(unicode.TurkishCase, raw)), string(bytes.ToTitleSpecial(unicode.TurkishCase, raw)), string(bytes.ToUpperSpecial(unicode.TurkishCase, raw)))
}`)
}
