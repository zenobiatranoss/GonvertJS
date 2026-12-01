package integration_test

import "testing"

func TestGenericFunctionValuesUseInferredTypeArguments(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func identity[P any](value P) P {
	return value
}

func zero[P, Q any](value P) Q {
	var result Q
	return result
}

func callIdentity(fn func(int) int, value int) int {
	return fn(value)
}

func callZero(fn func(int) string, value int) string {
	return fn(value)
}

func main() {
	var first func(int) int = identity
	var second func(int) string = zero

	fmt.Println(first(7), second(7))
	fmt.Println(identity(8), zero[int, string](8))
	fmt.Println(callIdentity(identity, 9), callZero(zero, 9))
}
`)
}

func TestAddressOfFieldThroughNilPointerPanics(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type point struct {
	x int
	y int
}

func address(p *point) *int {
	return &p.y
}

func mustPanic() {
	defer func() {
		if recover() == nil {
			fmt.Println("missing panic")
			return
		}
		fmt.Println("nil pointer address panic")
	}()

	address(nil)
}

func main() {
	mustPanic()
}
`)
}
