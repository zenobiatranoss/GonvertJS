package javascript

// EmitRequest contains data needed to emit JavaScript.
type EmitRequest struct {
	PackageName string
	ModuleName  string
	SourcePath  string
}

// EmitResult contains generated JavaScript output.
type EmitResult struct {
	Code      string
	SourceMap string
}
