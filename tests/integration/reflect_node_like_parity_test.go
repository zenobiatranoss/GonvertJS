package integration_test

import "testing"

func TestReflectNodeLikeStructCopy(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"reflect"
)

type Node struct {
	Kind    int
	Style   int
	Tag     string
	Value   string
	Content []*Node
}

func construct(out reflect.Value) {
	n := &Node{Kind: 1, Style: 0, Tag: "!!map", Content: []*Node{{Kind: 8, Value: "name"}, {Kind: 8, Value: "demo"}}}
	nodeType := reflect.TypeOf(Node{})
	if out.Type() == nodeType {
		out.Set(reflect.ValueOf(n).Elem())
	}
}

func main() {
	var node Node
	construct(reflect.ValueOf(&node).Elem())
	fmt.Println(node.Kind, node.Style, node.Tag, len(node.Content))
	if len(node.Content) >= 2 {
		fmt.Println(node.Content[0].Kind, node.Content[0].Value)
		fmt.Println(node.Content[1].Kind, node.Content[1].Value)
	}
}
`)
}
