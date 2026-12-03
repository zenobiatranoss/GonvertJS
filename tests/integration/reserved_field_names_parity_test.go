package integration_test

import "testing"

// A Go struct field may be called constructor, __proto__, toString, valueOf or
// hasOwnProperty, but a JavaScript class cannot declare the first and the rest
// hide methods the runtime calls on any object. The names are changed in the
// output while the Go names stay in reflect descriptors, tags and formatting.
func TestReservedFieldNamesParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type Hidden struct {
	constructor int `+"`json:\"c,omitempty\"`"+`
	__proto__   string
	toString    int
	valueOf     string
	hasOwnProperty bool
	Name        string
}

func (h Hidden) Sum() int { return h.constructor + h.toString }

func (h *Hidden) Set(v int) { h.constructor = v }

type Outer struct {
	Hidden
	Extra int
}

type Number int

func (n Number) String() string { return fmt.Sprintf("N<%d>", int(n)) }

type Labeled struct {
	constructor Number
	toString    Number
	Public      Number
}

func main() {
	h := Hidden{constructor: 7, __proto__: "p", toString: 2, valueOf: "v", hasOwnProperty: true, Name: "n"}
	fmt.Println(h.constructor, h.__proto__, h.toString, h.valueOf, h.hasOwnProperty, h.Name, h.Sum())
	h.Set(8)
	h.toString = 3
	fmt.Println(h.constructor, h.toString, h.Sum())
	fmt.Println(h)
	fmt.Printf("%+v\n", h)
	fmt.Printf("%#v\n", h)

	positional := Hidden{4, "r", 5, "w", false, "m"}
	fmt.Println(positional)
	fmt.Printf("%+v\n", positional)
	fmt.Printf("%#v\n", positional)
	fmt.Println(Hidden{})

	tp := reflect.TypeOf(h)
	for i := 0; i < tp.NumField(); i++ {
		f := tp.Field(i)
		fmt.Printf("%d %q %q %q %v\n", i, f.Name, f.Tag, f.PkgPath, f.Index)
	}
	f, ok := tp.FieldByName("constructor")
	fmt.Println(f.Name, string(f.Tag), f.PkgPath, ok)
	v := reflect.ValueOf(&h).Elem()
	fmt.Println(v.Field(0).Int(), v.Field(1).String(), v.Field(2).Int(), v.Field(4).Bool())
	fmt.Println(v.FieldByName("valueOf").String())

	b, err := json.Marshal(h)
	fmt.Println(string(b), err)
	var back Hidden
	err = json.Unmarshal([]byte("{\"c\":9,\"Name\":\"z\"}"), &back)
	fmt.Println(err, back.constructor, back.Name)

	o := Outer{Hidden: Hidden{constructor: 2, __proto__: "x", Name: "y"}, Extra: 5}
	fmt.Println(o.constructor, o.__proto__, o.Name, o.Extra)
	fmt.Printf("%+v\n", o)
	fmt.Printf("%#v\n", o)
	of, ok := reflect.TypeOf(o).FieldByName("constructor")
	fmt.Println(of.Name, of.PkgPath, of.Index, ok)

	anon := struct {
		constructor int
		secret      int
		Public      string
	}{constructor: 3, secret: 4, Public: "a"}
	fmt.Println(anon)
	fmt.Printf("%+v\n", anon)
	fmt.Printf("%#v\n", anon)
	b, err = json.Marshal(anon)
	fmt.Println(string(b), err)

	// fmt does not ask an unexported field to write itself, so the reserved
	// fields show the number behind the String method while Public uses it.
	labelled := Labeled{constructor: 3, toString: 4, Public: 5}
	fmt.Println(labelled)
	fmt.Printf("%v|%+v|%#v\n", labelled, labelled, labelled)
}
`)
}
