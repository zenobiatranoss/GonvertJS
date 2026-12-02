package optimizations

import "testing"

func TestPipelineEmpty(t *testing.T) {
	p := NewPipeline()
	out, err := p.Apply([]byte("hi"))
	if err != nil || string(out) != "hi" {
		t.Fatalf("%q %v", out, err)
	}
}
