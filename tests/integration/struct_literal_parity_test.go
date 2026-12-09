package integration_test

import "testing"

// struct literals whose values are call free are built by assigning into the
// new object. mixed with the ones that still need the generic path.
func TestStructLiteralDirectBuild(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type point struct{ x, y int }

type named struct {
	name string
	tags []string
	p    point
	next *point
	any  interface{}
}

type base struct{ id int }
type derived struct {
	base
	label string
}

func two() (int, int) { return 1, 2 }

func main() {
	i := 5
	a := point{x: i, y: i + 1}
	b := point{3, 4}
	c := point{y: 9}
	fmt.Println(a, b, c, point{})

	// struct values are copies, not shared
	p := point{1, 2}
	n := named{name: "n", p: p, any: p}
	p.x = 100
	fmt.Println(n.p, n.any, p)

	// evaluation order with side effects in calls goes the old path
	x, y := two()
	fmt.Println(point{x, y})

	d := derived{base: base{id: 7}, label: "d"}
	fmt.Println(d, d.id)

	s := []point{{1, 2}, {i, i}}
	fmt.Println(s)

	m := map[string]point{"a": {1, 2}}
	fmt.Println(m)

	var arr [2]point
	arr[0] = point{x: i}
	q := arr
	q[0].x = 99
	fmt.Println(arr, q)

	defer func() { fmt.Println("recovered:", recover()) }()
	var idx []int
	_ = point{x: idx[3]}
}
`)
}
