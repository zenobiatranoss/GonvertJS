package integration_test

import "testing"

func TestArrayPointerThroughSliceWriteParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	var x [64]byte
	for i := range x {
		x[i] = byte(i)
	}

	y := x

	copy(x[4:36], x[2:34])
	*(*[32]byte)(y[4:36]) = *(*[32]byte)(y[2:34])

	for i := range x {
		if x[i] != y[i] {
			fmt.Printf("x[%v] = %v; y[%v] = %v\n", i, x[i], i, y[i])
		}
	}

	fmt.Println("done")
}
`)
}

func TestFuncForPCNamesFunctionValuesParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"reflect"
	"runtime"
)

func f(n int) int { return n % 2 }

func g(n int) int { return f(n) }

func name(fn interface{}) string {
	return runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
}

func main() {
	fmt.Println(name(f))
	fmt.Println(name(g))
}
`)
}

func TestFuncForPCBetweenFunctionsParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"runtime"
)

func main() {
	var stack [1]uintptr
	runtime.Callers(1, stack[:])
	f()
	for i := uintptr(0); true; i++ {
		fn := runtime.FuncForPC(stack[0] + i)
		if fn.Name() != "main.main" && fn.Name() != "main.f" {
			fmt.Println("stopped")
			break
		}
	}
}

func f() {
	sink = 0
}

var sink int
`)
}

func TestErrorMethodExpressionCallParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"errors"
	"fmt"
)

func main() {
	err := errors.New("foo")
	fmt.Println(error.Error(err))
	fmt.Println(error.Error(err) == "foo")
}
`)
}

func TestNilSliceAndMapSwitchParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type T struct{}

func show(x []T, y map[int]T) {
	switch x {
	case nil:
		fmt.Println("nil slice")
	default:
		fmt.Println("slice", len(x))
	}

	switch y {
	case nil:
		fmt.Println("nil map")
	default:
		fmt.Println("map", len(y))
	}
}

func main() {
	show(nil, nil)
	show([]T{}, map[int]T{})
}
`)
}

func TestTypedNilPointerEqualsNilInterfaceParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type ET struct{}

func (*ET) Error() string { return "err" }

func main() {
	var p *ET
	var e error

	fmt.Println(p == e)
	fmt.Println(p != e)
	fmt.Println(p == nil)
	fmt.Println(e == nil)

	var q *ET
	fmt.Println(p == q)

	var anyValue any
	fmt.Println(p == anyValue)
}
`)
}

func TestNilInterfaceDeferMethodPanicsAtDeferParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Closer interface {
	Close()
}

func call() {
	var x Closer
	defer x.Close()
	fmt.Println("after defer")
}

func main() {
	func() {
		defer func() {
			fmt.Println("recovered", recover() != nil)
		}()
		call()
	}()

	fmt.Println("done")
}
`)
}
