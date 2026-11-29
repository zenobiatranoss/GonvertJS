package integration_test

import "testing"

func TestMathRandFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math"
	"math/rand"
)

func main() {
	rand.Seed(42)

	fmt.Println("package", rand.Int() >= 0, rand.Int31() >= 0, rand.Int31n(100) < 100,
		rand.Int63n(100) < 100, rand.Intn(100) < 100, rand.Uint32() >= 0, rand.Uint64() >= 0)
	fmt.Println("floats", rand.Float32() < 1, rand.Float64() < 1, rand.ExpFloat64() > 0)
	value := rand.NormFloat64()
	fmt.Println("normal", !math.IsInf(value, 0) && !math.IsNaN(value))

	buffer := make([]byte, 5)
	count, err := rand.Read(buffer)
	fmt.Println("read", count == len(buffer), err == nil, len(buffer))

	r := rand.New(rand.NewSource(42))
	fmt.Println("seeded", r.Int31(), r.Int31n(100), r.Int63n(100), r.ExpFloat64(), r.NormFloat64())

	var src rand.Source = rand.NewSource(7)
	fmt.Println("source", src.Int63())
	if wide, ok := src.(rand.Source64); ok {
		fmt.Println("source64", wide.Uint64())
	}

	zipf := rand.NewZipf(r, 1.5, 1, 10)
	fmt.Println("zipf", zipf.Uint64(), zipf.Uint64())
}
`)
}
