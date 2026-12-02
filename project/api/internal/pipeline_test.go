package internal

import "testing"

type noopPipeline struct{}

func (noopPipeline) Run() error { return nil }

func TestPipelineInterface(t *testing.T) {
	var p Pipeline = noopPipeline{}
	if err := p.Run(); err != nil {
		t.Fatal(err)
	}
}
