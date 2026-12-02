package parser

// SourceFile represents a Go source file provided to the parser.
type SourceFile struct {
	Path    string
	Content []byte
}
