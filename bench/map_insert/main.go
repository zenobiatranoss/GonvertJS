package main

import "fmt"

func main() {
	m := make(map[int]int, 200000)
	for i := 0; i < 200000; i++ {
		m[i] = i * 2
	}
	total := 0
	for i := 0; i < 200000; i++ {
		total += m[i]
	}
	fmt.Println(total)
}
