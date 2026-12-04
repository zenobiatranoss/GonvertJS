package integration_test

import "testing"

func TestUintBitnotTruncParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	m := uint(^uint(0))
	fmt.Println(m > 0)
	x := int(^uint(0) >> 1)
	fmt.Println(x > 0)
}
`)
}
