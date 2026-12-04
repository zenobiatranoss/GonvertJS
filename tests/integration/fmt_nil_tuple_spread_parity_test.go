package integration_test

import "testing"

func TestFmtNilTupleSpreadParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"os"
)

type Bytes []byte

func pair() ([]byte, error) { return nil, nil }

func many() (Bytes, map[string]int, *int, error) { return nil, nil, nil, nil }

func main() {
	fmt.Println(os.ReadFile("/definitely/not/here"))
	fmt.Println(pair())
	fmt.Println(many())

	var plain []byte
	fmt.Println(plain)

	var named Bytes
	fmt.Println(named)
}
`)
}
