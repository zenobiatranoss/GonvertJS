package optimizations

// Pipeline runs optimization passes in order.
type Pipeline struct {
	passes []Pass
}

// NewPipeline creates an optimization pipeline.
func NewPipeline(passes ...Pass) *Pipeline {
	out := make([]Pass, len(passes))
	copy(out, passes)
	return &Pipeline{passes: out}
}

// Apply runs all optimization passes.
func (p *Pipeline) Apply(input []byte) ([]byte, error) {
	out := input
	for _, pass := range p.passes {
		next, err := pass.Apply(out)
		if err != nil {
			return nil, err
		}
		out = next
	}
	return out, nil
}
