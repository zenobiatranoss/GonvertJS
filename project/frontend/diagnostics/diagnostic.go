package diagnostics

// Diagnostic is a user-facing compiler message.
type Diagnostic struct {
	Severity Severity
	Code     string
	Message  string
	File     string
	Line     int
	Column   int
}
