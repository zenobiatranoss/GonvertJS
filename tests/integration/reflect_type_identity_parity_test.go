package integration_test

import "testing"

func TestReflectTypeOfDeclaredCompositeTypes(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"reflect"
)

func main() {
	var p *int
	var s []string
	var m map[string]int
	var a [3]bool

	fmt.Println(reflect.TypeOf(p).Kind(), reflect.TypeOf(p).Elem().Kind())
	fmt.Println(reflect.TypeOf(s).Kind(), reflect.TypeOf(s).Elem().Kind())
	fmt.Println(reflect.TypeOf(m).Kind(), reflect.TypeOf(m).Key().Kind(), reflect.TypeOf(m).Elem().Kind())
	fmt.Println(reflect.TypeOf(a).Kind(), reflect.TypeOf(a).Len(), reflect.TypeOf(a).Elem().Kind())

	ps := []*int{}
	fmt.Println(reflect.TypeOf(ps).Elem().Kind(), reflect.TypeOf(ps).Elem().Elem().Kind())
	ms := map[string][]int{}
	fmt.Println(reflect.TypeOf(ms).Elem().Kind(), reflect.TypeOf(ms).Elem().Elem().Kind())
}
`)
}

func TestReflectNewElemSettable(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"reflect"
)

type Point struct {
	X int
	Y string
}

func main() {
	v := reflect.New(reflect.TypeOf(Point{}))
	fmt.Println(v.Kind(), v.Type().String())
	e := v.Elem()
	fmt.Println(e.Kind(), e.CanSet(), e.Type().String())
	e.Field(0).SetInt(7)
	e.Field(1).SetString("ok")
	p := v.Interface().(*Point)
	fmt.Println(p.X, p.Y)

	sv := reflect.New(reflect.TypeOf([]int{})).Elem()
	sv.Set(reflect.MakeSlice(reflect.TypeOf([]int{}), 0, 0))
	sv.Set(reflect.Append(sv, reflect.ValueOf(1), reflect.ValueOf(2)))
	fmt.Println(sv.Interface().([]int))

	mv := reflect.New(reflect.TypeOf(map[string]int{})).Elem()
	mv.Set(reflect.MakeMap(reflect.TypeOf(map[string]int{})))
	mv.SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(3))
	fmt.Println(mv.Interface().(map[string]int)["a"])
}
`)
}

func TestReflectNamedTypeIdentity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"reflect"
)

type Node struct {
	Kind int
	Name string
}

func main() {
	var n Node
	t1 := reflect.TypeOf(n)
	t2 := reflect.TypeOf(Node{})
	t3 := reflect.ValueOf(&n).Elem().Type()
	fmt.Println(t1 == t2, t2 == t3)
	fmt.Println(t1.Name(), t1.String(), t1.PkgPath() != "")

	p := reflect.New(t1)
	fmt.Println(p.Type().String(), p.Elem().Type() == t1)
	p.Elem().Field(0).SetInt(4)
	p.Elem().Field(1).SetString("x")
	got := p.Interface().(*Node)
	fmt.Println(got.Kind, got.Name)
}
`)
}
