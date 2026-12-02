package codegen

// Output is a generated JavaScript artifact.
type Output struct {
	Path      string
	Content   []byte
	SourceMap []byte
}
