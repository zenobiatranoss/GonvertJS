package optimizations

import "testing"

type noopOpt struct{}

func (noopOpt) Name() string                    { return "noop" }
func (noopOpt) Apply(in []byte) ([]byte, error) { return in, nil }

func TestPipeline(t *testing.T) {
	p := NewPipeline(noopOpt{})
	out, err := p.Apply([]byte("x"))
	if err != nil || string(out) != "x" {
		t.Fatalf("unexpected: %q %v", out, err)
	}
}
