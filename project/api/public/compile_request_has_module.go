package public

// HasModule reports whether compile request has module.
func (r CompileRequest) HasModule() bool { return r.Module != "" }
