package integration_test

import "testing"

func TestNilPointerReceiverMethodParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type T struct{}

func (*T) name() string { return "pointer" }

type P = *T

func main() {
	var p P
	fmt.Println(p.name())
}`)
}

func TestNilValueMethodThroughPointerParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type T int

type I interface {
	F()
}

func (T) F() {}

type S struct{}

func (S) G() {}

type J interface {
	G()
}

var scalar *T
var scalarValue I = scalar

var object *S
var objectValue J = object

func callScalar() {
	defer func() {
		fmt.Println("scalar", recover().(error).Error())
	}()
	scalarValue.F()
}

func callObject() {
	defer func() {
		fmt.Println("object", recover().(error).Error())
	}()
	objectValue.G()
}

func main() {
	callScalar()
	callObject()
}`)
}
