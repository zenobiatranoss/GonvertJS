package generics

// SatisfiedCount returns satisfied check count.
func SatisfiedCount(items []ConstraintCheck) int {
	n := 0
	for _, item := range items {
		if item.Satisfied {
			n++
		}
	}
	return n
}
