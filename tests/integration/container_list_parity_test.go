package integration_test

import "testing"

// Insert and move methods take their value before the element they are
// measured against. Removing an element hands back the value it held, not the
// element itself, and a removed element no longer takes part in a move.
func TestContainerListInsertMoveAndRemove(t *testing.T) {
	runParityTest(t, `package main

import (
	"container/list"
	"fmt"
)

func main() {
	l := list.New()
	fmt.Println("empty", l.Len(), l.Front(), l.Back())

	a := l.PushBack("a")
	b := l.PushFront("b")
	c := l.InsertAfter("c", a)
	d := l.InsertBefore("d", a)
	fmt.Println("order", l.Len(), l.Front().Value, l.Back().Value)
	fmt.Println("values", a.Value, b.Value, c.Value, d.Value)
	fmt.Println("links", a.Next().Value, d.Prev().Value)

	fmt.Println("removed", l.Remove(a), a.Value, l.Len())
	l.MoveToFront(c)
	fmt.Println("front", l.Front().Value)
	l.MoveToBack(b)
	fmt.Println("back", l.Back().Value)
	l.MoveBefore(d, c)
	fmt.Println("before", l.Front().Value)
	l.MoveAfter(b, c)
	fmt.Println("after", l.Back().Value)

	fmt.Println("init", l.Init().Len(), l.Len(), l.Front(), l.Back())
}
`)
}

// Copying one list into another copies the values rather than the elements, so
// the source keeps its own elements and copying a list into itself stops with
// the values that were there when the copy began.
func TestContainerListCopyBetweenLists(t *testing.T) {
	runParityTest(t, `package main

import (
	"container/list"
	"fmt"
)

func values(l *list.List) []interface{} {
	var out []interface{}
	for e := l.Front(); e != nil; e = e.Next() {
		out = append(out, e.Value)
	}
	return out
}

func main() {
	a := list.New()
	a.PushBack(1)
	a.PushBack(2)

	b := list.New()
	b.PushBack(3)
	b.PushBack(4)

	a.PushBackList(b)
	fmt.Println("back", values(a), values(b))
	a.PushFrontList(b)
	fmt.Println("front", values(a), values(b))
	a.PushBackList(a)
	fmt.Println("self-back", values(a))
	a.PushFrontList(a)
	fmt.Println("self-front", values(a))
	fmt.Println("init", a.Init().Len(), values(a))
}
`)
}
