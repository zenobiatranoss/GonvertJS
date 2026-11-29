package integration_test

import "testing"

func TestReflectMakeFuncParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
)

func main() {
	typ := reflect.TypeOf(func(a int, b string) (string, int) { return "", 0 })
	fn := reflect.MakeFunc(typ, func(in []reflect.Value) []reflect.Value {
		a := int(in[0].Int())
		b := in[1].String()
		return []reflect.Value{reflect.ValueOf(fmt.Sprintf("%s%d", b, a)), reflect.ValueOf(a * 2)}
	})
	out := fn.Call([]reflect.Value{reflect.ValueOf(7), reflect.ValueOf("x")})
	fmt.Println(out[0].String(), out[1].Int())
	fmt.Println(fn.Type().String(), fn.Kind())

	add := reflect.TypeOf(func(a int, b int) int { return 0 })
	plus := reflect.MakeFunc(add, func(in []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(int(in[0].Int() + in[1].Int()))}
	})
	direct := plus.Interface().(func(int, int) int)
	fmt.Println(direct(3, 4))

	variadic := reflect.TypeOf(func(prefix string, rest ...int) string { return "" })
	vf := reflect.MakeFunc(variadic, func(in []reflect.Value) []reflect.Value {
		parts := []string{in[0].String()}
		rest := in[1]
		for i := 0; i < rest.Len(); i++ {
			parts = append(parts, fmt.Sprint(rest.Index(i).Int()))
		}
		return []reflect.Value{reflect.ValueOf(fmt.Sprintf("%v", parts))}
	})
	variadicOut := vf.Call([]reflect.Value{reflect.ValueOf("n"), reflect.ValueOf(1), reflect.ValueOf(2)})
	fmt.Println(variadicOut[0].String())
}
`

	requireGoNodeParity(t, source)
}

func TestReflectChanOfParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
)

func main() {
	typ := reflect.ChanOf(reflect.BothDir, reflect.TypeOf(0))
	fmt.Println(typ.Kind(), typ.String(), typ.Elem().String())
	fmt.Println(reflect.ChanOf(reflect.SendDir, reflect.TypeOf("")).String())
	fmt.Println(reflect.ChanOf(reflect.RecvDir, reflect.TypeOf(true)).String())
}
`

	requireGoNodeParity(t, source)
}

func TestReflectSelectParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
)

func main() {
	a := make(chan int, 1)
	b := make(chan string, 1)
	a <- 1
	cases := []reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(a)},
		{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(b)},
	}
	chosen, recv, ok := reflect.Select(cases)
	fmt.Println(chosen, recv.Int(), ok)

	s := make(chan int, 1)
	sendCases := []reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(s), Send: reflect.ValueOf(42)}}
	chosen, _, ok = reflect.Select(sendCases)
	fmt.Println(chosen, ok, <-s)

	idle := make(chan int)
	defaultCases := []reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(idle)},
		{Dir: reflect.SelectDefault},
	}
	chosen, recv, ok = reflect.Select(defaultCases)
	fmt.Println(chosen, recv.IsValid(), ok)

	closed := make(chan int, 1)
	close(closed)
	closedCases := []reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(closed)}}
	chosen, recv, ok = reflect.Select(closedCases)
	fmt.Println(chosen, recv.Int(), ok)
}
`

	requireGoNodeParity(t, source)
}
