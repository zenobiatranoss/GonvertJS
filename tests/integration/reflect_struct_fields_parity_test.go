package integration_test

import "testing"

func TestReflectStructOfParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
)

func main() {
	fields := []reflect.StructField{
		{Name: "X", Type: reflect.TypeOf(0)},
		{Name: "Y", Type: reflect.TypeOf("")},
	}
	t := reflect.StructOf(fields)
	fmt.Println(t.Kind(), t.String(), t.NumField())
	fmt.Println(t.Field(0).Name, t.Field(0).Type.String(), t.Field(1).Name, t.Field(1).Type.String())

	v := reflect.New(t).Elem()
	v.FieldByName("X").SetInt(7)
	v.FieldByName("Y").SetString("ok")
	fmt.Println(v.Field(0).Int(), v.FieldByName("Y").String())
	fmt.Println(v.Interface())
	fmt.Println(reflect.VisibleFields(t)[1].Index)

	named := []reflect.StructField{
		{Name: "Name", Type: reflect.TypeOf(""), Tag: ` + "`json:\"name\"`" + `},
		{Name: "Scores", Type: reflect.TypeOf([]int{})},
		{Name: "Lookup", Type: reflect.TypeOf(map[string]int{})},
		{Name: "Active", Type: reflect.TypeOf(true)},
	}
	nt := reflect.StructOf(named)
	fmt.Println(nt.String())
	fmt.Println(nt.NumField(), nt.Field(0).Tag, nt.Field(1).Type.String(), nt.Field(2).Type.String())
	fmt.Println(reflect.Zero(nt).Interface())

	nv := reflect.New(nt).Elem()
	nv.Field(0).SetString("n")
	nv.Field(1).Set(reflect.ValueOf([]int{1, 2}))
	nv.Field(2).Set(reflect.MakeMap(nt.Field(2).Type))
	nv.Field(2).SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(3))
	nv.Field(3).SetBool(true)
	fmt.Println(nv.Interface())
	fmt.Println(nv.FieldByName("Scores").Len(), nv.FieldByName("Lookup").MapIndex(reflect.ValueOf("a")).Int())
}
`

	requireGoNodeParity(t, source)
}

func TestReflectVisibleFieldsParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
)

type inner struct {
	A int ` + "`json:\"a\"`" + `
	B string
}

type middle struct {
	inner
	C bool
}

type outer struct {
	middle
	D float64
	E int
}

type base struct {
	Hidden int
	Kept   string
}

type other struct {
	Hidden bool
	Extra  float64
}

type embedded struct {
	base
	other
	*basePtr
}

type basePtr struct {
	Deep int
}

type shadow struct {
	base
	Kept int
}

type conflict struct {
	base
	other
}

func dump(name string, t reflect.Type) {
	fmt.Println(name)
	for _, f := range reflect.VisibleFields(t) {
		fmt.Println(f.Name, f.Index, f.Type.String())
	}
}

func main() {
	t := reflect.TypeFor[outer]()
	for i, f := range reflect.VisibleFields(t) {
		fmt.Println(i, f.Name, f.Index, f.Tag, f.Anonymous, f.Type.String())
	}
	fmt.Println("direct", t.NumField())

	dump("embedded", reflect.TypeFor[embedded]())
	dump("shadow", reflect.TypeFor[shadow]())
	dump("conflict", reflect.TypeFor[conflict]())
}
`

	requireGoNodeParity(t, source)
}
