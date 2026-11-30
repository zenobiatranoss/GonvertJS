package integration_test

import "testing"

func TestUnsafeRunParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"unsafe"
)

func main() {
	values := []byte("hello")
	pointer := unsafe.SliceData(values)
	fmt.Println("slice", string(unsafe.Slice(pointer, len(values))))

	text := "world"
	textPointer := unsafe.StringData(text)
	fmt.Println("string", unsafe.String(textPointer, len(text)))

	var single byte = 'A'
	fmt.Println("single", unsafe.String(&single, 1))
}`)
}
