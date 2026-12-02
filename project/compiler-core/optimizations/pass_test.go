package optimizations

import "testing"

type nop struct{}

func (nop) Name() string                    { return "nop" }
func (nop) Apply(in []byte) ([]byte, error) { return in, nil }
func TestPass(t *testing.T) {
	var p Pass = nop{}
	if p.Name() != "nop" {
		t.Fatal(p.Name())
	}
}
