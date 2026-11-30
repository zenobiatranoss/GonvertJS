package integration_test

import "testing"

func TestContainerListZeroValuesParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"container/list"
	"fmt"
)

func main() {
	var items list.List
	items.PushBack("a")
	items.PushFront("b")
	fmt.Println(items.Len(), items.Front().Value, items.Back().Value)

	var first *list.Element = items.Front()
	fmt.Println(first.Value, first.Next().Value, first.Prev())

	var alone list.Element
	fmt.Println(alone.Value, alone.Next(), alone.Prev())

	items.Init()
	fmt.Println(items.Len(), items.Front(), items.Back())
}
`)
}
