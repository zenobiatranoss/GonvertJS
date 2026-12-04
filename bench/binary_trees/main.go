package main

import "fmt"

type tree struct {
	left, right *tree
}

func bottomUp(depth int) *tree {
	if depth <= 0 {
		return &tree{}
	}
	return &tree{left: bottomUp(depth - 1), right: bottomUp(depth - 1)}
}

func check(t *tree) int {
	if t.left == nil {
		return 1
	}
	return 1 + check(t.left) + check(t.right)
}

func main() {
	depth := 14
	root := bottomUp(depth)
	fmt.Println(check(root))
}
