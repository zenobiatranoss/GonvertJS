package integration_test

import "testing"

func TestMathFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("trig", math.Sin(0), math.Cos(0), math.Tan(0))
	fmt.Println("roots", math.Sqrt(16), math.Abs(-3), math.Round(1.5), math.Floor(1.5))
	fmt.Println("constants", math.Pi, math.E)

	var bessel0 func(float64) float64 = math.J0
	var bessel1 func(float64) float64 = math.J1
	var besselN func(int, float64) float64 = math.Jn
	var gamma func(float64) (float64, int) = math.Lgamma
	var y0 func(float64) float64 = math.Y0
	_, _, _, _, _ = bessel0, bessel1, besselN, gamma, y0
	fmt.Println("names", bessel0 != nil, bessel1 != nil, besselN != nil, gamma != nil, y0 != nil)
}`)
}
