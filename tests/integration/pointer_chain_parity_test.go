package integration_test

import "testing"

// a chain of pointers used to be walked end to end by every nil check, and a
// pointer to a nil slice answered as if it were nil itself.
func TestPointerChains(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Number *Number

func add1(x *Number) *Number {
	e := new(Number)
	*e = x
	return e
}

func count(x *Number) int {
	if x == nil {
		return 0
	}
	return count(*x) + 1
}

func main() {
	var n *Number
	for i := 0; i < 2000; i++ {
		n = add1(n)
	}
	fmt.Println(count(n), n == nil)

	var s []int
	ps := &s
	fmt.Println(ps == nil, *ps == nil, len(*ps))
	*ps = append(*ps, 1, 2)
	fmt.Println(s, ps != nil)

	var m map[string]int
	pm := &m
	fmt.Println(pm == nil, *pm == nil)

	var ip *int
	fmt.Println(ip == nil)
	x := 4
	ip = &x
	*ip += 3
	fmt.Println(ip == nil, x, *ip)
}
`)
}
