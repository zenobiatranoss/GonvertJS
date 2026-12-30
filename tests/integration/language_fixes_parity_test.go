package integration_test

import (
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// a local that shares its name with the function it is initialised from: the call on the right means the function
func TestLocalShadowsFunctionBeingCalled(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func code(n int) int { return n * 2 }

func f(n int) int {
	code := code(n)
	return code + 1
}

func g(n int) int {
	if n > 0 {
		code := code(n)
		fmt.Println(code)
	}
	for i := 0; i < 2; i++ {
		code := code(i)
		_ = code
	}
	return 0
}

func main() {
	fmt.Println(f(3), g(2))
}
`)
}

// a named slice, map or number stored into a field of an interface that has methods
func TestNamedValueStoredInInterfaceField(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type encoder interface{ Len() int }
type bytesEncoder []byte

func (b bytesEncoder) Len() int { return len(b) }

type holder struct{ tag encoder }

func main() {
	buf := []byte("abc")
	var a encoder = bytesEncoder(buf)
	h := &holder{}
	h.tag = bytesEncoder(buf)
	var h2 holder
	h2.tag = bytesEncoder(buf[:2])
	b := bytesEncoder(buf)
	h2.tag = b
	fmt.Println(a.Len(), h.tag.Len(), h2.tag.Len())
}
`)
}

// base64.NewEncoder and NewDecoder stream
func TestBase64Streaming(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

func main() {
	var b bytes.Buffer
	w := base64.NewEncoder(base64.StdEncoding, &b)
	w.Write([]byte("hello "))
	w.Write([]byte("streaming world"))
	fmt.Println(w.Close())
	fmt.Println(b.String())
	out, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, strings.NewReader(b.String())))
	fmt.Println(string(out), err)
	out, err = io.ReadAll(base64.NewDecoder(base64.URLEncoding, strings.NewReader("aGVs\nbG8=")))
	fmt.Println(string(out), err)
	_, err = io.ReadAll(base64.NewDecoder(base64.StdEncoding, strings.NewReader("a$b")))
	fmt.Println(err != nil)
}
`)
}

// sync.Map: Swap, CompareAndDelete, Clear, and Range stopping early
func TestSyncMapMethods(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"sync"
)

func main() {
	var m sync.Map
	m.Store("a", 1)
	m.Store("b", 2)
	m.Store("c", 3)
	p, loaded := m.Swap("a", 10)
	fmt.Println(p, loaded)
	p, loaded = m.Swap("z", 26)
	fmt.Println(p, loaded)
	fmt.Println(m.CompareAndSwap("b", 2, 20), m.CompareAndSwap("b", 2, 21))
	fmt.Println(m.CompareAndDelete("c", 4), m.CompareAndDelete("c", 3))
	n := 0
	m.Range(func(k, v any) bool {
		n++
		return false
	})
	fmt.Println(n)
	m.Clear()
	_, ok := m.Load("a")
	fmt.Println(ok)
}
`)
}

func TestSizeofTypeParameter(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"unsafe"
)

func capFor[E any](n uint64) int {
	var e E
	if unsafe.Sizeof(e) == 0 {
		return int(n)
	}
	return int(n)
}

func main() {
	fmt.Println(capFor[int](5), capFor[string](7))
}
`)
}

func TestReturnCallIntoNamedResultsWithDefer(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type inner struct{}

func (inner) Write(p []byte) (int, error) { return len(p), nil }

type outer struct{ fw *inner }

func (o *outer) Write(p []byte) (n int, err error) {
	defer func() {}()
	if o.fw == nil {
		return 0, fmt.Errorf("none")
	}
	return o.fw.Write(p)
}

func main() {
	o := &outer{fw: &inner{}}
	fmt.Println(o.Write([]byte("abc")))
	fmt.Println((&outer{}).Write(nil))
}
`)
}

func TestSyncMapNamedKeys(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"sync"
)

type Code uint16

func main() {
	var m sync.Map
	m.Store(Code(8), "eight")
	var k Code = 8
	v, ok := m.Load(k)
	fmt.Println(v, ok)
	_, ok = m.Load(Code(9))
	fmt.Println(ok)
	m.Delete(k)
	_, ok = m.Load(k)
	fmt.Println(ok)
}
`)
}

func TestShiftByMoreThanTheWidth(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	var ch rune = -1
	fmt.Println(uint64(1)<<uint(ch) == 0, uint32(1)<<uint(ch))
	var n uint = 70
	fmt.Println(uint64(1)<<n, int8(1)<<n)
}
`)
}

func TestBufioWritesBytesAndReadsReaders(t *testing.T) {
	runParityTest(t, `package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

func main() {
	var b bytes.Buffer
	w := bufio.NewWriter(&b)
	w.WriteByte(169)
	w.Write([]byte{200, 1})
	w.Flush()
	fmt.Println(b.Bytes())

	data := []byte("0123456789abcdefghij")
	rs := io.NewSectionReader(bytes.NewReader(data), 4, 12)
	r := bufio.NewReader(rs)
	p := make([]byte, 5)
	n, err := io.ReadFull(r, p)
	fmt.Println(n, err, string(p))
}
`)
}

func TestGoStatementEvaluatesArgumentsEagerly(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"sync"
)

type box struct{ n int }

func (b box) show(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("box", b.n)
}

func main() {
	var wg sync.WaitGroup
	x := 1
	wg.Add(1)
	go func(v int) {
		defer wg.Done()
		fmt.Println("v", v)
	}(x)
	x = 2
	wg.Wait()
	b := box{5}
	wg.Add(1)
	go b.show(&wg)
	b.n = 9
	wg.Wait()
}
`)
}

func TestUserFunctionNamedCopyAndBlankTypes(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type _ struct{}
type _ int

func copy(a, b int) int { return a + b }

type I interface{ M() }
type T struct{}

func (T) M() { fmt.Println("m") }

func main() {
	fmt.Println(copy(1, 2))
	_ = func() {}
	var i I = T{}
	_ = i.M
	ia := make([]any, 2)
	ia[1] = int8(29)
	fmt.Printf("%T\n", ia[1])
}
`)
}

func TestElidedPointerLiteralThroughNamedPointerAndTypeParam(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type S struct{ f int }
type PS *S

func b() []PS { return []PS{{f: 1}} }
func c[P *S]() []P { return []P{{f: 2}} }

func main() {
	fmt.Println(b()[0].f, c[*S]()[0].f)
}
`)
}

func TestTypeAssertOnTypeParameter(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func is[T any](v any) bool {
	_, ok := v.(T)
	return ok
}

func kind[T any](v any) string {
	switch v.(type) {
	case T:
		return "T"
	case string:
		return "string"
	}
	return "other"
}

func main() {
	fmt.Println(is[int](1), is[int]("a"), is[string]("a"))
	fmt.Println(kind[int](1), kind[int]("s"), kind[int](2.5))
}
`)
}

func TestGenericInstanceAssertionsAndMethodCallsOnTypeParams(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type List[a any] interface{ Len() int }
type Nil[a any] struct{}
type Cons[a any] struct {
	Head a
	Tail List[a]
}

func (Nil[a]) Len() int    { return 0 }
func (c Cons[a]) Len() int { return 1 + c.Tail.Len() }

type Stringer interface{ String() string }
type myint int

func (i myint) String() string { return fmt.Sprint("n", int(i)) }

func all[T Stringer](s []T) []string {
	var out []string
	for _, v := range s {
		f := v.String
		out = append(out, v.String(), f())
	}
	return out
}

type I interface{ foo() int }

func (i myint) foo() int { return int(i) }

func sw[T I](i I) {
	switch x := i.(type) {
	case T:
		fmt.Println("T", x.foo())
	default:
		fmt.Println("other", x.foo())
	}
}

type Number interface{ ~uint8 | ~int }

func largest[T Number](xs []T) T {
	var m T
	for _, x := range xs {
		if x > m {
			m = x
		}
	}
	return m
}

func main() {
	var l List[bool] = Cons[bool]{true, Cons[bool]{false, Nil[bool]{}}}
	c := l.(Cons[bool])
	_, ok := c.Tail.(Nil[bool])
	fmt.Println(c.Len(), ok)
	fmt.Println(all([]myint{1, 2}))
	sw[myint](myint(3))
	fmt.Println(largest([]byte{1, 3, 2}))
}
`)
}

func TestComplexNumbersInGenerics(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Number interface{ ~int | ~float64 | ~complex128 }

func add[T Number](a, b T) T { return a + b }
func mul[T Number](a, b T) T { return a * b }
func neg[T Number](a T) T    { return -a }

func sum[T Number](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	total++
	return total
}

func main() {
	fmt.Println(add(1, 2), add(1.5, 2.5), add(1+2i, 3+4i))
	fmt.Println(mul(1+2i, 3+4i), neg(2+1i), neg(3))
	fmt.Println(sum(1+1i, 2+2i), sum(1, 2, 3))
}
`)
}

func TestSliceOfTypeParameterKeepsItsName(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func wrap[T any](v T) any { return []T{v} }

func is[T any](v any) bool {
	_, ok := v.([]T)
	return ok
}

func main() {
	a := wrap(1)
	fmt.Printf("%T %v\n", a, a)
	fmt.Println(is[int](a), is[string](a))
}
`)
}

func TestValueHoldsOnlyItsValueMethods(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type T int

func (t T) V()  {}
func (t *T) P() {}

type P interface{ P() }
type V interface{ V() }

type S struct{ T }

func main() {
	t := T(42)
	var i any = t
	_, isP := i.(P)
	_, isV := i.(V)
	var j any = &t
	_, ptrP := j.(P)
	fmt.Println(isP, isV, ptrP)

	var s S
	s.T = 7
	s.P()
	var p P = &s
	p.P()
	fmt.Println(s.T)
}
`)
}

func TestGenericCallWithExplicitTypesReturningTwoValues(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func two[T any]() (*T, *T) { return new(T), new(T) }

func pair[K comparable, V any](k K, v V) (K, V) { return k, v }

func main() {
	a, b := two[int]()
	*a = 4
	fmt.Println(*a, *b, a != b)
	k, v := pair[string, int]("x", 1)
	fmt.Println(k, v)
}
`)
}

func TestTypeParametersLimitedToSlicesMapsAndStructs(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Pt struct{ X, Y int }

func (p Pt) Sum() int { return p.X + p.Y }

func build[U interface {
	Pt
	Sum() int
}](x, y int) int {
	return U{X: x, Y: y}.Sum()
}

func clone[S ~[]E, E any](s S) S {
	out := make(S, len(s))
	copy(out, s)
	return out
}

func copyMap[M ~map[K]V, K comparable, V any](m M) M {
	out := make(M, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

type Node struct {
	key         int
	left, right *Node
}

func insert(root **Node, key int) {
	pn := root
	for *pn != nil {
		if key < (*pn).key {
			pn = &(*pn).left
		} else {
			pn = &(*pn).right
		}
	}
	*pn = &Node{key: key}
}

func main() {
	fmt.Println(build[Pt](1, 2))
	fmt.Println(clone([]int{1, 2, 3}), copyMap(map[string]int{"a": 1}))
	var root *Node
	for _, k := range []int{5, 3, 8, 1, 4} {
		insert(&root, k)
	}
	fmt.Println(root.key, root.left.key, root.right.key, root.left.left.key, root.left.right.key)
}
`)
}

func TestFloatSortPutsNaNFirstAndHandlesInfinities(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math"
	"slices"
	"sort"
)

func main() {
	a := []float64{3, math.Inf(1), math.NaN(), -1, math.Inf(1), math.Inf(-1), 2}
	b := append([]float64(nil), a...)
	sort.Float64s(a)
	slices.Sort(b)
	fmt.Println(a)
	fmt.Println(b)
}
`)
}

func TestPointersToStructFieldsCompareEqual(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type elem[T any] struct {
	next, prev *elem[T]
	v          T
}

type list[T any] struct {
	root elem[T]
	n    int
}

func (l *list[T]) init() *list[T] {
	l.root.next = &l.root
	l.root.prev = &l.root
	return l
}

func main() {
	var l list[int]
	l.init()
	root := &l.root
	fmt.Println(l.root.next == root, l.root.prev == root, root == &l.root)
}
`)
}

func TestTypeParameterMethodExpressionsAndNamedSlices(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Stringer interface{ String() string }
type myint int

func (m myint) String() string { return fmt.Sprint("#", int(m)) }

type names []string

func (n names) String() string { return fmt.Sprint(len(n), " names") }

func show[T Stringer](v T) (string, string) {
	f := T.String
	return v.String(), f(v)
}

type I interface{ foo() int }

func (m myint) foo() int { return int(m) }

func pick[T I](i I) string {
	switch x := i.(type) {
	case T:
		return fmt.Sprint("T ", x.foo())
	}
	return "other"
}

func first[T interface{ []byte | string }](x T) byte { return x[0] }

func main() {
	fmt.Println(show(myint(4)))
	fmt.Println(show(names{"a", "b"}))
	fmt.Println(pick[I](myint(3)), pick[myint](myint(5)))
	fmt.Println(first("hi"), first([]byte("yo")))
}
`)
}

func TestAppendSpreadsStringOrBytesTypeParameter(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func add[S ~string | ~[]byte](buf *[]byte, s S) {
	*buf = append(*buf, s...)
}

func main() {
	var buf []byte
	add(&buf, "foo")
	add(&buf, []byte("bar"))
	add(&buf, "é")
	fmt.Println(string(buf), len(buf))
}
`)
}

func TestStructsOfDifferentTypesAreNotEqualInAnInterface(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type A struct{ n int }
type B struct{ n int }
type E1 struct{}
type E2 struct{}

func main() {
	var a, b any = A{1}, B{1}
	fmt.Println(a == b, a == A{1}, b == B{1})
	var e, f any = E1{}, E2{}
	fmt.Println(e == f, e == E1{})
	m := map[any]int{E1{}: 1, E2{}: 2}
	fmt.Println(len(m), m[E1{}], m[E2{}])
}
`)
}

func TestErrorfWithSeveralWrapVerbs(t *testing.T) {
	runParityTest(t, `package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
)

func main() {
	w := fmt.Errorf("a %w and %w", io.EOF, fs.ErrNotExist)
	fmt.Println(w, errors.Is(w, io.EOF), errors.Is(w, fs.ErrNotExist), errors.Unwrap(w) == nil)
	x := fmt.Errorf("100%% %w, got %d", io.ErrClosedPipe, 3)
	fmt.Println(x, errors.Is(x, io.ErrClosedPipe), errors.Unwrap(x) == io.ErrClosedPipe)
	y := fmt.Errorf("%w|%w", nil, io.EOF)
	fmt.Println(y, errors.Is(y, io.EOF))
}
`)
}

func TestPathErrorFieldsFromOpen(t *testing.T) {
	runParityTest(t, `package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.Open("/nonexistent/x")
	var pe *fs.PathError
	fmt.Println(errors.As(err, &pe))
	fmt.Println(pe.Op, pe.Path, pe.Err, errors.Is(err, fs.ErrNotExist))
	fmt.Println(pe.Unwrap() == pe.Err)
}
`)
}

func TestTypeAssertAndSwitchOnPathError(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"io/fs"
	"os"
	"strconv"
)

func main() {
	_, err := os.ReadFile("/nonexistent/y")
	switch e := err.(type) {
	case *fs.PathError:
		fmt.Println("path", e.Op, e.Path)
	default:
		fmt.Printf("other %T\n", e)
	}
	_, err = strconv.Atoi("x")
	if ne, ok := err.(*strconv.NumError); ok {
		fmt.Println(ne.Func, ne.Num, ne.Err)
	}
	err = os.Remove("/nonexistent/z")
	pe, ok := err.(*fs.PathError)
	fmt.Println(ok, pe.Op)
}
`)
}

func TestSlicesDeleteWorksInPlaceAndClearsTheTail(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"slices"
)

type pt struct{ x, y int }

func main() {
	a := []int{1, 2, 3, 4, 5}
	d := slices.Delete(a, 1, 3)
	fmt.Println(d, len(d), cap(d), a)

	s := []string{"a", "b", "c", "d"}
	t := slices.Delete(s[1:], 0, 2)
	fmt.Printf("%q %q %d\n", t, s, cap(t))

	p := []pt{{1, 2}, {3, 4}, {5, 6}}
	q := slices.Delete(p, 0, 1)
	fmt.Println(q, p)

	var n []int
	fmt.Println(slices.Delete(n, 0, 0) == nil)
	all := slices.Delete([]int{1, 2}, 0, 2)
	fmt.Println(all, len(all), all == nil)

	b := []byte("hello")
	b = slices.Delete(b, 1, 3)
	fmt.Println(string(b), len(b))

	defer func() { fmt.Println(recover() != nil) }()
	slices.Delete(a, 2, 9)
}
`)
}

func TestSlicesInsertUsesTheRoomItHas(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2, 3, 4, 5}
	r := slices.Insert(a[:3], 1, 9)
	fmt.Println(r, len(r), cap(r), a)

	g := slices.Insert(a, 1, 9, 8)
	fmt.Println(g, len(g), cap(g), a)

	z := make([]int, 2, 8)
	w := slices.Insert(z, 2, 5)
	fmt.Println(w, len(w), cap(w), z[:3])

	var n []string
	n = slices.Insert(n, 0, "x", "y")
	fmt.Println(n, len(n))
	fmt.Println(slices.Insert(n, 2, "z"), slices.Insert(n, 1))

	b := slices.Insert([]byte("ac"), 1, 'b')
	fmt.Println(string(b))

	defer func() { fmt.Println(recover() != nil) }()
	slices.Insert(n, 7, "q")
}
`)
}

func TestSlicesCompactOverwritesItsInput(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	a := []int{1, 1, 2, 2, 3}
	c := slices.Compact(a)
	fmt.Println(c, len(c), cap(c), a)

	s := []string{"a", "A", "b", "B", "b", "c"}
	t := slices.CompactFunc(s, strings.EqualFold)
	fmt.Printf("%q %q\n", t, s)

	fmt.Println(slices.Compact([]int{7}), slices.Compact([]int(nil)) == nil)
	fmt.Println(slices.Compact([]float64{1, 1, 2}), slices.Compact([]bool{true, true, false}))

	b := []byte("aabccc")
	fmt.Println(string(slices.Compact(b)), string(b))
}
`)
}

func TestSlicesDeleteFuncKeepsCapacity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"slices"
)

type job struct {
	id   int
	done bool
}

func main() {
	a := []int{1, 2, 3, 4, 5, 6}
	d := slices.DeleteFunc(a, func(x int) bool { return x%2 == 0 })
	fmt.Println(d, len(d), cap(d), a)

	js := []job{{1, true}, {2, false}, {3, true}}
	left := slices.DeleteFunc(js, func(j job) bool { return j.done })
	fmt.Println(left, js)

	none := slices.DeleteFunc([]string{"a"}, func(s string) bool { return false })
	fmt.Println(none, len(none))
	var n []int
	fmt.Println(slices.DeleteFunc(n, func(int) bool { return true }) == nil)
	every := slices.DeleteFunc([]int{1, 2}, func(int) bool { return true })
	fmt.Println(every, len(every), cap(every))
}
`)
}

func TestSlicesGrowReservesRoom(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2, 3}
	g := slices.Grow(a, 10)
	fmt.Println(g, len(g), cap(g) >= 13, cap(a))
	g = append(g, 4)
	fmt.Println(g, a)

	roomy := make([]int, 1, 9)
	same := slices.Grow(roomy, 5)
	fmt.Println(len(same), cap(same))

	var n []string
	n = slices.Grow(n, 4)
	fmt.Println(n == nil, len(n), cap(n) >= 4)

	defer func() { fmt.Println(recover()) }()
	slices.Grow(a, -1)
}
`)
}

func TestSlicesClipCutsOffSpareCapacity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2, 3, 4, 5}
	c := slices.Clip(a[:2])
	fmt.Println(c, len(c), cap(c))
	c = append(c, 99)
	fmt.Println(c, a)

	var n []int
	fmt.Println(slices.Clip(n) == nil)
	e := slices.Clip([]int{})
	fmt.Println(e == nil, len(e), cap(e))
}
`)
}

func TestSlicesReplaceSwapsARange(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2, 3, 4, 5}
	r := slices.Replace(a, 1, 3, 7)
	fmt.Println(r, len(r), cap(r), a)

	b := []int{1, 2, 3}
	g := slices.Replace(b, 1, 2, 8, 9, 10)
	fmt.Println(g, len(g), b)

	s := []string{"a", "b", "c"}
	fmt.Println(slices.Replace(s, 0, 3, "z"), slices.Replace(s, 1, 1, "ins"))

	by := []byte("hello world")
	by = slices.Replace(by, 0, 5, 'H', 'i')
	fmt.Println(string(by))
	by = slices.Replace(by, 2, 3, '!', '!', '!')
	fmt.Println(string(by))

	defer func() { fmt.Println(recover() != nil) }()
	slices.Replace(a, 4, 2, 1)
}
`)
}

func TestBufioWriterFlushesWhenItsBufferFills(t *testing.T) {
	runParityTest(t, `package main

import (
	"bufio"
	"fmt"
	"os"
)

type spy struct{ calls []string }

func (s *spy) Write(p []byte) (int, error) {
	s.calls = append(s.calls, string(p))
	return len(p), nil
}

func main() {
	var s spy
	w := bufio.NewWriterSize(&s, 8)
	w.WriteString("abc")
	fmt.Println(w.Buffered(), w.Available(), len(s.calls))
	w.WriteString("defgh")
	fmt.Println(w.Buffered(), w.Available(), s.calls)
	w.WriteString("ijk")
	fmt.Println(w.Buffered(), s.calls)
	w.WriteString("0123456789ABCDEF")
	fmt.Println(w.Buffered(), s.calls)
	w.WriteByte('!')
	w.WriteRune('é')
	fmt.Println(w.Buffered(), w.Size())
	w.Flush()
	fmt.Printf("%q\n", s.calls)

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	fmt.Fprintf(out, "buffered %d\n", 1)
	fmt.Println("direct first")
}
`)
}

func TestSharpVIgnoresStringMethods(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Color int

func (c Color) String() string { return "col" }

type G struct{ a int }

func (G) GoString() string { return "G!" }
func (G) String() string   { return "gs" }

func main() {
	fmt.Printf("%#v %#v %#v\n", Color(1), G{}, []Color{1, 2})
	fmt.Printf("%v %s %d %x %+v\n", Color(1), Color(1), Color(1), Color(255), Color(2))
	fmt.Printf("%#v %#v\n", map[string]Color{"a": 1}, struct{ C Color }{2})
	fmt.Println(fmt.Sprintf("%#v|%v", Color(7), Color(7)))
}
`)
}

func TestSharpVOfADuration(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Printf("%#v %#v\n", time.Second, 90*time.Minute)
	fmt.Printf("%v %d %s\n", time.Second, time.Second, 2*time.Hour)
	var d time.Duration = 1500 * time.Millisecond
	fmt.Printf("%#v|%v\n", d, d)
}
`)
}

func TestSharpVOfErrorsNew(t *testing.T) {
	runParityTest(t, `package main

import (
	"errors"
	"fmt"
)

func main() {
	e := errors.New("boom")
	fmt.Printf("%#v|%v|%s\n", e, e, e)
	fmt.Printf("%#v\n", errors.New("with \"quotes\""))
}
`)
}

func TestTryLockOnMutexAndRWMutex(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	fmt.Println(mu.TryLock(), mu.TryLock())
	mu.Unlock()
	fmt.Println(mu.TryLock())
	mu.Unlock()

	var rw sync.RWMutex
	rw.RLock()
	rw.RLock()
	fmt.Println(rw.TryLock(), rw.TryRLock())
	rw.RUnlock()
	rw.RUnlock()
	rw.RUnlock()
	fmt.Println(rw.TryLock(), rw.TryRLock(), rw.TryLock())
	rw.Unlock()

	var l sync.Locker = &mu
	fmt.Println(l != nil)
}
`)
}

func TestHeapFixAndRemoveSiftBothWays(t *testing.T) {
	runParityTest(t, `package main

import (
	"container/heap"
	"fmt"
)

type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *IntHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *IntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func main() {
	h := &IntHeap{5, 2, 8, 9, 7, 6}
	heap.Init(h)
	fmt.Println(*h)
	(*h)[4] = 0
	heap.Fix(h, 4)
	fmt.Println(*h)
	(*h)[0] = 10
	heap.Fix(h, 0)
	fmt.Println(*h)
	fmt.Println(heap.Remove(h, 3), *h)
	heap.Remove(h, 2)
	fmt.Println(*h)
	for h.Len() > 0 {
		fmt.Print(heap.Pop(h), " ")
	}
	fmt.Println()
}
`)
}

func TestBinaryWriteAndSizeTakeStructs(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

type header struct {
	Magic   uint16
	Version int8
	_       [1]byte
	Length  uint32
	Ratio   float32
	Flags   [2]bool
}

type packet struct {
	ID   uint64
	Head header
}

func main() {
	var buf bytes.Buffer
	err := binary.Write(&buf, binary.BigEndian, header{0xCAFE, -1, [1]byte{}, 258, 1.5, [2]bool{true, false}})
	fmt.Println(buf.Bytes(), err, binary.Size(header{}))

	buf.Reset()
	binary.Write(&buf, binary.LittleEndian, packet{ID: 1, Head: header{Magic: 2, Length: 3}})
	fmt.Println(buf.Len(), buf.Bytes())

	buf.Reset()
	binary.Write(&buf, binary.LittleEndian, []header{{Magic: 1}, {Magic: 2}})
	fmt.Println(buf.Len(), binary.Size([]header{{}, {}, {}}))

	buf.Reset()
	binary.Write(&buf, binary.BigEndian, &struct {
		A uint16
		B int32
	}{1, -2})
	fmt.Println(buf.Bytes())
}
`)
}

func TestBinaryReadFillsStructs(t *testing.T) {
	runParityTest(t, `package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

type header struct {
	Magic  uint16
	Kind   int8
	_      [1]byte
	Length uint32
	Tags   [3]byte
}

type frame struct {
	Seq  uint32
	Head header
	Pos  [2]int16
}

func main() {
	var buf bytes.Buffer
	in := frame{Seq: 7, Head: header{Magic: 0xBEEF, Kind: -3, Length: 1 << 20, Tags: [3]byte{1, 2, 3}}, Pos: [2]int16{-5, 9}}
	binary.Write(&buf, binary.BigEndian, in)
	raw := append([]byte(nil), buf.Bytes()...)

	var out frame
	err := binary.Read(bytes.NewReader(raw), binary.BigEndian, &out)
	fmt.Printf("%+v %v\n", out, err)
	fmt.Println(out.Seq == in.Seq, out.Head.Tags == in.Head.Tags, out.Pos == in.Pos)

	var many [2]header
	err = binary.Read(bytes.NewReader(raw[4:]), binary.BigEndian, &many)
	fmt.Println(many[0].Magic, many[1].Kind, err)

	var short frame
	err = binary.Read(bytes.NewReader(raw[:5]), binary.BigEndian, &short)
	fmt.Println(err, short.Seq)
}
`)
}

func TestByteArraysCompareToLiteralArrays(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type key struct {
	Name string
	Tag  [3]byte
}

func main() {
	var zero key
	filled := key{Tag: [3]byte{0, 0, 0}}
	fmt.Println(zero == filled, zero.Tag == filled.Tag)

	var b [3]byte
	copy(b[:], "abc")
	fmt.Println(b == [3]byte{'a', 'b', 'c'}, b == [3]byte{})

	var x, y any = [2]int{1, 2}, [2]int{1, 2}
	fmt.Println(x == y)
}
`)
}

func TestByteArrayKeysInMaps(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type key struct {
	Name string
	Tag  [3]byte
}

func main() {
	m := map[key]int{}
	m[key{"a", [3]byte{1, 2, 3}}] = 1
	var k key
	k.Name = "a"
	copy(k.Tag[:], []byte{1, 2, 3})
	fmt.Println(m[k], len(m))

	m[k] += 5
	fmt.Println(m[key{"a", [3]byte{1, 2, 3}}], len(m))

	seen := map[[4]byte]bool{}
	var ip [4]byte
	copy(ip[:], []byte{10, 0, 0, 1})
	seen[ip] = true
	fmt.Println(seen[[4]byte{10, 0, 0, 1}], seen[[4]byte{}])
}
`)
}

func TestTemplateCallsMethodsOnStructValues(t *testing.T) {
	runParityTest(t, `package main

import (
	"os"
	"strings"
	"text/template"
)

type Owner struct{ Name string }

type Item struct {
	Name string
	Tags []string
	Cb   func() string
}

func (i Item) Upper() string      { return strings.ToUpper(i.Name) }
func (i Item) Add(a, b int) int   { return a + b + len(i.Name) }
func (i Item) Owner() Owner       { return Owner{"owner-of-" + i.Name} }
func (i *Item) Ptr() string       { return "ptr:" + i.Name }

func main() {
	t := template.Must(template.New("t").Funcs(template.FuncMap{"join": strings.Join}).Parse(
		"{{range $i, $it := .}}{{$i}}. {{$it.Name}} {{$it.Upper}} {{$it.Add 1 2}} {{$it.Owner.Name}}" +
			"{{if $it.Tags}} [{{join $it.Tags \",\"}}]{{else}} -{{end}}\n{{end}}" +
			"{{with index . 0}}{{.Upper}} {{.Owner.Name | printf \"%q\"}}{{end}}\n"))
	items := []Item{{Name: "pen", Tags: []string{"a", "b"}}, {Name: "cup"}}
	if err := t.Execute(os.Stdout, items); err != nil {
		panic(err)
	}

	t2 := template.Must(template.New("p").Parse("{{.Upper}} {{.Ptr}}\n"))
	if err := t2.Execute(os.Stdout, &items[0]); err != nil {
		panic(err)
	}

	t3 := template.Must(template.New("e").Parse("{{.Nope}}"))
	err := t3.Execute(os.Stdout, items[0])
	os.Stdout.WriteString("\n" + err.Error() + "\n")
}
`)
}

func TestCSVWriterToStdout(t *testing.T) {
	runParityTest(t, `package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func main() {
	w := csv.NewWriter(os.Stdout)
	err := w.Write([]string{"x y", "q\"uote", "a,b", "", " lead", "multi\nline"})
	fmt.Println(err)
	w.Flush()
	fmt.Println(w.Error())
	var sb strings.Builder
	w2 := csv.NewWriter(&sb)
	w2.Comma = ';'
	w2.UseCRLF = true
	w2.WriteAll([][]string{{"a", "b;c"}, {"1", "2"}})
	fmt.Printf("%q\n", sb.String())
}
`)
}

func TestRegexpCompileErrorsReadLikeGos(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"regexp"
)

func main() {
	for _, p := range []string{"a(b", "a)", "[a", "*a", "a{3,1}", "[z-a]", "\\", "ok+"} {
		_, err := regexp.Compile(p)
		fmt.Println(p, "->", err)
	}
	defer func() { fmt.Println(recover()) }()
	regexp.MustCompile("(unclosed")
}
`)
}

func TestRegexpNestedRepetitionErrors(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"regexp"
)

func main() {
	// stacked repetition is refused, a single lazy marker is not
	for _, p := range []string{"a**", "x{2}{3}", "a++", "a+*", "a?*", "a*?", "a??", "a+?", "a{2}?", "a*??", "a???", "[*+]+", "\\*+", "(?i", "\\8"} {
		re, err := regexp.Compile(p)
		fmt.Println(p, re != nil, err)
	}
}
`)
}

func TestRegexpRepeatedGroupNames(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"regexp"
)

func main() {
	// Go lets two groups share a name; SubexpIndex answers with the first one
	re := regexp.MustCompile("(?P<n>a)|(?P<n>b)")
	fmt.Println(re.SubexpNames(), re.NumSubexp(), re.SubexpIndex("n"))
	fmt.Println(re.FindStringSubmatch("b"))
	fmt.Printf("%q\n", re.FindAllStringSubmatch("ab", -1))
	fmt.Println(re.ReplaceAllString("ab", "[${n}]"))
}

func init() {
	re := regexp.MustCompile("(?P<k>[a-z]+)=(?P<v>[$0-9]+)|(?P<k>[A-Z]+):(?P<v>x)")
	fmt.Println(re.ReplaceAllString("ab=$5 Q:x", "${k}->${v} ($1,$$)"))
	fmt.Println(re.SubexpNames(), re.SubexpIndex("v"))
}
`)
}

func TestTemplateParseUndefinedFuncAndEOF(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"os"
	"strings"
	"text/template"
)

func main() {
	_, err := template.New("a").Parse("{{join .X \",\"}}")
	fmt.Println(err)
	_, err = template.New("b").Parse("{{upper .X}} {{lower .Y}}")
	fmt.Println(err)
	t, err := template.New("c").Funcs(template.FuncMap{"join": strings.Join}).Parse("{{join .X \",\"}}\n")
	fmt.Println(err)
	t.Execute(os.Stdout, map[string]any{"X": []string{"a", "b"}})
	_, err = template.New("d").Parse("{{if .X}}never closed")
	fmt.Println(err)
	_, err = template.New("e").Parse("{{len .X}} {{printf \"%d\" 3}} {{index .X 0}} {{and 1 2}} {{not 1}} {{html .X}} {{eq 1 1}} {{slice .X 1}} {{print 1}} {{println 2}} {{call .F}} {{urlquery .X}} {{js .X}} {{or 1 2}} {{ne 1 2}} {{lt 1 2}} {{le 1 2}} {{gt 1 2}} {{ge 1 2}}")
	fmt.Println(err)
}
`)
}

func TestGenericInstancesInSwitchAndAssertion(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Box[T any] struct{ v T }

type List[T any] []T

func (b Box[T]) Get() T { return b.v }

func kind(x any) string {
	switch x.(type) {
	case Box[int]:
		return "box int"
	case Box[string]:
		return "box string"
	case *Box[int]:
		return "ptr box int"
	case List[int]:
		return "list int"
	case List[string]:
		return "list string"
	case map[string]int:
		return "map"
	case []int:
		return "slice"
	}
	return "other"
}

func main() {
	fmt.Println(kind(Box[int]{1}), kind(Box[string]{"a"}), kind(&Box[int]{2}), kind(Box[bool]{}))
	fmt.Println(kind(List[int]{1}), kind(List[string]{"x"}), kind(map[string]int{}), kind([]int{1}))
	var a any = Box[string]{"s"}
	_, ok := a.(Box[int])
	fmt.Println(ok)
	b, ok := a.(Box[string])
	fmt.Println(b.Get(), ok)
	var g1, g2 any = Box[int]{0}, Box[float64]{0}
	fmt.Println(g1 == g2, g1 == Box[int]{0})
}
`)
}

func TestGenericInstanceEqualityAndMapKeys(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type T[P any] struct{ v P }

type Pair[K comparable, V any] struct {
	k K
	v V
}

func main() {
	var a, b any = T[int]{}, T[string]{}
	fmt.Println(a == b)
	var c, d any = T[int]{1}, T[int]{1}
	fmt.Println(c == d)
	var e, f any = Pair[string, int]{"a", 1}, Pair[string, int]{"a", 1}
	fmt.Println(e == f)
	var g, h any = Pair[string, int]{"a", 1}, Pair[string, float64]{"a", 1}
	fmt.Println(g == h)
	m := map[any]int{}
	m[T[int]{}] = 1
	m[T[string]{}] = 2
	fmt.Println(len(m))
	fmt.Printf("%T %T\n", a, b)
	switch a.(type) {
	case T[string]:
		fmt.Println("string")
	case T[int]:
		fmt.Println("int")
	}
}
`)
}

func TestSlicesRepeatJoinsCopies(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println(slices.Repeat([]int{1, 2}, 3), len(slices.Repeat([]string{"a"}, 0)))
	fmt.Println(slices.Repeat([]byte("ab"), 2), slices.Repeat([][]int{{1}, {2}}, 2))
	r := slices.Repeat([]int{7}, 2)
	fmt.Println(len(r), cap(r) >= 2)
	defer func() { fmt.Println("recovered:", recover()) }()
	slices.Repeat([]int{1}, -1)
}
`)
}

func TestSlicesChunkIsASequence(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"slices"
)

func main() {
	src := []int{1, 2, 3, 4, 5}
	for c := range slices.Chunk(src, 2) {
		fmt.Print(c, len(c), cap(c), " ")
	}
	fmt.Println()
	// appending to a piece must not run into its neighbour
	for c := range slices.Chunk(src, 2) {
		c = append(c, 99)
		_ = c
		break
	}
	fmt.Println(src)
	fmt.Println(slices.Collect(slices.Chunk([]string{}, 3)) == nil, len(slices.Collect(slices.Chunk(src, 10))))
	fmt.Println(slices.Collect(slices.Chunk(src, 5)))
	defer func() { fmt.Println("recovered:", recover()) }()
	slices.Chunk(src, 0)
}
`)
}

func TestDurationUnitsRoundLikeGo(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"time"
)

func main() {
	d := 90*time.Minute + 30*time.Second + 5*time.Millisecond
	fmt.Println(d.Hours(), d.Minutes(), d.Seconds())
	for _, d := range []time.Duration{1, 7, 999999999, time.Hour + 1, -d - 3, 100*time.Hour + 7, 1<<63 - 1, -1 << 63, 1234567890123} {
		fmt.Println(d.Seconds(), d.Minutes(), d.Hours())
	}
	var total time.Duration
	for i := 0; i < 10; i++ {
		total += 333 * time.Millisecond
	}
	fmt.Println(total.Seconds(), time.Duration(1.5*float64(time.Second)).Seconds())
}
`)
}

func TestPercentTOnComplexValues(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	var a any = complex64(1)
	b := 2i
	var c complex64 = 3
	fmt.Printf("%T|%T|%T|%T\n", a, b, c, []complex64{1})
	fmt.Printf("%T %v\n", 2i, 2i)
	// the other verbs still print the parts
	fmt.Printf("%v %.1f %8.2e|\n", c, c, b)
}
`)
}

func TestGenericStructConversionKeepsTypeArgs(t *testing.T) {
	runParityTest(t, `// adapted from the go repository test typeparam/absdiff2



// absdiff example in which an Abs method is attached to a generic type, which is a
// structure with a single field that may be a list of possible basic types.

package main

import (
	"fmt"
	"math"
)

type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~complex64 | ~complex128
}

// numericAbs matches a struct containing a numeric type that has an Abs method.
type numericAbs[T Numeric] interface {
	~struct{ Value_ T }
	Abs() T
	Value() T
}

// absDifference computes the absolute value of the difference of
// a and b, where the absolute value is determined by the Abs method.
func absDifference[T Numeric, U numericAbs[T]](a, b U) T {
	d := a.Value() - b.Value()
	dt := U{Value_: d}
	return dt.Abs()
}

// orderedNumeric matches numeric types that support the < operator.
type orderedNumeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Complex matches the two complex types, which do not have a < operator.
type Complex interface {
	~complex64 | ~complex128
}

// orderedAbs is a helper type that defines an Abs method for
// a struct containing an ordered numeric type.
type orderedAbs[T orderedNumeric] struct {
	Value_ T
}

func (a orderedAbs[T]) Abs() T {
	if a.Value_ < 0 {
		return -a.Value_
	}
	return a.Value_
}

// Field accesses through type parameters are disabled
// until we have a more thorough understanding of the
// implications on the spec. See issue #51576.
// Use accessor method instead.

func (a orderedAbs[T]) Value() T {
	return a.Value_
}

// complexAbs is a helper type that defines an Abs method for
// a struct containing a complex type.
type complexAbs[T Complex] struct {
	Value_ T
}

func realimag(x any) (re, im float64) {
	switch z := x.(type) {
	case complex64:
		re = float64(real(z))
		im = float64(imag(z))
	case complex128:
		re = real(z)
		im = imag(z)
	default:
		panic("unknown complex type")
	}
	return
}

func (a complexAbs[T]) Abs() T {
	// TODO use direct conversion instead of realimag once #50937 is fixed
	r, i := realimag(a.Value_)
	// r := float64(real(a.Value))
	// i := float64(imag(a.Value))
	d := math.Sqrt(r*r + i*i)
	return T(complex(d, 0))
}

func (a complexAbs[T]) Value() T {
	return a.Value_
}

// OrderedAbsDifference returns the absolute value of the difference
// between a and b, where a and b are of an ordered type.
func OrderedAbsDifference[T orderedNumeric](a, b T) T {
	return absDifference(orderedAbs[T]{a}, orderedAbs[T]{b})
}

// ComplexAbsDifference returns the absolute value of the difference
// between a and b, where a and b are of a complex type.
func ComplexAbsDifference[T Complex](a, b T) T {
	return absDifference(complexAbs[T]{a}, complexAbs[T]{b})
}

func main() {
	if got, want := OrderedAbsDifference(1.0, -2.0), 3.0; got != want {
		panic(fmt.Sprintf("got = %v, want = %v", got, want))
	}
	if got, want := OrderedAbsDifference(-1.0, 2.0), 3.0; got != want {
		panic(fmt.Sprintf("got = %v, want = %v", got, want))
	}
	if got, want := OrderedAbsDifference(-20, 15), 35; got != want {
		panic(fmt.Sprintf("got = %v, want = %v", got, want))
	}

	if got, want := ComplexAbsDifference(5.0+2.0i, 2.0-2.0i), 5+0i; got != want {
		panic(fmt.Sprintf("got = %v, want = %v", got, want))
	}
	if got, want := ComplexAbsDifference(2.0-2.0i, 5.0+2.0i), 5+0i; got != want {
		panic(fmt.Sprintf("got = %v, want = %v", got, want))
	}
}
`)
}

func TestAnonymousStructLiteralWithCalls(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func next(n int) int { return n + 1 }

type Pt struct{ X, Y int }

func (p Pt) Sum() int { return p.X + p.Y }

func gen[T ~int](v T) any {
	// a call inside an anonymous struct literal, in a generic function
	s := struct {
		A T
		B int
	}{v, next(2)}
	return s
}

func main() {
	p := struct {
		N int
		S string
	}{next(1), fmt.Sprint("x", next(2))}
	fmt.Println(p, p.N)
	fmt.Println(gen(5))
	ch := make(chan int, 1)
	ch <- 7
	q := struct{ V int }{<-ch}
	fmt.Printf("%+v %v\n", q, Pt{1, next(1)}.Sum())
}
`)
}

func TestPercentTOfTypeParamValue(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Box[T any] struct{ V T }

func (b Box[T]) Type() string { return fmt.Sprintf("%T", b.V) }

func Show[T any](v T) string { return fmt.Sprintf("%T|%v", v, v) }

func main() {
	fmt.Println(Box[int]{1}.Type(), Box[string]{"s"}.Type(), Box[[]float64]{}.Type(), Box[*int]{}.Type())
	fmt.Println(Show(1), Show("a"), Show(2.5), Show([]int{1}), Show(Box[bool]{true}))
}
`)
}

func TestStructConversionBecomesNamedType(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Num interface{ ~int | ~float64 | ~complex128 }

type Abs[T Num] struct{ V T }

func (a Abs[T]) Kind() string { return fmt.Sprintf("%T", a.V) }

type Valuer[T any] interface{ Value() T }

func (a Abs[T]) Value() T { return a.V }

// the struct is built by converting an anonymous struct, which is where the
// type arguments used to be lost
func rebuild[T Num, A interface {
	~struct{ V T }
	Kind() string
}](a Valuer[T]) string {
	v := a.Value()
	d := A(struct{ V T }{v})
	return d.Kind()
}

func main() {
	fmt.Println(rebuild[int, Abs[int]](Abs[int]{1}))
	fmt.Println(rebuild[float64, Abs[float64]](Abs[float64]{1.5}))
	fmt.Println(rebuild[complex128, Abs[complex128]](Abs[complex128]{2i}))
}
`)
}

func TestComparableTypeParamEquality(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math"
)

type P struct{ X, Y int }

func eq[T comparable](a, b T) bool  { return a == b }
func ne[T comparable](a, b T) bool  { return a != b }
func idx[T comparable](xs []T, v T) int {
	for i, x := range xs {
		if x == v {
			return i
		}
	}
	return -1
}

func main() {
	fmt.Println(eq(1, 1), eq("a", "b"), eq(math.NaN(), math.NaN()), eq(0.0, math.Copysign(0, -1)))
	fmt.Println(eq(P{1, 2}, P{1, 2}), ne(P{1, 2}, P{1, 3}), eq([2]int{1, 2}, [2]int{1, 2}))
	fmt.Println(idx([]P{{1, 1}, {2, 2}}, P{2, 2}), idx([]string{"a"}, "b"), idx([]any{1, "x"}, any("x")))
	var e1, e2 error
	fmt.Println(eq(e1, e2), eq(&P{}, &P{}), eq(true, true))
}
`)
}

func TestComparableTypeParamLocalStruct(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func f[T comparable](t, u T) bool { return t == u }
func g[T comparable](t T, i any) bool { return t == i }
func k[T comparable](t T, i any) bool { return struct{ a, b T }{t, t} == i }

func main() {
	type S struct{ a, b float64 }
	fmt.Println(f(S{3, 5}, S{3, 5}), f(S{3, 5}, S{4, 6}))
	fmt.Println(g(S{3, 5}, S{3, 5}), g(S{3, 5}, S{4, 6}))
	fmt.Println(k(3, struct{ a, b int }{3, 3}), k(3, struct{ a, b int }{3, 4}))
}
`)
}

func TestValueSwitchOnNonErrorInterface(t *testing.T) {
	runParityTest(t, `package main

import (
	"errors"
	"fmt"
	"io"
)

type Namer interface{ Name() string }
type N string

func (n N) Name() string { return string(n) }

type Pt struct{ X int }

func (p *Pt) Name() string { return "pt" }

var ErrA = errors.New("a")

func main() {
	var v Namer = N("x")
	switch v {
	case Namer(N("y")):
		fmt.Println("y")
	case Namer(N("x")):
		fmt.Println("x by value")
	}
	p := &Pt{}
	var q Namer = p
	switch q {
	case Namer(&Pt{}):
		fmt.Println("wrong, other pointer")
	case Namer(p):
		fmt.Println("same pointer")
	}
	for _, err := range []error{io.EOF, ErrA, fmt.Errorf("w: %w", ErrA)} {
		switch err {
		case io.EOF:
			fmt.Println("eof")
		case ErrA:
			fmt.Println("a")
		default:
			fmt.Println("other")
		}
	}
}
`)
}

func TestMultiValueCallThroughFuncValue(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func two[T any](x T) (T, T) { return x, x }
func pair(a, b int) string  { return fmt.Sprint(a, b) }
func pairs(a, b int) (int, int) { return a, b }

func main() {
	f := two[int]
	fmt.Println(pair(f(7)))
	g := func() (int, int) { return 1, 2 }
	fmt.Println(pair(g()))
	h := pairs
	fmt.Println(pair(h(3, 4)))
	fmt.Println(f(5))
	var fs = map[string]func(int) (int, int){"a": pairs2}
	fmt.Println(pair(fs["a"](9)))
}

func pairs2(a int) (int, int) { return a, a + 1 }

type Box struct{ f func() (string, int) }

func show(s string, n int) string { return fmt.Sprint(s, "#", n) }

func (b Box) pair() (string, int) { return "m", 2 }

func init() {
	b := Box{f: func() (string, int) { return "field", 1 }}
	fmt.Println(show(b.f()))
	mv := b.pair
	fmt.Println(show(mv()))
	mk := func() func() (string, int) { return b.pair }
	fmt.Println(show(mk()()))
	var iface interface{ pair() (string, int) } = b
	fmt.Println(show(iface.pair()))
}
`)
}

func TestRangeOverArrayValueWalksACopy(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type V struct{ A int }

func main() {
	arr := [3]V{{1}, {2}, {3}}
	for i, v := range arr {
		arr[2].A = 500
		v.A++
		fmt.Print(i, " ", v.A, " ")
	}
	fmt.Println(arr[2].A)
	n := [3]int{1, 2, 3}
	for i, x := range n {
		n[2] = 9
		fmt.Print(i, x, " ")
	}
	fmt.Println()
	m := [2][2]int{{1, 2}, {3, 4}}
	for _, row := range m {
		m[1][0] = 77
		fmt.Print(row, " ")
	}
	fmt.Println()
}
`)
}

func TestSeededExpFloat64NeverEmpty(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"math/rand"
)

func main() {
	r := rand.New(rand.NewSource(7))
	sum := 0.0
	bad := 0
	for i := 0; i < 200000; i++ {
		v := r.ExpFloat64()
		if v != v || v < 0 {
			bad++
		}
		sum += v
	}
	fmt.Printf("%d %.6f\n", bad, sum)
}
`)
}

func TestFprintOnNamedWriters(t *testing.T) {
	runParityTest(t, `package main

import (
	"bufio"
	"fmt"
	"strings"
)

type ByteCounter int

func (c *ByteCounter) Write(p []byte) (int, error) {
	*c += ByteCounter(len(p))
	return len(p), nil
}

type Lines []string

func (l *Lines) Write(p []byte) (int, error) {
	*l = append(*l, strings.TrimSpace(string(p)))
	return len(p), nil
}

type Bag map[string]int

func (b Bag) Write(p []byte) (int, error) {
	b[string(p)]++
	return len(p), nil
}

func main() {
	var c ByteCounter
	c.Write([]byte("hello"))
	fmt.Println(c)
	c = 0
	var name = "Dolly"
	fmt.Fprintf(&c, "hello, %s", name)
	fmt.Println(c)
	var l Lines
	fmt.Fprintln(&l, "a")
	fmt.Fprintln(&l, "b")
	fmt.Println(l, len(l))
	b := Bag{}
	fmt.Fprint(b, "x")
	fmt.Fprint(b, "x")
	fmt.Println(b)
	var c2 ByteCounter
	w := bufio.NewWriter(&c2)
	w.WriteString("abcdef")
	w.Flush()
	fmt.Println(c2)
}
`)
}

func TestUnstableSortsOrderTiesLikeGo(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"slices"
	"sort"
)

type P struct{ K, ID int }

type byK []P

func (s byK) Len() int           { return len(s) }
func (s byK) Less(i, j int) bool { return s[i].K < s[j].K }
func (s byK) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

func gen(n, mod, mode int) []P {
	out := make([]P, n)
	seed := uint32(12345 + n*7 + mod)
	for i := range out {
		seed = seed*1664525 + 1013904223
		k := int(seed>>8) % mod
		switch mode {
		case 1:
			k = i / 3
		case 2:
			k = (n - i) / 2
		}
		out[i] = P{k, i}
	}
	return out
}

func sum(ps []P) string {
	h := uint32(2166136261)
	for _, p := range ps {
		h = (h ^ uint32(p.ID)) * 16777619
	}
	return fmt.Sprint(h)
}

func main() {
	for _, n := range []int{5, 13, 50, 51, 120, 500, 1000} {
		for _, mod := range []int{2, 7, 100} {
			for mode := 0; mode < 3; mode++ {
				a := gen(n, mod, mode)
				sort.Sort(byK(a))
				b := gen(n, mod, mode)
				sort.Slice(b, func(i, j int) bool { return b[i].K < b[j].K })
				c := gen(n, mod, mode)
				slices.SortFunc(c, func(x, y P) int { return x.K - y.K })
				d := gen(n, mod, mode)
				sort.Stable(byK(d))
				e := gen(n, mod, mode)
				sort.SliceStable(e, func(i, j int) bool { return e[i].K < e[j].K })
				fmt.Println(n, mod, mode, sum(a), sum(b), sum(c), sum(d), sum(e), slices.Equal(d, e))
			}
		}
	}
}
`)
}

func TestUnreadTimersDoNotKeepTheSchedulerSpinning(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	select {
	case <-time.After(5 * time.Millisecond):
		fmt.Println("first")
	case <-time.After(50 * time.Millisecond):
		fmt.Println("second")
	}
	tk := time.NewTicker(2 * time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	fmt.Println(len(tk.C))
	tk.Stop()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(20 * time.Millisecond)
		fmt.Println("worker done")
	}()
	wg.Wait()
	stale := time.After(time.Millisecond)
	time.Sleep(10 * time.Millisecond)
	fmt.Println(len(stale))
}
`)
}

func TestForHeaderDeclaresShadowingResultsFromACall(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type It struct{ i int }

func (t *It) Next() (int, bool) { t.i++; return t.i, t.i < 4 }

func main() {
	v, ok := 5, true
	_, _ = v, ok
	it := &It{}
	for v, ok := it.Next(); ok; v, ok = it.Next() {
		fmt.Println(v)
	}
	fmt.Println(v, ok)
}
`)
}

func TestNewTakesAnExpressionAsWellAsAType(t *testing.T) {
	skipBeforeGo(t, 26)

	got := runCompiledProgramJS(t, `package main

import "fmt"

type P struct{ A, B int }

func main() {
	p := new(123)
	x := 42
	q := new(x)
	x = 7
	arr := [2]int{1, 2}
	r := new(arr)
	arr[0] = 9
	s := P{1, 2}
	u := new(s)
	s.A = 8
	str := new("hi")
	fmt.Println(*p, *q, *r, *u, *str)
}
`)
	if got != "123 42 [1 2] {1 2} hi\n" {
		t.Fatalf("got %q", got)
	}
}

func TestLengthOfArrayBehindNilPointerIsNotRead(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

var nilp *[4]int

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover() != nil) }()
	f()
}

func main() {
	try("len var", func() { _ = len(*nilp) })
	try("len ptr", func() { _ = len(nilp) })
	try("range idx", func() {
		for i := range *nilp {
			fmt.Print(i)
		}
	})
	try("range paren", func() {
		for i := range (*nilp) {
			fmt.Print(i)
		}
	})
	try("range value", func() {
		for _, v := range *nilp {
			_ = v
		}
	})
}
`)
}

func TestFloatSpelledIntegerConstantsOfWideTypes(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	var x uint64 = 10000000000000000
	switch x {
	case 1e16:
		fmt.Println("hit16")
	}
	var y uint64 = 1e19
	switch y {
	case 1e19:
		fmt.Println("hit19")
	}
	fmt.Println(x == 1e16, y == 1e19, y, uint64(1e19)+1)
	var z int64 = 9007199254740993
	switch z {
	case 9007199254740993:
		fmt.Println("hit z")
	}
}
`)
}

func TestSliceBoundsPanicNamesTheHighBoundFirst(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func main() {
	s := []int{1, 2, 3}
	str := "héllo"
	a := [4]int{}
	lo, hi, mx := -5, -1, 9
	try("s neg hi", func() { _ = s[lo:hi] })
	try("s crossed", func() { one := 1; _ = s[2:one] })
	try("s hi big", func() { _ = s[1:mx] })
	try("str neg", func() { _ = str[lo:hi] })
	try("str hi big", func() { _ = str[1:mx] })
	try("arr", func() { _ = a[lo:2] })
	try("arr max", func() { _ = a[0:2:mx] })
	try("arr hi>max", func() { two, three := 2, 3; _ = s[0:three:two] })
	try("s3 neg", func() { _ = s[1:hi:3] })
}
`)
}

func TestReceiverNamedThisOnANamedNumber(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type P int

func (this *P) F(x int) P { return *this + P(x) }

type S struct{ n int }

func (this S) G() int { return this.n }
func (this *S) H(k int) { this.n += k }

func main() {
	p := P(3)
	fmt.Println((*P).F(&p, 4), p.F(1))
	s := &S{1}
	f := (*S).H
	f(s, 5)
	g := S.G
	fmt.Println(g(*s), s.G())
	h := s.H
	h(2)
	fmt.Println(s.n)
	var e interface{ G() int } = *s
	fmt.Println(e.G())
}
`)
}

func TestJavaScriptWordsAsGoNames(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type class struct{ this, new, delete, typeof, in, of, let, yield, await, arguments, eval, with, void, null, undefined, constructor, prototype, length, name int }

func (this class) function(var_ int) int { return this.this + var_ }
func (new *class) Set(typeof int)          { new.new = typeof; new.length++ }

type Kind int

func (this Kind) String() string { return fmt.Sprint("K", int(this)) }
func (delete *Kind) Inc()        { *delete++ }

var enum, interface_, export, extends, super, static, implements, package_, private, protected, public = 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11

func f(this, new, delete, typeof, in, of, let, yield, await, arguments, eval, with, void, null, undefined int) int {
	return this + new + delete + typeof + in + of + let + yield + await + arguments + eval + with + void + null + undefined
}

func main() {
	var this, arguments, eval, let, yield, await = 1, 2, 3, 4, 5, 6
	var c class
	c.Set(9)
	c.in, c.of, c.prototype, c.constructor, c.name = 1, 2, 3, 4, 5
	fmt.Println(this+arguments+eval+let+yield+await, c, c.function(1), c.length)
	fmt.Println(f(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15))
	fmt.Println(enum + interface_ + export + extends + super + static + implements + package_ + private + protected + public)
	var k Kind = 2
	k.Inc()
	fmt.Println(k, []Kind{1, 2})
	m := map[string]int{"constructor": 1, "__proto__": 2, "toString": 3, "hasOwnProperty": 4}
	fmt.Println(m["constructor"], m["__proto__"], m["toString"], m["hasOwnProperty"], len(m), m["valueOf"])
	for k, v := range m {
		_, _ = k, v
	}
	type Object struct{ Array, String, Number, Map, Set, Promise, Symbol, Proxy int }
	o := Object{1, 2, 3, 4, 5, 6, 7, 8}
	fmt.Printf("%+v\n", o)
	var Array = []int{1}
	var Math = 3
	var Date, JSON, console, process, require, module, exports, globalThis, window = 1, 2, 3, 4, 5, 6, 7, 8, 9
	fmt.Println(Array, Math, Date+JSON+console+process+require+module+exports+globalThis+window)
}
`)
}

func TestBlankTargetsBesideElementsAndLiterals(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func main() {
	m := map[int][]int{}
	x := 5
	m[0], _ = append(m[0], 0), x
	var a, b int
	a, _ = 1, 2
	_, b = 3, 4
	n := map[string]int{}
	n["a"], _ = 7, x
	_, n["b"] = x, 8
	fmt.Println(m, a, b, n)
}
`)
}

func TestSeveralBlankNamedResults(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func h() (_ bool, _ int) { return true, 4 }
func k() (_ int, b string, _ error) {
	b = "x"
	return
}
func m() (a int, _ int) {
	a = 3
	return
}

func main() {
	fmt.Println(h())
	fmt.Println(k())
	fmt.Println(m())
}
`)
}

func TestAtomicTypesAndOrMethods(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var a atomic.Uint64
	a.Store(0xf0)
	fmt.Println(a.Or(0x0f), a.Load(), a.And(0x3c), a.Load())
	var b atomic.Int32
	b.Store(-1)
	fmt.Println(b.And(0xff), b.Load(), b.Or(-256), b.Load())
	var c atomic.Uint32
	c.Store(5)
	fmt.Println(c.Or(2), c.And(6), c.Load())
	var d atomic.Int64
	d.Store(12)
	fmt.Println(d.And(10), d.Or(1), d.Load())
	var x uint32 = 12
	fmt.Println(atomic.AndUint32(&x, 10), atomic.OrUint32(&x, 1), x)
}
`)
}

func TestMapCompoundAssignWithFunctionLiteralOnTheRight(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

func f() int { return 3 }

type S struct{ a [2]int }

func main() {
	m := map[string]int{}
	m["a"] += f()
	m["a"] += func() int { return 4 }()
	s := []int{1}
	s[0] += f()
	p := &s[0]
	*p += func() int { return 5 }()
	n := map[string][]int{"k": {1}}
	n["k"][0] += f()
	var st S
	st.a[1] += f()
	var i8 map[int]int8 = map[int]int8{}
	i8[1] += int8(f())
	str := map[int]string{}
	str[1] += fmt.Sprint(f())
	cnt := map[string]int{}
	cnt["z"]++
	fmt.Println(m, s, n, st, i8, str, cnt)
}

func init() {
	one := map[int]int{0: 1}
	two := map[int]int{0: 2}
	x := one
	x[0] += func() int {
		x = two
		return 10
	}()
	fmt.Println(one, two)
}
`)
}

func TestCondAndLockersOnSyncMutexes(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	var cond sync.Cond
	cond.L = &mu
	ready := false
	go func() {
		mu.Lock()
		for !ready {
			cond.Wait()
		}
		fmt.Println("woke")
		mu.Unlock()
	}()
	time.Sleep(5 * time.Millisecond)
	mu.Lock()
	ready = true
	mu.Unlock()
	cond.Broadcast()
	time.Sleep(5 * time.Millisecond)

	c2 := sync.NewCond(&sync.Mutex{})
	n := 0
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c2.L.Lock()
			for n == 0 {
				c2.Wait()
			}
			n++
			c2.L.Unlock()
		}()
	}
	time.Sleep(time.Millisecond)
	c2.L.Lock()
	n = 1
	c2.L.Unlock()
	c2.Broadcast()
	wg.Wait()
	fmt.Println(n)
	var l sync.Locker = &mu
	l.Lock()
	l.Unlock()
	var rw sync.RWMutex
	rl := rw.RLocker()
	rl.Lock()
	rl.Unlock()
	fmt.Println(mu.TryLock(), mu.TryLock())
}
`)
}

func TestFuncTypeAssertionIgnoresParameterNames(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type Op func(a, b int) int

func main() {
	var x any = func(i, j int) bool { return i < j }
	f, ok := x.(func(int, int) bool)
	fmt.Println(ok, f != nil && f(1, 2))
	g, ok := x.(func(a, b int) bool)
	fmt.Println(ok, g != nil && g(2, 1))
	var y any = Op(func(p, q int) int { return p + q })
	_, ok = y.(func(int, int) int)
	fmt.Println(ok)
	_, ok = y.(Op)
	fmt.Println(ok)
	var h any = func(s string, rest ...int) (n int, err error) { return }
	_, ok = h.(func(string, ...int) (int, error))
	fmt.Println(ok)
	switch h.(type) {
	case func(string) int:
		fmt.Println("wrong")
	case func(string, ...int) (int, error):
		fmt.Println("right")
	}
	fmt.Printf("%T %T\n", x, h)
}
`)
}

func TestIoutilFunctions(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"strings"
)

func main() {
	d, err := ioutil.TempDir("", "g2j")
	fmt.Println(err)
	defer os.RemoveAll(d)
	err = ioutil.WriteFile(d+"/a.txt", []byte("hello\nworld"), 0644)
	b, err2 := ioutil.ReadFile(d + "/a.txt")
	fmt.Println(err, err2, string(b))
	fis, err := ioutil.ReadDir(d)
	for _, fi := range fis {
		fmt.Println(fi.Name(), fi.Size(), fi.IsDir(), fi.Mode())
	}
	all, _ := ioutil.ReadAll(strings.NewReader("abc"))
	fmt.Println(string(all))
	n, _ := io.Copy(ioutil.Discard, strings.NewReader("xyz"))
	fmt.Println(n)
	rc := ioutil.NopCloser(strings.NewReader("q"))
	fmt.Println(rc.Close())
	f, _ := ioutil.TempFile(d, "x*.txt")
	f.WriteString("hi")
	f.Close()
	_, err = ioutil.ReadFile(d + "/nope")
	fmt.Println(err != nil, os.IsNotExist(err))
}
`)
}

func TestNetTCPEchoParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
)

func echoUpper(c net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	defer c.Close()
	sc := bufio.NewScanner(c)
	for sc.Scan() {
		fmt.Fprintln(c, strings.ToUpper(sc.Text()))
	}
}

func raw(c net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	defer c.Close()
	io.Copy(c, c)
}

func main() {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println(err)
		return
	}
	var wg sync.WaitGroup
	go func() {
		for i := 0; i < 2; i++ {
			c, err := l.Accept()
			if err != nil {
				return
			}
			wg.Add(1)
			if i == 0 {
				go echoUpper(c, &wg)
			} else {
				go raw(c, &wg)
			}
		}
	}()

	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		fmt.Println(err)
		return
	}
	r := bufio.NewReader(c)
	for _, w := range []string{"one", "two", "three"} {
		fmt.Fprintf(c, "%s\n", w)
		line, err := r.ReadString('\n')
		fmt.Printf("%q %v\n", line, err)
	}
	c.Close()

	c2, _ := net.Dial("tcp", l.Addr().String())
	c2.Write([]byte("raw bytes"))
	buf := make([]byte, 9)
	n, err := io.ReadFull(c2, buf)
	fmt.Println(n, err, string(buf))
	c2.Close()
	wg.Wait()

	_, err = c2.Write([]byte("x"))
	fmt.Println(err != nil)
	l.Close()
	_, err = net.Dial("tcp", "127.0.0.1:1")
	fmt.Println(err != nil)

	h, p, err := net.SplitHostPort("[::1]:8080")
	fmt.Println(h, p, err, net.JoinHostPort("a", "9"))
}
`)
}

func TestNetTCPTypedConnections(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"net"
)

func main() {
	la, err := net.ResolveTCPAddr("tcp", "127.0.0.1:0")
	fmt.Println(la, err)
	l, err := net.ListenTCP("tcp", la)
	if err != nil {
		fmt.Println(err)
		return
	}
	go func() {
		c, _ := l.Accept()
		tc := c.(*net.TCPConn)
		tc.SetNoDelay(true)
		tc.Write([]byte("hi"))
		tc.Close()
	}()
	ra, _ := net.ResolveTCPAddr("tcp", l.Addr().String())
	c, err := net.DialTCP("tcp", nil, ra)
	if err != nil {
		fmt.Println(err)
		return
	}
	b := make([]byte, 8)
	n, err := c.Read(b)
	fmt.Println(n, err, string(b[:n]))
	n, err = c.Read(b)
	fmt.Println(n, err)
	c.Close()
	l.Close()
}
`)
}

func TestNetReadDeadline(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	go func() {
		c, _ := l.Accept()
		time.Sleep(300 * time.Millisecond)
		c.Write([]byte("late"))
		c.Close()
	}()
	c, _ := net.Dial("tcp", l.Addr().String())
	c.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	b := make([]byte, 8)
	n, err := c.Read(b)
	ne, ok := err.(net.Error)
	fmt.Println(n, ok && ne.Timeout())
	c.SetReadDeadline(time.Time{})
	n, err = c.Read(b)
	fmt.Println(n, err, string(b[:n]))
}`)
}

func TestMapWithChannelKeys(t *testing.T) {
	runParityTest(t, `package main

import "fmt"

type client chan<- string

func main() {
	a := make(chan string, 1)
	b := make(chan string, 1)
	m := map[client]bool{}
	m[a] = true
	m[b] = true
	fmt.Println(len(m), m[a], m[b])
	delete(m, a)
	fmt.Println(len(m), m[a], m[b])
	s := map[chan int]string{}
	c := make(chan int)
	s[c] = "x"
	s[make(chan int)] = "y"
	fmt.Println(len(s), s[c])
}
`)
}

func TestNetChatServer(t *testing.T) {
	runParityTest(t, `package main

import (
	"bufio"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
)

type client chan<- string

var (
	entering = make(chan client)
	leaving  = make(chan client)
	messages = make(chan string)
)

func broadcaster() {
	clients := make(map[client]bool)
	for {
		select {
		case msg := <-messages:
			for cli := range clients {
				cli <- msg
			}
		case cli := <-entering:
			clients[cli] = true
		case cli := <-leaving:
			delete(clients, cli)
			close(cli)
		}
	}
}

func handleConn(conn net.Conn, wg *sync.WaitGroup, name string) {
	defer wg.Done()
	ch := make(chan string)
	go clientWriter(conn, ch)
	entering <- ch
	messages <- name + " has arrived"
	input := bufio.NewScanner(conn)
	for input.Scan() {
		messages <- name + ": " + input.Text()
	}
	leaving <- ch
	messages <- name + " has left"
	conn.Close()
}

func clientWriter(conn net.Conn, ch <-chan string) {
	for msg := range ch {
		fmt.Fprintln(conn, msg)
	}
}

func main() {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		panic(err)
	}
	go broadcaster()
	var wg sync.WaitGroup
	go func() {
		n := 0
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			n++
			wg.Add(1)
			go handleConn(conn, &wg, fmt.Sprintf("u%d", n))
		}
	}()
	a, _ := net.Dial("tcp", listener.Addr().String())
	ra := bufio.NewReader(a)
	l1, _ := ra.ReadString('\n')
	fmt.Print(l1)
	b, _ := net.Dial("tcp", listener.Addr().String())
	l2, _ := ra.ReadString('\n')
	fmt.Print(l2)
	fmt.Fprintln(b, "hello all")
	rb := bufio.NewReader(b)
	var got []string
	for i := 0; i < 2; i++ {
		s, _ := rb.ReadString('\n')
		got = append(got, strings.TrimSpace(s))
	}
	sort.Strings(got)
	fmt.Println(got)
	l3, _ := ra.ReadString('\n')
	fmt.Print(l3)
	a.Close()
	b.Close()
	wg.Wait()
	listener.Close()
	fmt.Println("done")
}`)
}

func TestNetcatHalfClose(t *testing.T) {
	runParityTest(t, `package main

import (
	"io"
	"log"
	"net"
	"os"
	"strings"
	"fmt"
)

func mustCopy(dst io.Writer, src io.Reader) {
	if _, err := io.Copy(dst, src); err != nil {
		log.Fatal(err)
	}
}

func main() {
	l, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				for i := 0; i < 3; i++ {
					io.WriteString(c, fmt.Sprintf("tick %d\n", i))
				}
				// echo whatever is sent, uppercased, until the client stops writing
				buf := make([]byte, 64)
				for {
					n, err := c.Read(buf)
					if n > 0 {
						io.WriteString(c, strings.ToUpper(string(buf[:n])))
					}
					if err != nil {
						return
					}
				}
			}(c)
		}
	}()
	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		log.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		mustCopy(os.Stdout, conn)
		fmt.Println("done")
		done <- struct{}{}
	}()
	mustCopy(conn, strings.NewReader("hello\nworld\n"))
	conn.(*net.TCPConn).CloseWrite()
	<-done
	l.Close()
}`)
}

func TestHTTPServeAndGetInProcess(t *testing.T) {
	runParityTest(t, `package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

type counter struct{ n int }

func (c *counter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.n++
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"n": c.n, "method": r.Method})
}

func main() {
	mux := http.NewServeMux()
	mux.Handle("/count", &counter{})
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "%s|%s|%s", r.Method, strings.ToUpper(string(b)), r.Header.Get("X-Test"))
	})
	mux.HandleFunc("/big", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Repeat("x", 100000)))
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println(err)
		return
	}
	srv := &http.Server{Handler: mux}
	go func() {
		err := srv.Serve(l)
		fmt.Println("serve:", err)
	}()
	base := "http://" + l.Addr().String()

	for i := 0; i < 2; i++ {
		resp, err := http.Get(base + "/count")
		if err != nil {
			fmt.Println(err)
			return
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Println(resp.StatusCode, resp.Header.Get("Content-Type"), strings.TrimSpace(string(b)))
	}
	resp, _ := http.Post(base+"/echo", "text/plain", strings.NewReader("hello"))
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.Status, string(b))

	req, _ := http.NewRequest("PUT", base+"/echo", strings.NewReader("abc"))
	req.Header.Set("X-Test", "yes")
	resp, err = http.DefaultClient.Do(req)
	b, _ = io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, string(b), err)

	resp, _ = http.Get(base + "/nope")
	b, _ = io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, strings.TrimSpace(string(b)))

	resp, _ = http.Get(base + "/big")
	b, _ = io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, len(b), resp.ContentLength)

	srv.Close()
	time.Sleep(50 * time.Millisecond)
	_, err = http.Get(base + "/count")
	fmt.Println(err != nil)
}`)
}

func TestHTTPServeSimple(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/hi", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-A", "b")
		fmt.Fprintf(w, "hello %s", r.URL.Query().Get("n"))
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println(err)
		return
	}
	go http.Serve(l, mux)
	resp, err := http.Get("http://" + l.Addr().String() + "/hi?n=bob")
	if err != nil {
		fmt.Println(err)
		return
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println(resp.StatusCode, resp.Header.Get("X-A"), string(b))
}`)
}

func TestIfInitShadowsItsOwnOperand(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"strconv"
)

type node interface{ Len() int }
type wrap struct{ p string }

func (w *wrap) Len() int { return len(w.p) }
func (s1 *wrap) Equal(s2 node) bool {
	if s2, ok := s2.(*wrap); ok {
		return s1.p == s2.p
	}
	return false
}

func f(x any) string {
	if x, ok := x.(string); ok {
		return "s:" + x
	}
	if x, ok := x.(int); ok {
		return fmt.Sprint("i:", x)
	}
	return "?"
}

func g(s string) int {
	if s, err := strconv.Atoi(s); err == nil {
		return s * 2
	}
	return -1
}

func h(m map[string]int, k string) int {
	if k, ok := m[k]; ok {
		return k
	}
	return 0
}

func sw(v any) string {
	switch v, ok := v.(fmt.Stringer); {
	case ok:
		return v.String()
	}
	return "none"
}

func ch(c chan int) int {
	if c, ok := <-c; ok {
		return c
	}
	return -1
}

func main() {
	a := &wrap{"a"}
	fmt.Println(a.Equal(&wrap{"a"}), a.Equal(&wrap{"b"}), f("q"), f(3), f(1.5))
	fmt.Println(g("21"), g("x"), h(map[string]int{"a": 5}, "a"), h(nil, "z"), sw(3))
	c := make(chan int, 1)
	c <- 7
	fmt.Println(ch(c))
	x := 10
	if x, err := strconv.Atoi(strconv.Itoa(x)); err == nil {
		fmt.Println(x + 1)
	}
	fmt.Println(x)
}`)
}

// skipBeforeGo skips a test of something that the Go toolchain running the
// comparison only has from a given release on, since the program could not be
// compiled by the real go to say what it prints.
func skipBeforeGo(t *testing.T, minor int) {
	t.Helper()

	version := strings.TrimPrefix(runtime.Version(), "go1.")
	digits := version

	if cut := strings.IndexFunc(version, func(r rune) bool { return r < '0' || r > '9' }); cut >= 0 {
		digits = version[:cut]
	}

	have, err := strconv.Atoi(digits)
	if err != nil {
		return
	}

	if have < minor {
		t.Skipf("needs go 1.%d, have %s", minor, runtime.Version())
	}
}
