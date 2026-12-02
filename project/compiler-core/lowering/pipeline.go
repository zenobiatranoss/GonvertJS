package lowering

import "go/ast"

// Pipeline runs lowering passes in order.
type Pipeline struct {
	passes []Pass
}

// NewPipeline creates a lowering pipeline.
func NewPipeline(passes ...Pass) *Pipeline {
	out := make([]Pass, len(passes))
	copy(out, passes)
	return &Pipeline{passes: out}
}

// Run executes all passes over a file.
func (p *Pipeline) Run(file *ast.File) error {
	for _, pass := range p.passes {
		if err := pass.Run(file); err != nil {
			return err
		}
	}
	return nil
}
