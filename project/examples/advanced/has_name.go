package advanced

// HasName reports whether an example name exists.
func HasName(items []Example, name string) bool {
	_, ok := ByName(items, name)
	return ok
}
