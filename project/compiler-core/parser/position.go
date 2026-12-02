package parser

// Position describes a source position.
type Position struct {
	File   string
	Line   int
	Column int
	Offset int
}
