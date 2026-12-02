package codegen

// HasAlias reports whether import has alias.
func (i Import) HasAlias() bool { return i.Alias != "" }
