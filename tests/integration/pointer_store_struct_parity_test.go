package integration_test

import "testing"

// A struct pointer receiver is represented by the struct itself, so storing
// through the receiver has to change that value in place. The same write must
// also work for named arrays, scalars, maps and slices, and must copy nested
// structs and arrays like Go does.
func TestStoreThroughPointerReceiverParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Inner struct{ V int }

type Event struct {
	Type int
	Name string
	At   [2]int
	In   Inner
	P    *int
	M    map[string]int
	Sl   []int
}

func (e *Event) Clear()         { *e = Event{} }
func (e *Event) Copy(o *Event)  { *e = *o }
func (e *Event) FromCall()      { *e = makeEvent() }
func makeEvent() Event          { return Event{Type: 5, At: [2]int{5, 6}, In: Inner{5}} }
func assignStruct(p, q *Event)  { *p = *q }

type Count int

func (c *Count) Clear()      { *c = 0 }
func (c *Count) Set(v int)   { *c = Count(v) }

type Name string

func (n *Name) Clear() { *n = "" }

type Numbers [3]int

func (n *Numbers) Clear()      { *n = Numbers{} }
func (n *Numbers) Copy(o *Numbers) { *n = *o }

type Dict map[string]int

func (d *Dict) Clear() { *d = nil }

type List []int

func (l *List) Clear() { *l = nil }

func main() {
	e := Event{Type: 1, Name: "one", At: [2]int{1, 2}, In: Inner{1}, M: map[string]int{"a": 1}, Sl: []int{1, 2}}
	e.Clear()
	fmt.Println(e.Type, e.Name, e.At, e.In, e.P == nil, e.M == nil, e.Sl == nil)

	source := Event{Type: 2, Name: "two", At: [2]int{3, 4}, In: Inner{2}}
	target := Event{}
	target.Copy(&source)
	source.At[0] = 99
	source.In.V = 99
	fmt.Println(target.Type, target.At, target.In)
	target.FromCall()
	fmt.Println(target.Type, target.At, target.In)

	left := Event{Type: 3}
	right := Event{Type: 4, At: [2]int{8, 9}, In: Inner{4}}
	assignStruct(&left, &right)
	right.At[1] = 77
	right.In.V = 77
	fmt.Println(left.Type, left.At, left.In)

	pointer := &Event{Type: 6}
	pointer.Copy(&right)
	fmt.Println(pointer.Type, pointer.At, pointer.In)

	var count Count = 4
	count.Clear()
	fmt.Println(count)
	count.Set(9)
	fmt.Println(count)

	var name Name = "hello"
	name.Clear()
	fmt.Printf("%q\n", name)

	numbers := Numbers{1, 2, 3}
	numbers.Clear()
	fmt.Println(numbers)
	otherNumbers := Numbers{4, 5, 6}
	numbers.Copy(&otherNumbers)
	otherNumbers[0] = 44
	fmt.Println(numbers, otherNumbers)

	pointerNumbers := &Numbers{7, 8, 9}
	pointerNumbers.Clear()
	fmt.Println(*pointerNumbers)

	var dict Dict = Dict{"a": 1}
	dict.Clear()
	fmt.Println(dict == nil)

	var list List = List{1, 2}
	list.Clear()
	fmt.Println(list == nil)

	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		var nilEvent *Event
		nilEvent.Clear()
	}()
}
`)
}
