package shims

import "testing"

type ld struct{}

func (ld) Load() ([]Shim, error) { return []Shim{{Package: "fmt"}}, nil }
func TestLoader(t *testing.T) {
	var l Loader = ld{}
	s, err := l.Load()
	if err != nil || len(s) != 1 {
		t.Fatalf("%#v %v", s, err)
	}
}
