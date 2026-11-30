package integration_test

import "testing"

func TestEncodingHexAppendAndDecodeParity(t *testing.T) {
	source := `package main

import (
	"encoding/hex"
	"errors"
	"fmt"
)

func main() {
	source := []byte{0xab, 0xcd}
	encoded := hex.AppendEncode([]byte("prefix:"), source)
	fmt.Printf("%s % x\n", encoded, encoded)

	decoded, err := hex.AppendDecode([]byte{1, 2}, []byte("abcd"))
	fmt.Println(decoded, err)

	buf := make([]byte, 6)
	n, err := hex.Decode(buf, []byte("414243"))
	fmt.Println(n, err, buf)

	_, err = hex.DecodeString("abc")
	fmt.Println(errors.Is(err, hex.ErrLength), err)

	_, err = hex.DecodeString("zz")
	fmt.Println(err)

	var bad hex.InvalidByteError = 'z'
	fmt.Println(bad, bad.Error())
}
`

	requireGoNodeParity(t, source)
}

func TestEncodingHexAppendDecodeEdgeCasesParity(t *testing.T) {
	source := `package main

import (
	"encoding/hex"
	h "encoding/hex"
	"errors"
	"fmt"
)

func main() {
	fmt.Printf("%q % x %T\n", hex.AppendEncode(nil, nil), hex.AppendEncode(nil, nil), hex.AppendEncode(nil, nil))

	encoded := hex.AppendEncode([]byte("prefix:"), []byte{0x00, 0xff})
	fmt.Printf("%q % x\n", encoded, encoded)

	decoded, err := hex.AppendDecode([]byte{9}, []byte("0a0b"))
	fmt.Printf("% x %v\n", decoded, err)

	decoded, err = hex.AppendDecode([]byte{9}, []byte("0a0z"))
	fmt.Printf("% x %v %T\n", decoded, err, err)

	decoded, err = hex.AppendDecode([]byte{9}, []byte("0"))
	fmt.Printf("% x %v %v %T\n", decoded, err, errors.Is(err, hex.ErrLength), err)

	buf := []byte{0, 0, 0}
	n, err := hex.Decode(buf, []byte("41420z"))
	fmt.Println(n, err, buf)

	n, err = hex.Decode(buf, []byte("41420"))
	fmt.Println(n, err, buf)

	var bad hex.InvalidByteError = 'z'
	fmt.Println(bad, bad.Error(), bad == hex.InvalidByteError('z'))
	fmt.Printf("%T %v\n", bad, bad)

	var asErr error = bad
	fmt.Println(asErr)

	_, err = h.DecodeString("abc")
	fmt.Println(errors.Is(err, h.ErrLength), err == h.ErrLength, err)
}
`

	requireGoNodeParity(t, source)
}
