package integration_test

import "testing"

// A promoted field reached through a nil embedded struct pointer panics on
// access, including when taking its address.
func TestNilEmbeddedPointerPromotedFieldPanics(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Inner struct {
	I int
}

type Mid struct {
	*Inner
}

type Outer struct {
	*Mid
}

func shouldPanic(name string, f func()) {
	defer func() {
		if recover() == nil {
			fmt.Println(name, "no-panic")
			return
		}
		fmt.Println(name, "panic")
	}()
	f()
}

func main() {
	shouldPanic("field", func() {
		t := &Mid{}
		_ = t.I
	})
	shouldPanic("addr", func() {
		t := &Mid{}
		p := &t.I
		_ = p
	})
	shouldPanic("deep", func() {
		t := &Outer{}
		_ = t.I
	})
	shouldPanic("deep-addr", func() {
		t := &Outer{}
		p := &t.I
		_ = p
	})
}
`)
}
