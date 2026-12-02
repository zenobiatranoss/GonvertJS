package values

// IsBool reports whether value kind is bool.
func (v Value) IsBool() bool { return v.Kind == KindBool }
