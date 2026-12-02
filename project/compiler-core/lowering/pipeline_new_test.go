package lowering

import "testing"

func TestNewPipeline(t *testing.T) {
	if NewPipeline() == nil {
		t.Fatal("nil")
	}
}
