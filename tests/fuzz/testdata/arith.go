package main

import "fmt"

func main() {
	a, b := 7, 3
	fmt.Println(a+b, a-b, a*b, a/b, a%b)
	fmt.Println(float64(a) / float64(b))
}
