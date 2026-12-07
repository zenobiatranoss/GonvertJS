package integration_test

import "testing"

// Sums, differences and products that stay inside what a double holds exactly
// are answered as plain numbers. The edges around that, and the wrap of the
// width of the type, still have to come out as Go has them.
func TestWideIntegerArithmeticEdges(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math"
)

func main() {
	var a int = 1 << 52
	fmt.Println(a+a, a+a+1, a*2, a*3, a*4, a*a)
	b := int64(math.MaxInt64)
	fmt.Println(b+1, b+b, b*2, -b-2, b-(-1))
	c := int64(9007199254740991)
	fmt.Println(c+1, c+2, c*2, c*c, -c-1, -c-2)
	var u uint64 = 5
	fmt.Println(u-6, u-5, u*u, u*(1<<62), u*(1<<61))
	var v uint = math.MaxUint32
	fmt.Println(v+1, v*v, v*v+v, v*v*v)
	var w uint64 = math.MaxUint64
	fmt.Println(w+1, w+2, w*w, w-w, w*2)
	sum := 0
	for i := 0; i < 1000000; i++ {
		sum += i * i
	}
	fmt.Println(sum)
	x := 3037000500
	fmt.Println(x*x, x*x*x, (x-1)*(x-1))
	var m int64 = math.MinInt64
	fmt.Println(m-1, m+m, m*-1, m*2, -m)
}
`)
}
