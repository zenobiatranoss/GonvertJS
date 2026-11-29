package integration_test

import "testing"

func TestGenericZeroOfCompositeTypes(t *testing.T) {
	runGenericTypeParamProgram(t, `package main

import "fmt"

type Point struct {
	X    int
	Name string
}

func zero[T any]() T {
	var value T
	return value
}

func main() {
	numbers := zero[[2]int]()
	fmt.Println(len(numbers), numbers[0], numbers[1])

	point := zero[Point]()
	fmt.Println(point.X, point.Name)

	inline := zero[struct {
		N int
		S string
	}]()
	fmt.Println(inline.N, inline.S)

	fmt.Println(zero[[]int]() == nil, zero[map[string]int]() == nil)
}
`)
}

func TestGenericConversionOfWideIntegers(t *testing.T) {
	runGenericTypeParamProgram(t, `package main

import "fmt"

type Wide interface {
	~uint64
}

func cast[T Wide](value uint64) T {
	return T(value)
}

func main() {
	const large = uint64(1<<62 + 123)
	converted := cast[uint64](large)
	fmt.Println(converted)
	fmt.Println(uint64(converted) == large)
}
`)
}

func TestClearUsesTypedZeroValues(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Item struct {
	N int
}

func main() {
	words := []string{"a", "b"}
	clear(words)
	fmt.Println(words[0] == "", words[1] == "", len(words))

	flags := []bool{true, false}
	clear(flags)
	fmt.Println(flags[0], flags[1])

	pointers := []*int{new(int)}
	clear(pointers)
	fmt.Println(pointers[0] == nil)

	items := []Item{{N: 1}, {N: 2}}
	clear(items)
	fmt.Println(items[0].N, items[1].N)
}
`)
}

func TestMinMaxKeepSignedZeroOrder(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math"
)

func main() {
	positive := 0.0
	negative := math.Copysign(0, -1)

	fmt.Println(math.Signbit(min(positive, negative)), math.Signbit(max(positive, negative)))
	fmt.Println(math.Signbit(min(negative, positive)), math.Signbit(max(negative, positive)))
	fmt.Println(math.Signbit(min(negative, 1.0)), math.Signbit(max(negative, -1.0)))
}
`)
}

func TestDeepEqualHandlesCyclesAndFunctions(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"reflect"
)

func main() {
	f := func() {}
	g := func() {}
	var nilFunc func()

	fmt.Println(reflect.DeepEqual(f, f), reflect.DeepEqual(f, g))
	fmt.Println(reflect.DeepEqual(nilFunc, nilFunc), reflect.DeepEqual(nilFunc, f))

	left := make([]any, 1)
	left[0] = left
	right := make([]any, 1)
	right[0] = right
	other := make([]any, 1)
	other[0] = 1
	fmt.Println(reflect.DeepEqual(left, right), reflect.DeepEqual(left, other))

	first := map[string]any{}
	first["self"] = first
	second := map[string]any{}
	second["self"] = second
	fmt.Println(reflect.DeepEqual(first, second))
}
`)
}

func TestInterfaceVariadicCallForwardsSlice(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Joiner interface {
	Join(separator string, parts ...string) string
}

type joiner struct{}

func (joiner) Join(separator string, parts ...string) string {
	out := ""
	for index, part := range parts {
		if index > 0 {
			out += separator
		}
		out += part
	}
	return out
}

func through(join Joiner, parts []string) string {
	return join.Join("-", parts...)
}

func main() {
	parts := []string{"a", "b", "c"}
	fmt.Println(through(joiner{}, parts))
	fmt.Println(through(joiner{}, nil))
}
`)
}
