package integration_test

import "testing"

func TestFailedCommaOKAssertionUsesTargetZero(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type count int
type point struct {
	x int
}

var first, second any = any(nil).(bool)

func main() {
	fmt.Println(first, second)

	var value any

	boolean, ok := value.(bool)
	fmt.Println(boolean, ok)

	number, ok := value.(int)
	fmt.Println(number, ok)

	named, ok := value.(count)
	fmt.Println(named, ok)

	text, ok := value.(string)
	fmt.Println(text == "", ok)

	pointer, ok := value.(*point)
	fmt.Println(pointer == nil, ok)
	fmt.Println(pointer == (*point)(nil))
	fmt.Println(any(pointer) == any((*point)(nil)))

	slice, ok := value.([]int)
	fmt.Println(slice == nil, ok)

	mapping, ok := value.(map[string]int)
	fmt.Println(mapping == nil, ok)

	array, ok := value.([2]int)
	fmt.Println(array, ok)
}
`)
}

func TestBuiltinPrintFormattingParity(t *testing.T) {
	runParityTest(t, `package main

import "math"

func values() (int16, float64, string) {
	return -42, 42.0, "x"
}

func main() {
	print(values())
	println(values())
	print(1, 2, "x", 3)
	println(1, 2, "x", 3)
	println(math.Copysign(0, -1))
}
`)
}
