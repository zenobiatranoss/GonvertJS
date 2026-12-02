package optimizations

import "testing"

type np struct{}

func (np) Name() string                   { return "np" }
func (np) Apply(b []byte) ([]byte, error) { return b, nil }
func TestPassName(t *testing.T) {
	var p Pass = np{}
	if p.Name() != "np" {
		t.Fatal(p.Name())
	}
}
