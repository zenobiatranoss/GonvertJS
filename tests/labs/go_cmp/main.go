package main

import (
	"fmt"
	"strings"

	"github.com/google/go-cmp/cmp"
)

type T struct {
	A int
	B []string
	M map[string]int
}

func main() {
	x := T{1, []string{"a", "b"}, map[string]int{"k": 1, "z": 9}}
	y := T{1, []string{"a", "c"}, map[string]int{"k": 2, "z": 9}}

	fmt.Println(cmp.Equal(x, x))
	fmt.Println(cmp.Equal(x, y))
	// go-cmp uses non-breaking spaces in diffs; normalize for stable comparison.
	fmt.Print(strings.ReplaceAll(cmp.Diff(x, y), "\u00a0", " "))
}
