package public

// Compiler is the public compiler interface.
type Compiler interface {
	Compile(req CompileRequest) (CompileResult, error)
}
