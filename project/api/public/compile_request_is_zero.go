package public

// IsZero reports whether compile request is zero.
func (r CompileRequest) IsZero() bool {
	return r.InputPath == "" && r.OutputPath == "" && r.Module == ""
}
