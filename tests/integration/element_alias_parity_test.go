package integration_test

import "testing"

// b := &s[i] used only for its fields reads the element itself. Everything that
// could change which object a slot holds has to keep the address of the slot.
func TestElementAddressWithoutProxy(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math"
)

type V struct{ X, Y float64 }

type Body struct {
	Pos, Vel V
	Mass     float64
	Tags     [2]int
}

func step(bodies []Body, dt float64) {
	for i := range bodies {
		b := &bodies[i]
		for j := i + 1; j < len(bodies); j++ {
			c := &bodies[j]
			dx := b.Pos.X - c.Pos.X
			d := math.Sqrt(dx*dx + 1)
			b.Vel.X -= dx * c.Mass / d
			c.Vel.X += dx * b.Mass / d
			b.Tags[0]++
		}
	}
	for i := range bodies {
		b := &bodies[i]
		b.Pos.X += dt * b.Vel.X
	}
}

type Counter struct{ N int }

func (c *Counter) Inc() { c.N++ }

func main() {
	bodies := []Body{{Pos: V{0, 0}, Mass: 3}, {Pos: V{1, 0}, Mass: 2}, {Pos: V{5, 1}, Mass: 1}}
	for i := 0; i < 10; i++ {
		step(bodies, 0.1)
	}
	fmt.Printf("%.6f %.6f %.6f\n", bodies[0].Pos.X, bodies[1].Pos.X, bodies[2].Pos.X)
	fmt.Println(bodies[0].Tags, bodies[2].Tags)

	// the slot is replaced while the address is held
	s := make([]Counter, 2)
	p := &s[0]
	s[0] = Counter{7}
	p.N += 1
	fmt.Println(s[0].N, p.N)

	// the slice grows while the address is held
	q := &s[1]
	s = append(s, Counter{9})
	q.N = 42
	fmt.Println(s[1].N, q.N)

	// a method call may do anything
	r := &s[2]
	r.Inc()
	r.N += 10
	fmt.Println(s[2].N)

	// the slot is replaced through another index
	k := 0
	u := &s[k]
	s[k] = Counter{100}
	fmt.Println(u.N, s[0].N)

	// a swap through the address of a slot
	a, b := &s[0], &s[1]
	*a, *b = *b, *a
	fmt.Println(s[0].N, s[1].N)

	// the element is read through a closure later
	var f func() int
	{
		v := &s[1]
		f = func() int { return v.N }
	}
	s[1] = Counter{5}
	fmt.Println(f())

	// an array, a nested field and a compound operator
	var arr [3]Body
	for i := range arr {
		e := &arr[i]
		e.Mass = float64(i + 1)
		e.Pos.Y += e.Mass * 2
		e.Tags[1] -= i
	}
	fmt.Println(arr[0].Mass, arr[2].Pos.Y, arr[2].Tags)

	// out of range still panics where Go does
	defer func() { fmt.Println("recovered:", recover()) }()
	idx := 5
	z := &s[idx]
	z.N = 1
}
`)
}
