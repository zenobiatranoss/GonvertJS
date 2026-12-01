package integration_test

import "testing"

func TestInvalidUTF8ConstantParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

const bad = "a\xff\xffb"

func main() {
	runes := []rune(bad)
	fmt.Println(len(runes), runes[1] == 0xfffd, runes[2] == 0xfffd)

	bytes := []byte(bad)
	fmt.Println(len(bytes), bytes[1], bytes[2])
}`)
}
