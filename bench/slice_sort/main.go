package main

import (
	"fmt"
	"sort"
)

func main() {
	n := 200000
	s := make([]int, n)
	x := uint32(12345)
	for i := 0; i < n; i++ {
		x = x*1664525 + 1013904223
		s[i] = int(x >> 8)
	}
	sort.Ints(s)
	total := 0
	for i, v := range s {
		if i%1000 == 0 {
			total += v
		}
	}
	fmt.Println(total)
}
