package integration_test

import "testing"

// An alias is the type it names and not a type of its own, so a value built
// through one has the fields, the methods and the type name of the type behind
// it. A pointer to an alias points at that type too, and a switch or an
// assertion written with an alias asks about the type the alias names.
func TestTypeAliasSharesTargetType(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Base struct {
	A int
}

func (b Base) Value() int { return b.A }
func (b *Base) Set(v int) { b.A = v }

type Alias = Base
type Chain = Alias
type Pointer = *Base

func main() {
	a := Alias{A: 3}
	fmt.Println(a.Value(), a.A)

	c := Chain{A: 4}
	fmt.Printf("%T %v %d\n", c, c, c.Value())

	c.Set(9)
	fmt.Println(c.A)

	var zero Alias
	fmt.Printf("%T %v\n", zero, zero)

	p := Pointer(&c)
	fmt.Printf("%T %v\n", p, p.Value())
	p.Set(11)
	fmt.Println(c.A)

	var held any = c
	switch v := held.(type) {
	case Chain:
		fmt.Println("chain", v.A)
	case *Chain:
		fmt.Println("pointer chain", v.A)
	default:
		fmt.Println("other")
	}

	if v, ok := held.(Alias); ok {
		fmt.Println("assert", v.A)
	}

	var pointerHeld any = p
	switch v := pointerHeld.(type) {
	case Pointer:
		fmt.Println("pointer", v.A)
	default:
		fmt.Println("pointer other")
	}

	if v, ok := pointerHeld.(Pointer); ok {
		fmt.Println("pointer assert", v.A)
	}
}
`)
}

// An alias of a type of the standard library reaches that type the same way, so
// a moment written through an alias is a moment, a stringer written through one
// is a stringer, and a slice or a map written through one is read as that slice
// or map.
func TestTypeAliasOfStandardLibraryType(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"time"
)

type Stringer = fmt.Stringer
type Moment = time.Time
type Bytes = []byte
type Lookup = map[string]int

type Value struct {
	A int
}

func (v Value) String() string { return fmt.Sprintf("V%d", v.A) }

func main() {
	var s Stringer = Value{5}
	fmt.Println(s.String())

	var m Moment
	fmt.Printf("%T %v %v\n", m, m, m.IsZero())

	switch any(m).(type) {
	case time.Time:
		fmt.Println("time")
	}

	b := Bytes("hi")
	fmt.Printf("%T %d %s\n", b, len(b), string(b))

	l := Lookup{"a": 1}
	fmt.Printf("%T %d\n", l, l["a"])

	var held any = Value{2}
	if v, ok := held.(Stringer); ok {
		fmt.Println("stringer", v.String())
	}
}
`)
}
