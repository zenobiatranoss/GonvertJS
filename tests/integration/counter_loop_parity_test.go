package integration_test

import "testing"

// plain counter loops get a bare ++. the cases where the body fiddles with the
// counter, or the bound is huge, have to keep behaving like go.
func TestCounterLoops(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math"
)

func main() {
	sum := 0
	for i := 0; i < 10; i++ {
		sum += i
	}
	fmt.Println(sum)

	for i := 0; i <= 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// body skips ahead
	for i := 0; i < 10; i++ {
		if i%3 == 0 {
			i += 2
		}
		fmt.Print(i, " ")
	}
	fmt.Println()

	// address taken
	for i := 0; i < 3; i++ {
		p := &i
		*p += 1
		fmt.Print(i, " ")
	}
	fmt.Println()

	// closures see one copy per iteration
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i * 10 })
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()

	// huge bound, breaks out long before it matters
	n := int64(math.MaxInt64)
	count := 0
	for i := int64(0); i < n; i++ {
		count++
		if count == 5 {
			break
		}
	}
	fmt.Println(count)

	// uint counter
	for i := uint(0); i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// nested with labels
outer:
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if j == 2 {
				continue outer
			}
			if i == 3 {
				break outer
			}
			fmt.Print(i, j, " ")
		}
	}
	fmt.Println()
}
`)
}

// the counter can be renamed in the output when it shadows another i
func TestCounterLoopShadowing(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	i := 100
	for i := 0; i < 3; i++ {
		for i := 1; i <= 2; i++ {
			fmt.Print(i, " ")
		}
	}
	fmt.Println(i)
}
`)
}
