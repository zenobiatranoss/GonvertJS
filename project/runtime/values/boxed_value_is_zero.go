package values

// IsZero reports whether boxed value is zero.
func (b BoxedValue) IsZero() bool { return b.TypeName == "" && b.Concrete == nil }
