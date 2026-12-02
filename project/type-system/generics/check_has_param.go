package generics

// HasParam reports whether constraint check has param.
func (c ConstraintCheck) HasParam() bool { return c.Param != "" }
