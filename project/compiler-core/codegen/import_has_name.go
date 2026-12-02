package codegen

// HasName reports whether import has name.
func (i Import) HasName() bool { return i.Name != "" }
