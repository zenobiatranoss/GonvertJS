package integration_test

import "testing"

func TestBlankParameterParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func h(_ int, _ string) {
}

func main() {
	g := func(_ int, _ string) {}
	h(1, "x")
	g(2, "y")
	fmt.Println("ok")
}`)
}
