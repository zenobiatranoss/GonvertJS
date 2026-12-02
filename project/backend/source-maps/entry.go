package sourcemaps

// Entry maps a generated position to a source position.
type Entry struct {
	GeneratedLine   int
	GeneratedColumn int
	SourceFile      string
	SourceLine      int
	SourceColumn    int
	Name            string
}
