package integration_test

import "testing"

func TestBinaryByteOrderParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"encoding/binary"
	"fmt"
)

func read(order binary.ByteOrder, data []byte) uint64 {
	return order.Uint64(data)
}

func main() {
	var little binary.ByteOrder = binary.LittleEndian
	var big binary.ByteOrder = binary.BigEndian
	var native binary.ByteOrder = binary.NativeEndian

	direct := binary.LittleEndian
	var fromVariable binary.ByteOrder = direct

	data := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	fmt.Println(little.Uint16(data), big.Uint16(data), native.Uint32(data), fromVariable.Uint64(data))
	fmt.Println(little.String(), big.String(), native.String(), fromVariable.String())
	fmt.Println(read(big, data), read(little, data))

	out := make([]byte, 8)
	big.PutUint64(out, 0x0102030405)
	fmt.Println(out, little.Uint64(out), binary.BigEndian.Uint64(out))
	fmt.Println(binary.NativeEndian.Uint16(data), binary.NativeEndian.String())
	fmt.Printf("types: %T %T %T\n", binary.LittleEndian, binary.BigEndian, binary.NativeEndian)
}
`)
}
