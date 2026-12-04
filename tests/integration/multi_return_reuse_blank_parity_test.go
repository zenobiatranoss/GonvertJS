package integration_test

import "testing"

func TestMultiReturnDefineReusesParamWithBlank(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func f(b []byte) ([]byte, int, error) {
	return append([]byte{}, b...), len(b), nil
}

func g(b []byte) []byte {
	b, _, err := f(b)
	if err != nil {
		return nil
	}
	return b
}

func main() {
	fmt.Println(string(g([]byte("ok"))))
}
`)
}
