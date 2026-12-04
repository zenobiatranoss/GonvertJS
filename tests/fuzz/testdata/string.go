package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "héllo,世界"
	fmt.Println(len(s), len([]rune(s)))
	fmt.Println(strings.ToUpper("abc"))
	fmt.Println(strings.Split("a,b,c", ","))
}
