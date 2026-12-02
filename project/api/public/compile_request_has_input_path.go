package public

// HasInputPath reports whether compile request has input path.
func (r CompileRequest) HasInputPath() bool { return r.InputPath != "" }
