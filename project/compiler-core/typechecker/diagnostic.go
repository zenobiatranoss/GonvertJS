package typechecker

// Diagnostic reports a type checking issue.
type Diagnostic struct {
	File    string
	Line    int
	Column  int
	Code    string
	Message string
}
