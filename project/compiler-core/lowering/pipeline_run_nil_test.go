package lowering

import "testing"

func TestPipelineRunNilPasses(t *testing.T) {
	p := NewPipeline()
	if err := p.Run(nil); err != nil {
		t.Fatal(err)
	}
}
