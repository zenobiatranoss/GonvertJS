package interfaces

// Names returns method names.
func (s MethodSet) Names() []string {
	out := make([]string, 0, len(s.Methods))
	for _, m := range s.Methods {
		out = append(out, m.Name)
	}
	return out
}
