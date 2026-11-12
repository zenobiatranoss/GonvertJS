package integration_test

import (
	"strings"
	"testing"
)

func TestGenericStructReceiverTypeParams(t *testing.T) {
	source := `package main

import "fmt"

type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func (p Pair[K, V]) ZeroKey() K {
	var z K
	return z
}

func (p Pair[K, V]) ZeroValue() V {
	var z V
	return z
}

func (p *Pair[K, V]) SetValue(v V) {
	p.Value = v
}

func (p Pair[K, V]) Both(a K, b V) (K, V) {
	return a, b
}

func (p Pair[K, V]) Deferred(a K) (result K) {
	defer func() { result = a }()
	return p.ZeroKey()
}

func main() {
	var p Pair[string, int]
	fmt.Println("zero", p.Key, p.Value, p.ZeroKey(), p.ZeroValue())

	p.SetValue(42)
	fmt.Println("set", p.Key, p.Value)

	pp := &p
	pp.SetValue(7)
	fmt.Println("pointer", pp.Value, pp.ZeroKey())

	a, b := p.Both("x", 9)
	fmt.Println("both", a, b)
	fmt.Println("defer", p.Deferred("done"))
	fmt.Printf("format %v %#v %T\n", p, p, p)
}
`

	js := requireGoNodeParity(t, source)

	if !strings.Contains(js, "go2jsTypeArg(") {
		t.Fatalf("generic struct methods must read their type arguments from the instance:\n%s", js)
	}
}

func TestGenericMethodValuesAndExpressions(t *testing.T) {
	source := `package main

import "fmt"

type Box[T any] struct {
	Value T
}

func (b Box[T]) Zero() T {
	var z T
	return z
}

func (b Box[T]) Echo(v T) T {
	return v
}

func (b Box[T]) DeferZero() T {
	var z T
	defer func() { _ = z }()
	return z
}

func main() {
	b := Box[int]{Value: 1}
	fmt.Println("direct", b.Zero(), b.Echo(2), b.DeferZero())

	f := b.Echo
	z := b.Zero
	e := Box[int].Echo
	fmt.Println("value", f(3), z(), e(b, 4))
}
`

	requireGoNodeParity(t, source)
}

func TestGenericNamedScalarReceiver(t *testing.T) {
	source := `package main

import "fmt"

type Celsius[T any] float64

func (c Celsius[T]) Zero() T {
	var z T
	return z
}

func (c Celsius[T]) Value() float64 {
	return float64(c)
}

func main() {
	var c Celsius[int]
	fmt.Println("zero", c.Zero(), c.Value())

	converted := Celsius[int](7)
	z := Celsius[int].Zero
	fmt.Println("converted", converted.Value(), z(converted))
	fmt.Printf("type %T %#v\n", c, converted)
}
`

	requireGoNodeParity(t, source)
}

func TestGenericNamedAggregateReceivers(t *testing.T) {
	source := `package main

import "fmt"

type Set[T comparable] map[T]struct{}

func (s Set[T]) Zero() T {
	var z T
	return z
}

func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s Set[T]) Has(v T) bool {
	_, ok := s[v]
	return ok
}

type List[T any] []T

func (l List[T]) Zero() T {
	var z T
	return z
}

func (l *List[T]) AddZero() {
	var z T
	*l = append(*l, z)
}

func main() {
	s := Set[int]{}
	s.Add(3)
	fmt.Println("set", s.Has(3), s.Has(4), s.Zero())

	ns := Set[string]{}
	ns["x"] = struct{}{}
	fmt.Println("named", ns.Has("x"), ns.Zero())

	l := List[int]{1}
	fmt.Println("list", l, l.Zero())
	l.AddZero()
	fmt.Println("list-add", l)

	nl := make(List[string], 0, 1)
	nl = append(nl, "a")
	fmt.Println("named-list", nl, nl.Zero())
}
`

	requireGoNodeParity(t, source)
}
