package public

// CompileRequest describes a public compile request.
type CompileRequest struct {
	InputPath  string
	OutputPath string
	Module     string
}

// CompileResult describes a public compile result.
type CompileResult struct {
	OutputPath string
	Warnings   []string
}
