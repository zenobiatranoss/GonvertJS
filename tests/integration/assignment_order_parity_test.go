package integration_test

import "testing"

func TestAssignmentOperandOrderParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

var trace string

func key() string {
	trace += "f"
	return "abc"
}

func pointer() *int {
	trace += "g"
	return new(int)
}

func numbers() (int, int) {
	trace += "h"
	return 123, 456
}

func index(n int) int {
	trace += "i"
	return n
}

func pair() (int, int) {
	trace += "r"
	return 7, 8
}

type item struct {
	value int
}

func main() {
	m := make(map[string]int)
	m[key()], *pointer() = numbers()
	fmt.Println(m["abc"], trace)

	trace = ""
	other := make(map[int]int)
	other[index(1)], other[index(2)] = 1, 2
	fmt.Println(other[1], other[2], trace)

	trace = ""
	a, b := new(int), new(int)
	*a, *b = pair()
	fmt.Println(*a, *b, trace)

	x := item{}
	p := &x
	p, p.value = new(item), 4
	fmt.Println(x.value, p.value)
}`)
}
