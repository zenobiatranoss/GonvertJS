package main

import "fmt"

func main() {
	m := map[string]int{"a": 1}
	m["b"] = 2
	delete(m, "a")
	v, ok := m["a"]
	fmt.Println(len(m), m["b"], v, ok)
}
