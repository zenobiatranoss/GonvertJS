package main

import "fmt"

func main() {
	n := 0
	f := func(x int) { n += x }
	f(2)
	f(3)
	fmt.Println(n)
}
