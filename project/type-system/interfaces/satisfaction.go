package interfaces

// SatisfactionResult reports whether a type satisfies an interface.
type SatisfactionResult struct {
	Satisfied bool
	Missing   []string
}

// CheckSatisfaction reports missing methods.
func CheckSatisfaction(got, want MethodSet) SatisfactionResult {
	var missing []string
	for _, method := range want.Methods {
		if !got.Has(method.Name) {
			missing = append(missing, method.Name)
		}
	}
	return SatisfactionResult{Satisfied: len(missing) == 0, Missing: missing}
}
