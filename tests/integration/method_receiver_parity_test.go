package integration_test

import "testing"

func TestMethodReceiverParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type valueReceiver byte

func (v valueReceiver) M() int { return int(v) + 1 }

type pointerReceiver byte

func (p *pointerReceiver) M() int { return int(*p) + 2 }

func main() {
	v := valueReceiver(3)
	p := pointerReceiver(4)

	var i interface{ M() int } = &v
	var j interface{ M() int } = &p

	f := i.M
	g := j.M

	fmt.Println(v.M(), (&v).M(), p.M(), (&p).M())
	fmt.Println(i.M(), j.M())
	fmt.Println(f(), g())
}`)
}
