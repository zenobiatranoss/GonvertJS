package integration_test

import "testing"

func TestMultiValueDeclarationParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

var calls int

func values() (int, int, int) {
	calls++
	return 1, 2, 3
}

var a, b, c = values()

func main() {
	fmt.Println(a, b, c, calls)
}`)
}

func TestMultiValueCallArgumentParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func format() (string, int) { return "%d", 7 }

func appendValues() ([]int, int) { return []int{1, 2}, 3 }

func complexValues() (float64, float64) { return 5, 7 }

func main() {
	fmt.Println(fmt.Sprintf(format()))
	fmt.Println(append(appendValues()))
	fmt.Println(complex(complexValues()))
}`)
}

func TestMultiValueFuncLiteralParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	a, b, c, d := func(i int) (int, int, int, int) { return 1, i, 3, 4 }(2)
	fmt.Println(a, b, c, d)
}`)
}
