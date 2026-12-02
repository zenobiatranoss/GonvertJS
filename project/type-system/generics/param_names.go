package generics

// ParamNames returns type parameter names.
func ParamNames(params []TypeParam) []string {
	out := make([]string, 0, len(params))
	for _, p := range params {
		out = append(out, p.Name)
	}
	return out
}
