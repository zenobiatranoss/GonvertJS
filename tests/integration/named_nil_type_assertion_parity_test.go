package integration_test

import "testing"

func TestNamedNilTypeAssertionParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Map map[int]byte
type Slice []byte

func main() {
	var m Map
	var s Slice

	_, mapOK := interface{}(m).(Map)
	_, madeMapOK := interface{}(make(Map)).(Map)
	_, sliceOK := interface{}(s).(Slice)
	_, madeSliceOK := interface{}(make(Slice, 2)).(Slice)

	fmt.Println(mapOK, madeMapOK, sliceOK, madeSliceOK)
}`)
}
