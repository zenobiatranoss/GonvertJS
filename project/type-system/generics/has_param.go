package generics

// HasParam reports whether a param name exists.
func HasParam(params []TypeParam, name string) bool {
	for _, p := range params {
		if p.Name == name {
			return true
		}
	}
	return false
}
