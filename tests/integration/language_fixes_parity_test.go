package integration_test

import "testing"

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
