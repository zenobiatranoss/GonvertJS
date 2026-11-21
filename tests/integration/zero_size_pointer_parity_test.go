package integration_test

import "testing"

func TestZeroSizePointerParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

var x, y [0]int
var p, q = new([0]int), new([0]int)

func main() {
	fmt.Println(p == q, &x == p, &y == p)
}`)
}
