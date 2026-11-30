package integration_test

import "testing"

func TestNilEmbeddedPromotedMethodParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type T []T

func (*T) Sum(args ...int) int {
	total := 0

	for _, value := range args {
		total += value
	}

	return total
}

type U struct{ *T }

func main() {
	var u U

	fmt.Println(u.Sum(1, 3, 5))
	fmt.Println((&U{}).Sum(2, 4, 6))
}`)
}
