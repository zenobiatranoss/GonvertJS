package integration_test

import "testing"

func TestReflectMakeChanParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
)

func main() {
	typ := reflect.ChanOf(reflect.BothDir, reflect.TypeOf(0))
	ch := reflect.MakeChan(typ, 2)
	fmt.Println(ch.Kind(), ch.Len(), ch.Cap())

	cases := []reflect.SelectCase{{Dir: reflect.SelectSend, Chan: ch, Send: reflect.ValueOf(7)}}
	chosen, _, ok := reflect.Select(cases)
	fmt.Println(chosen, ok, ch.Len())

	unbuffered := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, reflect.TypeOf("")), 0)
	fmt.Println(unbuffered.Kind(), unbuffered.Len(), unbuffered.Cap())

	go func() {
		v := reflect.ValueOf("work")
		send := []reflect.SelectCase{{Dir: reflect.SelectSend, Chan: unbuffered, Send: v}}
		reflect.Select(send)
	}()

	recv := []reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: unbuffered}}
	chosen, value, ok := reflect.Select(recv)
	fmt.Println(chosen, value.String(), ok)
}
`

	requireGoNodeParity(t, source)
}

func TestReflectTypeForAndFuncOfParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
)

type point struct {
	X int
	Y string
}

func main() {
	fmt.Println(reflect.TypeFor[int]().String())
	fmt.Println(reflect.TypeFor[[]int]().String(), reflect.TypeFor[map[string]int]().String())
	fmt.Println(reflect.TypeFor[point]().String(), reflect.TypeFor[*point]().String())
	fmt.Println(reflect.TypeFor[chan string]().String(), reflect.TypeFor[func(int) bool]().String())
	fmt.Println(reflect.TypeFor[interface{}]().String(), reflect.TypeFor[[2]byte]().String())

	in := []reflect.Type{reflect.TypeOf(0), reflect.TypeOf("")}
	out := []reflect.Type{reflect.TypeOf(true)}
	ft := reflect.FuncOf(in, out, false)
	fmt.Println(ft.String(), ft.NumIn(), ft.NumOut(), ft.In(1).String(), ft.Out(0).String())

	none := reflect.FuncOf(nil, nil, false)
	fmt.Println(none.String(), none.NumIn(), none.NumOut())

	many := reflect.FuncOf([]reflect.Type{reflect.TypeOf(0), reflect.TypeOf("")}, []reflect.Type{reflect.TypeOf(true), reflect.TypeOf(1.5)}, false)
	fmt.Println(many.String(), many.NumIn(), many.NumOut(), many.In(0).String(), many.Out(1).String())

	variadic := reflect.FuncOf([]reflect.Type{reflect.TypeOf(""), reflect.TypeOf([]int{})}, []reflect.Type{reflect.TypeOf("")}, true)
	fmt.Println(variadic.String(), variadic.IsVariadic(), variadic.In(1).String())

	made := reflect.MakeFunc(variadic, func(values []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(values[0].String())}
	})
	fmt.Println(reflect.TypeOf(made).String())
}
`

	requireGoNodeParity(t, source)
}

func TestRegexpPackageMatchParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"regexp"
)

func main() {
	ok, err := regexp.MatchString("a+", "baa")
	fmt.Println(ok, err)

	ok, err = regexp.Match("a+", []byte("baa"))
	fmt.Println(ok, err)

	for _, pattern := range []string{"[", "(", "*", "\\"} {
		ok, err = regexp.MatchString(pattern, "x")
		fmt.Println(ok, err)
	}

	ok, err = regexp.MatchString("^b.*$", "baa")
	fmt.Println(ok, err)
}
`

	requireGoNodeParity(t, source)
}
