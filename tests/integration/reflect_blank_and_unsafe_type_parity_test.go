package integration_test

import "testing"

func TestReflectBlankFieldAndUnsafePointerTypeParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type named struct {
	a, _, c int
}

func main() {
	anonymous := struct{ a, _, c int }{1, 2, 3}
	value := named{4, 5, 6}
	fmt.Println(reflect.ValueOf(anonymous).Field(1).Int(), reflect.ValueOf(value).Field(1).Int())

	pointerType := reflect.TypeOf(unsafe.Pointer(nil))
	fmt.Println(pointerType.PkgPath(), pointerType.String())
}`)
}
