package integration_test

import "testing"

func TestNilNamedMapValueMethodParity(t *testing.T) {
	source := `package main
import "fmt"
type M map[string]int
func (m M) Len() int {
	if m == nil {
		return -1
	}
	return len(m)
}
func (m M) Get(k string) int {
	return m[k]
}
func main() {
	var m M
	fmt.Println(m == nil)
	fmt.Println(m.Len())
	fmt.Println(m.Get("x"))
	m2 := M{"a": 1}
	fmt.Println(m2.Len(), m2.Get("a"))
}
`
	runParityTest(t, source)
}
