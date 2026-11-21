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

func TestUnsafeAddressIdentityParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	values := []byte("abc")
	header := *(*reflect.SliceHeader)(unsafe.Pointer(&values))
	if unsafe.Pointer(unsafe.SliceData(values)) != unsafe.Pointer(header.Data) {
		panic("slice data")
	}

	text := "abc"
	textHeader := (*reflect.StringHeader)(unsafe.Pointer(&text))
	if unsafe.Pointer(unsafe.StringData(text)) != unsafe.Pointer(textHeader.Data) {
		panic("string data")
	}

	letters := [5]byte{'m', 'o', 's', 'h', 'i'}
	if unsafe.String(&letters[0], uint64(len(letters))) != "moshi" {
		panic("array string")
	}

	fmt.Println("ok")
}`)
}
