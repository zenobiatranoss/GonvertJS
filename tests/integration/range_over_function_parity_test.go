package integration_test

import "testing"

func TestRangeOverFunctionStopsOnBreak(t *testing.T) {
	source := `package main

import "fmt"

func seq(yield func(int) bool) {
	for i := 1; i <= 3; i++ {
		fmt.Println("yield", i)
		if !yield(i) {
			fmt.Println("stopped", i)
			return
		}
	}
	fmt.Println("finished")
}

func main() {
	for v := range seq {
		fmt.Println("got", v)
		if v == 2 {
			break
		}
	}
}
`

	requireGoNodeParity(t, source)
}

func TestRangeOverFunctionValueShapes(t *testing.T) {
	source := `package main

import "fmt"

func pairs(yield func(int, string) bool) {
	for i := 1; i <= 3; i++ {
		if !yield(i, fmt.Sprintf("v%d", i)) {
			return
		}
	}
	fmt.Println("done")
}

func main() {
	for k, v := range pairs {
		fmt.Println(k, v)
	}

	for range pairs {
		fmt.Println("tick")
	}

	for k, v := range pairs {
		fmt.Println("pair", k, v)
		if k == 2 {
			break
		}
	}
}
`

	requireGoNodeParity(t, source)
}

func TestRangeOverFunctionWithWait(t *testing.T) {
	source := `package main

import (
	"fmt"
	"time"
)

func delayed(yield func(int) bool) {
	time.Sleep(time.Millisecond)
	if !yield(1) {
		return
	}
	time.Sleep(time.Millisecond)
	yield(2)
	time.Sleep(time.Millisecond)
}

func main() {
	for v := range delayed {
		fmt.Println(v)
	}
	fmt.Println("after")
}
`

	requireGoNodeParity(t, source)
}

func TestRangeOverFunctionWithChannel(t *testing.T) {
	source := `package main

import "fmt"

func fromChan(ch <-chan int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for v := range ch {
			if !yield(v) {
				fmt.Println("iterator stopped")
				return
			}
		}
		fmt.Println("iterator done")
	}
}

func main() {
	ch := make(chan int, 1)
	go func() {
		for i := 1; i <= 3; i++ {
			ch <- i
		}
		close(ch)
	}()

	for v := range fromChan(ch) {
		fmt.Println(v)
		if v == 2 {
			break
		}
	}

	fmt.Println("after")
}
`

	requireGoNodeParity(t, source)
}
