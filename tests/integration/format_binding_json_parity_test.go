package integration_test

import "testing"

func TestFmtAppendFunctions(t *testing.T) {
	source := `package main

import "fmt"

func main() {
	b := []byte("x:")
	b = fmt.Append(b, 42, "hi")
	fmt.Println(string(b))

	b = fmt.Appendf(nil, "%d-%s", 7, "ok")
	fmt.Println(string(b))

	b = fmt.Appendln([]byte("pre:"), 1, 2)
	fmt.Println(string(b))
}
`

	requireGoNodeParity(t, source)
}

func TestScalarGoStringerFormatting(t *testing.T) {
	source := `package main

import "fmt"

type ID int

func (ID) GoString() string { return "ID!" }

func main() {
	fmt.Printf("%#v\n", ID(7))
	fmt.Printf("%v %#v\n", []ID{1, 2}, ID(3))
}
`

	requireGoNodeParity(t, source)
}

func TestNilPointerMethodValues(t *testing.T) {
	source := `package main

import "fmt"

type T struct{ n int }

func (t *T) Get() int {
	if t == nil {
		return 7
	}
	return t.n
}

type I interface{ Get() int }

func main() {
	var p *T
	f := p.Get
	fmt.Println(f())

	var i I = p
	g := i.Get
	fmt.Println(g())

	fmt.Println((*T).Get(nil))
}
`

	requireGoNodeParity(t, source)
}

func TestNamedTypeJSONMarshalers(t *testing.T) {
	source := `package main

import (
	"encoding/json"
	"fmt"
)

type ID int

func (ID) MarshalJSON() ([]byte, error) {
	return []byte("\"id\""), nil
}

type IDs []int

func (IDs) MarshalJSON() ([]byte, error) {
	return []byte("[0]"), nil
}

type Counts map[string]int

func (Counts) MarshalJSON() ([]byte, error) {
	return []byte("{\"one\":1}"), nil
}

func main() {
	b, err := json.Marshal(ID(7))
	fmt.Println(string(b), err)
	b, err = json.Marshal(IDs{1, 2})
	fmt.Println(string(b), err)
	b, err = json.Marshal(Counts{"two": 2})
	fmt.Println(string(b), err)
}
`

	requireGoNodeParity(t, source)
}

func TestTextMarshalerMapKeys(t *testing.T) {
	source := `package main

import (
	"encoding/json"
	"fmt"
)

type Key int

func (k Key) MarshalText() ([]byte, error) {
	return []byte(fmt.Sprintf("k%d", int(k))), nil
}

func main() {
	b, err := json.Marshal(map[Key]int{1: 2})
	fmt.Println(string(b), err)
}
`

	requireGoNodeParity(t, source)
}
