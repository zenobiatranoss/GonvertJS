package main

import (
	"fmt"
	"github.com/google/uuid"
)

func main() {
	u := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
	fmt.Println(u.String(), u.Version(), u.Variant())
	ns := uuid.NameSpaceDNS
	u2 := uuid.NewSHA1(ns, []byte("hello"))
	fmt.Println(u2.String())
}
