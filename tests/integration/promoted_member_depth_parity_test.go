package integration_test

import "testing"

func TestPromotedMemberDepthParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type embedded string

func (e embedded) val() string { return string(e) }

type A struct{ embedded }

type B struct {
	A
	embedded
}

func main() {
	fmt.Println((&B{A: A{"a"}, embedded: "b"}).val())
	fmt.Println(B{A: A{"a"}, embedded: "b"}.val())
}`)
}
