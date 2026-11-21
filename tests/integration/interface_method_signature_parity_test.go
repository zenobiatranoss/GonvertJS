package integration_test

import "testing"

func TestInterfaceMethodSignatureParity(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type T1 struct {
	x, y int
}

type T2 struct {
	z, w byte
}

type T3 T1

type MyInt int

func (MyInt) m(*T1) {}

type wantsT1 interface {
	m(*T1)
}

type wantsT2 interface {
	m(*T2)
}

func main() {
	var value interface{} = MyInt(0)

	_, anonymousT1 := value.(interface {
		m(*T1)
	})
	_, anonymousT2 := value.(interface {
		m(*T2)
	})
	_, anonymousT3 := value.(interface {
		m(*T3)
	})
	fmt.Println(anonymousT1, anonymousT2, anonymousT3)

	_, namedT1 := value.(wantsT1)
	_, namedT2 := value.(wantsT2)
	fmt.Println(namedT1, namedT2)

	var pointer interface{} = new(T1)
	_, pointerT1 := pointer.(*T1)
	_, pointerT2 := pointer.(*T2)
	fmt.Println(pointerT1, pointerT2)
}`)
}
