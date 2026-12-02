package optimizations

import "testing"

func TestPipelineApplyEmpty(t *testing.T) {
	p := NewPipeline()
	out, err := p.Apply(nil)
	if err != nil || out != nil {
		t.Fatalf("%#v %v", out, err)
	}
}
