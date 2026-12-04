package integration_test

import "testing"

func TestPointerStoreMatrixParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type S struct{ A, B int }
type Arr [2]int
type Scalar int

func (s *S) Set(v int)       { *s = S{v, v} }
func (a *Arr) Set(v int)     { *a = Arr{v, v + 1} }
func (n *Scalar) Set(v int)  { *n = Scalar(v * 2) }

type Holder struct{ P *S }

func main() {
	s := S{1, 2}
	s.Set(7)
	fmt.Println(s)

	arr := Arr{1, 2}
	arr.Set(3)
	fmt.Println(arr)

	var n Scalar = 1
	n.Set(5)
	fmt.Println(n)

	ss := []S{{1, 2}}
	ss[0].Set(9)
	fmt.Println(ss)

	m := map[string]S{"k": {1, 2}}
	v := m["k"]
	v.Set(4)
	m["k"] = v
	fmt.Println(m["k"])

	h := &Holder{P: &S{1, 2}}
	h.P.Set(6)
	fmt.Println(*h.P)

	ps := []*S{{1, 2}}
	ps[0].Set(8)
	fmt.Println(*ps[0])

	f := func() { s.A = 10 }
	f()
	fmt.Println(s.A)

	done := make(chan S, 1)
	go func() { var x S; x.Set(11); done <- x }()
	fmt.Println(<-done)
}
`)
}
