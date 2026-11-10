package integration_test

import "testing"

// Methods and indexing on a pointer to an array.
func TestPointerToArrayMethods(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type ID [4]byte

func (id *ID) Load(b []byte) error {
	copy(id[:], b)
	return nil
}

func (id *ID) Set(i int, v byte) { id[i] = v }

func (id ID) Sum() (s int) {
	for _, x := range id {
		s += int(x)
	}
	return
}

func From(b []byte) (id ID, err error) {
	err = id.Load(b)
	return id, err
}

func main() {
	var a ID
	a.Load([]byte{1, 2, 3, 4})
	a.Set(0, 9)
	fmt.Println(a, a.Sum())
	p := &a
	p.Set(1, 8)
	fmt.Println(p[:2], len(p), a)
	b, err := From([]byte{5, 6, 7, 8})
	fmt.Println(b, err, b.Sum())
	q := &b
	for i := range q {
		q[i]++
	}
	fmt.Println(b, q[1:3])
}
`)
}

// A value receiver that is changed works on a copy.
func TestValueReceiverCopySemantics(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type V struct {
	major, minor uint64
	pre          string
}

func (v V) IncMinor() V {
	vNext := v
	vNext.minor++
	vNext.pre = ""
	return vNext
}

func (v V) Bump() V {
	v.major++
	return v
}

func (v *V) String() string { return fmt.Sprint(v.major, ".", v.minor) }

func main() {
	v := &V{1, 2, "x"}
	a := v.IncMinor()
	b := v.Bump()
	c := v.IncMinor()
	fmt.Println(v, &a, &b, &c)
	w := V{5, 5, ""}
	x := w.IncMinor()
	y := w.Bump()
	fmt.Println(&w, &x, &y)
}
`)
}

// a.f, err = call() keeps the result types.
func TestTupleAssignToFieldKeepsType(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"strconv"
)

type V struct{ major, minor uint64 }

func parse(s string) (*V, error) {
	sv := &V{}
	var err error
	sv.major, err = strconv.ParseUint(s, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("error parsing: %w", err)
	}
	if s != "" {
		sv.minor, err = strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("again: %w", err)
		}
	}
	return sv, nil
}

func main() {
	v, err := parse("12")
	fmt.Println(v, err)
	_, err = parse("x")
	fmt.Println(err)
}
`)
}

// Pointer to a named scalar: assertion, method call on an assertion result, Stringer.
func TestNamedBoolPointerInterfaces(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"strconv"
)

type Value interface {
	String() string
	Type() string
}

type boolFlag interface {
	Value
	IsBoolFlag() bool
}

type boolValue bool

func newBoolValue(val bool, p *bool) *boolValue {
	*p = val
	return (*boolValue)(p)
}

func (b *boolValue) String() string   { return strconv.FormatBool(bool(*b)) }
func (b *boolValue) Type() string     { return "bool" }
func (b *boolValue) IsBoolFlag() bool { return true }
func (b *boolValue) Set(s string) error {
	v, err := strconv.ParseBool(s)
	*b = boolValue(v)
	return err
}

type intValue int

func (i *intValue) String() string { return strconv.Itoa(int(*i)) }
func (i *intValue) Type() string   { return "int" }

func isNoOpt(v Value) bool {
	if bf, ok := v.(boolFlag); ok {
		return bf.IsBoolFlag()
	}
	return false
}

func main() {
	var b bool
	var n int
	vals := []Value{newBoolValue(true, &b), (*intValue)(&n)}
	for _, v := range vals {
		fmt.Println(v.Type(), v.String(), isNoOpt(v))
	}
	vals[0].(*boolValue).Set("false")
	fmt.Println(b, vals[0])
	fmt.Printf("%T %T\n", vals[0], vals[1])
}
`)
}

// return of a multi-value call whose callee is a map element.
func TestTupleReturnFromDynamicCall(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type C struct{ n int }
type cf func(v int, c *C) (bool, error)

var ops = map[string]cf{
	">=": ge,
	"<":  lt,
}

func ge(v int, c *C) (bool, error) {
	if v >= c.n {
		return true, nil
	}
	return false, fmt.Errorf("%d less than %d", v, c.n)
}
func lt(v int, c *C) (bool, error) {
	if v < c.n {
		return true, nil
	}
	return false, fmt.Errorf("%d not less than %d", v, c.n)
}
func (c *C) check(op string, v int) (bool, error) { return ops[op](v, c) }

func main() {
	cs := [][]*C{{{2}, {5}}}
	ops2 := []string{">=", "<"}
	for _, v := range []int{1, 3, 7} {
		ok := false
		for _, o := range cs {
			joy := true
			for i, c := range o {
				if check, _ := c.check(ops2[i], v); !check {
					joy = false
					break
				}
			}
			if joy {
				ok = true
			}
		}
		fmt.Println(v, ok)
	}
}
`)
}

// A parameter of a function literal inside a method may be called what the receiver is called.
func TestClosureParameterShadowsReceiver(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Cmd struct {
	Name string
	Subs []*Cmd
}

func (c *Cmd) Find(args []string) (*Cmd, []string) {
	var inner func(*Cmd, []string) (*Cmd, []string)
	inner = func(c *Cmd, a []string) (*Cmd, []string) {
		if len(a) == 0 {
			return c, a
		}
		for _, s := range c.Subs {
			if s.Name == a[0] {
				return inner(s, a[1:])
			}
		}
		return c, a
	}
	return inner(c, args)
}

func main() {
	leaf := &Cmd{Name: "leaf"}
	root := &Cmd{Name: "root", Subs: []*Cmd{{Name: "mid", Subs: []*Cmd{leaf}}}}
	c, rest := root.Find([]string{"mid", "leaf", "x"})
	fmt.Println(c.Name, rest)
	c, rest = root.Find([]string{"nope"})
	fmt.Println(c.Name, rest)
}
`)
}
