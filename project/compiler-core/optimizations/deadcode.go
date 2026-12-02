package optimizations

// DeadCodePass is a placeholder dead-code optimization pass.
type DeadCodePass struct{}

// Name returns the pass name.
func (DeadCodePass) Name() string { return "dead-code" }

// Apply returns input unchanged as a safe placeholder.
func (DeadCodePass) Apply(input []byte) ([]byte, error) { return input, nil }
