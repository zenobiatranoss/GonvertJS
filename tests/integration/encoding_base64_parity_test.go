package integration_test

import "testing"

func TestEncodingBase64TypesPaddingAndCustomEncodingsParity(t *testing.T) {
	source := `package main

import (
	"encoding/base64"
	b "encoding/base64"
	"fmt"
)

func main() {
	fmt.Println(base64.StdPadding, base64.NoPadding, b.StdPadding, b.NoPadding)
	fmt.Printf("%c %d %c %d\n", base64.StdPadding, base64.NoPadding, b.StdPadding, b.NoPadding)

	custom := base64.NewEncoding("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_")
	fmt.Println(custom.EncodeToString([]byte("hello")))

	dashed := base64.NewEncoding("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/").WithPadding('-')
	fmt.Println(dashed.EncodeToString([]byte("hello")))
	fmt.Println(dashed.DecodeString("aGVsbG8-"))

	raw := base64.StdEncoding.WithPadding(base64.NoPadding)
	fmt.Println(raw.EncodeToString([]byte("hi")), raw.EncodedLen(5), raw.DecodedLen(6))
	fmt.Println(base64.RawURLEncoding.EncodeToString([]byte("hi")))

	var value base64.Encoding = *b.StdEncoding
	fmt.Println(value.EncodeToString([]byte("hi")))

	var zero b.Encoding
	fmt.Printf("%q %d %d\n", zero.EncodeToString([]byte("hi")), zero.EncodedLen(2), zero.DecodedLen(4))
}
`

	requireGoNodeParity(t, source)
}

func TestEncodingBase64DecodeAndErrorParity(t *testing.T) {
	source := `package main

import (
	"encoding/base64"
	"errors"
	"fmt"
)

func main() {
	for _, text := range []string{"YQ==", "YQ", "YQ=", "YWJj!", "YWJj\n!", "", "aGVsbG8"} {
		decoded, err := base64.StdEncoding.DecodeString(text)
		fmt.Printf("%q %v %v %T\n", text, decoded, err, err)
	}

	decoded, err := base64.URLEncoding.DecodeString("aGVsbG8+")
	fmt.Println(decoded, err)

	buf := []byte{0, 0, 0, 0}
	n, err := base64.StdEncoding.Decode(buf, []byte("YWJj!"))
	fmt.Println(n, err, buf)

	fmt.Println(base64.StdEncoding.AppendEncode(nil, []byte("hi")))
	appended, err := base64.StdEncoding.AppendDecode([]byte{7}, []byte("aGk="))
	fmt.Println(appended, err)

	strict := base64.StdEncoding.Strict()
	for _, text := range []string{"aGk=", "aGl=", "YR==", "aGVsbG8="} {
		out, err := strict.DecodeString(text)
		fmt.Printf("%q %v %v\n", text, out, err)
	}

	target := base64.CorruptInputError(7)
	fmt.Println(target, target.Error(), fmt.Sprintf("%T %v", target, target))

	var asErr error = target
	fmt.Println(asErr)

	_, err = base64.StdEncoding.DecodeString("YQ")
	fmt.Println(err, errors.As(err, &target), target)
}
`

	requireGoNodeParity(t, source)
}

func TestEncodingBase64ValidationPanicParity(t *testing.T) {
	source := `package main

import (
	"encoding/base64"
	"fmt"
)

func showPanic(name string, fn func()) {
	defer func() {
		fmt.Println(name, recover())
	}()
	fn()
}

func main() {
	showPanic("short", func() { base64.NewEncoding("abc") })
	showPanic("newline", func() { base64.NewEncoding("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+\n") })
	showPanic("duplicate", func() { base64.NewEncoding("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA") })
	showPanic("alphabet padding", func() { base64.StdEncoding.WithPadding('+') })
	showPanic("bad padding", func() { base64.StdEncoding.WithPadding(10) })
}
`

	requireGoNodeParity(t, source)
}
