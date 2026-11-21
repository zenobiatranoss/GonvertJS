package integration_test

import "testing"

func TestEncodingCryptoRandTimeParity(t *testing.T) {
	runParityTest(t, `package main

import (
	crand "crypto/rand"
	"encoding"
	"fmt"
	"time"
)

func main() {
	var text encoding.TextMarshaler
	var binary encoding.BinaryUnmarshaler
	fmt.Println("interfaces", text == nil, binary == nil)

	fmt.Println("crypto", crand.Reader != nil, crand.Int != nil, crand.Prime != nil, crand.Text != nil)

	moment := time.Unix(0, 0).UTC()
	fmt.Println("time", moment.Format(time.RFC3339), moment.Year())
	fmt.Println("loader", time.LoadLocationFromTZData != nil)
}`)
}
