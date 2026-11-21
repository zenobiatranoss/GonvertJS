package integration_test

import "testing"

func TestSliceToArrayConversionParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	s := make([]byte, 8, 10)
	for i := range s {
		s[i] = byte(i)
	}

	p := (*[8]byte)(s)
	fmt.Println("pointer", &p[0] == &s[0], (*p)[3], p)
	fmt.Println("array", [8]byte(s) == *p)

	var n []byte
	fmt.Println("nil", (*[0]byte)(n) == nil)

	z := make([]byte, 0)
	fmt.Println("empty", (*[0]byte)(z) != nil)

	type Int4 [4]int
	ii := []int{1, 2, 3, 4}
	q := (*Int4)(ii)
	fmt.Println("named", &q[0] == &ii[0], *q)
}`)
}
