package public

// Validate reports whether the request has an input path.
func (r CompileRequest) Validate() error {
	if r.InputPath == "" {
		return &Error{Code: "validation", Message: "input path required"}
	}
	return nil
}
