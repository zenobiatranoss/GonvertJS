package codegen

// HasModule reports whether import has module.
func (i Import) HasModule() bool { return i.Module != "" }
