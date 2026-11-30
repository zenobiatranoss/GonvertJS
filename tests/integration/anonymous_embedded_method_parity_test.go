package integration_test

import "testing"

func TestAnonymousEmbeddedMethodParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type T int

func (*T) val() int { return 8 }

type Val interface {
	val() int
}

func val(v Val) int { return v.val() }

func main() {
	var z struct{ *T }

	fmt.Println(z.val())
	fmt.Println(val(z))
	fmt.Println((&z).val())
	fmt.Println(val(&z))
}`)
}
