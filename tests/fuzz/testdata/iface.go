package main

import "fmt"

type S struct{ V int }

func (s S) String() string { return fmt.Sprint(s.V) }

func main() {
	var x any = S{V: 7}
	fmt.Println(x)
	v, ok := x.(S)
	fmt.Println(v.V, ok)
}
