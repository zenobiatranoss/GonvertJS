package codegen

// IsZero reports whether import is zero.
func (i Import) IsZero() bool { return i.Module == "" && i.Name == "" && i.Alias == "" }
