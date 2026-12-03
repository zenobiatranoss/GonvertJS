package integration_test

import "testing"

// A pointer receiver of a named scalar type converted to another pointer type, and a pointer to it printed through its String method.
func TestPointerConversionOfScalarReceiver(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"time"
)

type durationValue time.Duration

func newDurationValue(val time.Duration, p *time.Duration) *durationValue {
	*p = val
	return (*durationValue)(p)
}

func (d *durationValue) String() string { return (*time.Duration)(d).String() }

type intValue int

func (i *intValue) String() string { return fmt.Sprint(int(*i)) }

func main() {
	var t time.Duration
	d := newDurationValue(1500*time.Millisecond, &t)
	fmt.Println(d.String(), d)
	var n int = 7
	iv := (*intValue)(&n)
	fmt.Println(iv.String(), iv)
}
`)
}
