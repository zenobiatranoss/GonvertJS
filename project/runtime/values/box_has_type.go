package values

// HasTypeName reports whether boxed value has type name.
func (b BoxedValue) HasTypeName() bool { return b.TypeName != "" }
