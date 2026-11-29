package integration_test

import "testing"

func TestStrconvNumErrorParity(t *testing.T) {
	source := `package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	_, err := strconv.Atoi("abc")
	fmt.Println(err, fmt.Sprintf("%T", err))

	var target *strconv.NumError
	fmt.Println(errors.As(err, &target))
	fmt.Println(target.Func, target.Num, target.Err, errors.Is(err, strconv.ErrSyntax))
	fmt.Println(target.Error(), target.Unwrap())

	var zero strconv.NumError
	fmt.Println(zero.Func == "", zero.Num == "", zero.Err == nil)
}
`

	requireGoNodeParity(t, source)
}

func TestStrconvNumErrorFromAllParsersParity(t *testing.T) {
	source := `package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	for _, fn := range []func() error{
		func() error { _, err := strconv.ParseInt("999999999999999999999", 10, 8); return err },
		func() error { _, err := strconv.ParseUint("-1", 10, 8); return err },
		func() error { _, err := strconv.ParseFloat("abc", 64); return err },
		func() error { _, err := strconv.ParseBool("maybe"); return err },
		func() error { _, err := strconv.ParseComplex("abc", 128); return err },
	} {
		err := fn()
		fmt.Printf("%v | %T | %v\n", err, err, errors.Unwrap(err))
	}

	_, err := strconv.Atoi("123x")
	var target *strconv.NumError
	fmt.Println(errors.As(err, &target), target.Func, target.Num, target.Err)
	fmt.Println(target.Error(), target.Unwrap(), errors.Is(err, strconv.ErrSyntax))

	var zero strconv.NumError
	zero.Func = "ParseInt"
	zero.Num = "z"
	zero.Err = strconv.ErrSyntax
	fmt.Println(zero.Error(), zero.Unwrap(), zero.Func, zero.Num, zero.Err)

	_, err = strconv.ParseInt("999999999999999999999", 10, 8)
	fmt.Println(errors.Is(err, strconv.ErrRange))
}
`

	requireGoNodeParity(t, source)
}
