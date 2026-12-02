package interfaces

// MethodNames returns method names.
func MethodNames(set MethodSet) []string {
	out := make([]string, 0, len(set.Methods))
	for _, m := range set.Methods {
		out = append(out, m.Name)
	}
	return out
}
