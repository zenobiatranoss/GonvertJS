package integration_test

import "testing"

func TestComplexSliceZeroParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	values := make([]complex128, 3)
	fmt.Println(values)

	small := make([]complex64, 2)
	fmt.Println(small)

	small[1] = 1 + 2i
	fmt.Println(small)
}`)
}
