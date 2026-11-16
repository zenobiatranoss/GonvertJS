package integration_test

import "testing"

func TestReflectNewAtAndUnsafePointerRoundTripParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	x := 7
	address := unsafe.Pointer(&x)
	value := reflect.NewAt(reflect.TypeOf(x), address)

	fmt.Println(value.Kind(), value.Elem().Int())
	value.Elem().SetInt(9)
	fmt.Println(x, value.Elem().Int())

	back := (*int)(address)
	fmt.Println(*back)

	token := uintptr(unsafe.Pointer(&x))
	restored := (*int)(unsafe.Pointer(token))
	fmt.Println(*restored)
}
`

	requireGoNodeParity(t, source)
}

func TestReflectSliceAtParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	items := []int{1, 2, 3, 4}
	view := reflect.SliceAt(reflect.TypeOf(items[0]), unsafe.Pointer(&items[1]), 2)

	fmt.Println(view.Kind(), view.Len(), view.Cap())
	fmt.Println(view.Index(0).Int(), view.Index(1).Int())

	view.Index(0).SetInt(20)
	fmt.Println(items)
}
`

	requireGoNodeParity(t, source)
}

func TestReflectHeaderParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	items := []int{1, 2, 3}
	header := (*reflect.SliceHeader)(unsafe.Pointer(&items))
	fmt.Println(header.Len, header.Cap)

	text := "hello"
	stringHeader := (*reflect.StringHeader)(unsafe.Pointer(&text))
	fmt.Println(stringHeader.Len)

	explicit := reflect.SliceHeader{Data: 7, Len: 2, Cap: 4}
	fmt.Println(explicit.Data, explicit.Len, explicit.Cap)
}
`

	requireGoNodeParity(t, source)
}

func TestReflectValueErrorParity(t *testing.T) {
	source := `package main

import (
	"errors"
	"fmt"
	"reflect"
)

func main() {
	first := reflect.ValueError{Method: "Int", Kind: reflect.String}
	var err error = &first

	var target *reflect.ValueError
	fmt.Println(first.Error(), err, errors.As(err, &target), target.Method, target.Kind)

	var zero reflect.ValueError
	fmt.Println(zero.Error(), zero.Method == "", zero.Kind == reflect.Invalid)
}
`

	requireGoNodeParity(t, source)
}
