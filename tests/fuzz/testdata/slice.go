package main

import "fmt"

func main() {
	s := []int{1, 2, 3}
	s = append(s, 4, 5)
	t := make([]int, len(s))
	copy(t, s)
	t[0] = 9
	fmt.Println(s, t, len(s), cap(s))
}
