package integration_test

import "testing"

func TestMathBigFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math/big"
)

func main() {
	value := big.NewInt(123)
	fmt.Println("value", value.String(), value.IsInt64(), value.Int64())
	fmt.Println("limits", big.MaxBase, big.MaxExp, big.MaxPrec)

	var integer big.Int
	var float big.Float
	var rational big.Rat
	var word big.Word
	var accuracy big.Accuracy
	var rounding big.RoundingMode
	fmt.Printf("types %T %T %T %T %T %T\n", integer, float, rational, word, accuracy, rounding)
	fmt.Println("zero", value.Sign(), integer.Sign())
}`)
}
