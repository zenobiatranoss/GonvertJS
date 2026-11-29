package integration_test

import "testing"

func TestBinaryPackageParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

func main() {
	fmt.Println(binary.MaxVarintLen16, binary.MaxVarintLen32, binary.MaxVarintLen64)
	fmt.Println(binary.Size(uint32(0)), binary.Size([]uint16{1, 2, 3}))

	buf := make([]byte, 8)
	n, err := binary.Encode(buf, binary.BigEndian, uint32(0x01020304))
	fmt.Println(n, err == nil, buf[:n])

	var decoded uint32
	_, err = binary.Decode(buf[:n], binary.BigEndian, &decoded)
	fmt.Println(decoded, err == nil)

	values := []uint16{1, 2, 3}
	encoded := make([]byte, binary.Size(values))
	n, err = binary.Encode(encoded, binary.LittleEndian, values)
	back := make([]uint16, 3)
	_, err = binary.Decode(encoded[:n], binary.LittleEndian, &back)
	fmt.Println(n, err == nil, back)

	appended, err := binary.Append(nil, binary.BigEndian, uint16(7))
	fmt.Println(appended, err == nil)

	var reader bytes.Buffer
	reader.Write([]byte{1, 2, 3, 4})
	var fromReader int32
	err = binary.Read(&reader, binary.BigEndian, &fromReader)
	fmt.Println(fromReader, err == nil)

	temp := make([]byte, 10)
	n = binary.PutUvarint(temp, 300)
	uvalue, used := binary.Uvarint(temp[:n])
	fmt.Println(temp[:n], uvalue, used, n)

	n = binary.PutVarint(temp, -17)
	svalue, used := binary.Varint(temp[:n])
	fmt.Println(temp[:n], svalue, used, n)

	fmt.Println(binary.AppendUvarint([]byte{9}, 300), binary.AppendVarint([]byte{9}, -17))

	reader2 := bytes.NewReader([]byte{0x0a})
	var fromVarint int64
	fromVarint, err = binary.ReadVarint(reader2)
	fmt.Println(fromVarint, err == nil)

	reader3 := bytes.NewReader([]byte{0xac, 0x02})
	var fromUvarint uint64
	fromUvarint, err = binary.ReadUvarint(reader3)
	fmt.Println(fromUvarint, err == nil)
}
`)
}
