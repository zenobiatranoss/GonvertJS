package optimizations

// Names returns pass names in pipeline order.
func (p *Pipeline) Names() []string {
	out := make([]string, 0, len(p.passes))
	for _, pass := range p.passes {
		out = append(out, pass.Name())
	}
	return out
}
