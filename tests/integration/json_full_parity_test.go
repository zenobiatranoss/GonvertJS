package integration_test

import "testing"

func TestJSONPackageParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type custom struct {
	Value string
}

type invalidJSON struct{}

func (invalidJSON) MarshalJSON() ([]byte, error) {
	return []byte("\"oops\"+"), nil
}

func (c custom) MarshalJSON() ([]byte, error) {
	return []byte("\"custom:" + c.Value + "\""), nil
}

func (c *custom) UnmarshalJSON(data []byte) error {
	c.Value = string(data)

	return nil
}

func main() {
	var number json.Number = "42"

	fmt.Println(number.String())

	integer, err := number.Int64()
	fmt.Println(integer, err)

	decimal, err := json.Number("-1.5e2").Float64()
	fmt.Println(decimal, err)

	raw := json.RawMessage("{\"a\":1}")
	encoded, err := json.Marshal(raw)
	fmt.Println(string(encoded), err)

	var target struct {
		A int "json:\"a\""
	}
	err = json.Unmarshal(raw, &target)
	fmt.Println(target.A, err)

	var copied json.RawMessage
	err = json.Unmarshal([]byte("{\"a\":2}"), &copied)
	fmt.Println(string(copied), err)

	written, err := raw.MarshalJSON()
	fmt.Println(string(written), err)
	err = copied.UnmarshalJSON([]byte("[3]"))
	fmt.Println(string(copied), err)

	var buffer bytes.Buffer
	var encoder *json.Encoder = json.NewEncoder(&buffer)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	err = encoder.Encode(map[string]int{"a": 1})
	fmt.Println(buffer.String(), err)

	decoder := json.NewDecoder(strings.NewReader("{\"x\":1} {\"x\":2}"))
	var value struct {
		X int "json:\"x\""
	}
	err = decoder.Decode(&value)
	buffered, bufferedErr := io.ReadAll(decoder.Buffered())
	fmt.Println(value.X, err, string(buffered), bufferedErr)
	err = decoder.Decode(&value)
	fmt.Println(value.X, err)

	tokens := json.NewDecoder(strings.NewReader("[1,{\"a\":true}]"))

	for {
		token, tokenErr := tokens.Token()

		if errors.Is(tokenErr, io.EOF) {
			break
		}

		if delim, isDelim := token.(json.Delim); isDelim {
			fmt.Printf("%s ", delim.String())
		} else {
			fmt.Printf("%v ", token)
		}
	}
	fmt.Println()

	var marshaler json.Marshaler = custom{Value: "m"}
	encoded, err = json.Marshal(marshaler)
	fmt.Println(string(encoded), err)

	encoded, err = json.Marshal(invalidJSON{})
	fmt.Println(string(encoded), err)

	var unmarshaler json.Unmarshaler = &custom{}
	err = json.Unmarshal([]byte("\"u\""), unmarshaler)
	fmt.Println(err, unmarshaler.(*custom).Value)

	var syntax *json.SyntaxError
	var invalidUTF8 *json.InvalidUTF8Error
	var invalidUnmarshal *json.InvalidUnmarshalError
	var marshalerError *json.MarshalerError
	var fieldError *json.UnmarshalFieldError
	var typeError *json.UnmarshalTypeError
	var unsupportedType *json.UnsupportedTypeError
	var unsupportedValue *json.UnsupportedValueError
	var tokenType json.Token

	fmt.Println(
		syntax == nil,
		invalidUTF8 == nil,
		invalidUnmarshal == nil,
		marshalerError == nil,
		fieldError == nil,
		typeError == nil,
		unsupportedType == nil,
		unsupportedValue == nil,
		tokenType == nil,
	)
}
`)
}
