package optimizations

import "testing"

type simpleNP struct{}

func (simpleNP) Name() string                   { return "np" }
func (simpleNP) Apply(b []byte) ([]byte, error) { return b, nil }
func TestPassName(t *testing.T) {
	var p Pass = simpleNP{}
	if p.Name() != "np" {
		t.Fatal(p.Name())
	}
}
