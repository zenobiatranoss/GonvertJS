package integration_test

import "testing"

func TestReflectDirectionAndTagParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
)

func main() {
	fmt.Println(reflect.RecvDir, reflect.SendDir, reflect.BothDir)
	fmt.Println(reflect.RecvDir.String(), reflect.SendDir.String(), reflect.BothDir.String())
	fmt.Println(reflect.SelectSend, reflect.SelectRecv, reflect.SelectDefault)

	var direction reflect.ChanDir = reflect.RecvDir
	fmt.Println(direction, direction.String(), direction == reflect.RecvDir, direction < reflect.BothDir)
	direction = reflect.ChanDir(3)
	fmt.Println(direction, direction.String(), direction == reflect.BothDir)
	direction = reflect.SendDir
	fmt.Println(direction, direction.String())

	tag := reflect.StructTag("json:\"name\" xml:\"n\"")
	fmt.Println(tag.Get("json"), tag.Get("missing"))
	value, found := tag.Lookup("xml")
	fmt.Println(value, found)

	fmt.Println(reflect.ChanOf(reflect.RecvDir, reflect.TypeOf(0)).String())
	fmt.Println(reflect.ChanOf(reflect.SendDir, reflect.TypeOf(0)).String())
	fmt.Println(reflect.ChanOf(reflect.BothDir, reflect.TypeOf(0)).String())

	ch := make(chan string, 1)
	cases := []reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(ch), Send: reflect.ValueOf("sent")}}
	chosen, _, delivered := reflect.Select(cases)
	fmt.Println(chosen, delivered, <-ch)
}
`

	requireGoNodeParity(t, source)
}

func TestReflectMethodIsExportedParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
)

type sample struct {
	Exported int
	hidden   string
}

func (s sample) Show() {}

func main() {
	t := reflect.TypeFor[sample]()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fmt.Println(field.Name, field.IsExported())
	}
	for i := 0; i < t.NumMethod(); i++ {
		method := t.Method(i)
		fmt.Println(method.Name, method.IsExported())
	}
}
`

	requireGoNodeParity(t, source)
}

func TestReflectMapIteratorParity(t *testing.T) {
	source := `package main

import (
	"fmt"
	"reflect"
	"sort"
)

func entries(value reflect.Value) []string {
	iter := value.MapRange()
	var got []string
	for iter.Next() {
		got = append(got, fmt.Sprintf("%s=%d", iter.Key().String(), iter.Value().Int()))
	}
	sort.Strings(got)
	return got
}

func main() {
	m := map[string]int{"a": 1, "b": 2}
	value := reflect.ValueOf(m)
	fmt.Println(entries(value))

	iter := value.MapRange()
	iter.Reset(value)
	fmt.Println(entries(value))

	key := reflect.New(reflect.TypeOf("")).Elem()
	item := reflect.New(reflect.TypeOf(0)).Elem()
	iter.Reset(reflect.ValueOf(map[string]int{"only": 9}))
	iter.Next()
	key.SetIterKey(iter)
	item.SetIterValue(iter)
	fmt.Println(key.String(), item.Int())
}
`

	requireGoNodeParity(t, source)
}
