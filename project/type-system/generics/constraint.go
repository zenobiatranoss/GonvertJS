package generics

// ConstraintKind identifies a constraint category.
type ConstraintKind string

const (
	ConstraintAny        ConstraintKind = "any"
	ConstraintComparable ConstraintKind = "comparable"
	ConstraintUnion      ConstraintKind = "union"
	ConstraintApprox     ConstraintKind = "approx"
)
