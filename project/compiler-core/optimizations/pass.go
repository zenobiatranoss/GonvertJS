package optimizations

// Pass applies an optimization to generated code.
type Pass interface {
	Name() string
	Apply(input []byte) ([]byte, error)
}
