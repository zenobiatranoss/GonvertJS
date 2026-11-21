package integration_test

import "testing"

func TestBlankFieldStructParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"unsafe"
)

type T struct{ _, _, _ int }
type U struct{ _ struct{ a int } }

func main() {
	first := *(*T)(unsafe.Pointer(&struct{ x, y, z int }{1, 2, 3}))
	second := *(*T)(unsafe.Pointer(&struct{ x, y, z int }{4, 5, 6}))
	fmt.Println(first == second)

	var a, b interface{}
	a = *(*U)(unsafe.Pointer(&struct{ x int }{1}))
	b = *(*U)(unsafe.Pointer(&struct{ x int }{2}))
	fmt.Println(a == b)
}`)
}
