package integration_test

import "testing"

func TestPointerToInterfaceFormatParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

var x any
var y interface{}

var _ = &x == &y

func main() {
	fmt.Printf("%T\n", &x)
	fmt.Printf("%T\n", &y)
	fmt.Printf("%v\n", &x == &y)
}
`)
}
