package integration_test

import "testing"

func TestMathCmplxBasicParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math/cmplx"
)

func main() {
	fmt.Println(cmplx.Abs(3 + 4i))
	fmt.Println(cmplx.Conj(1 + 2i))
	fmt.Println(cmplx.Phase(1i))
	fmt.Println(cmplx.IsNaN(cmplx.NaN()))
	fmt.Println(cmplx.IsInf(cmplx.Inf()))
	r, theta := cmplx.Polar(1 + 1i)
	fmt.Println(r > 1.4 && r < 1.42, theta > 0.78 && theta < 0.79)
	fmt.Println(cmplx.Rect(1, 0))
}
`)
}
