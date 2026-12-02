package generics

// ConstraintCheck reports whether a type argument satisfies a constraint.
type ConstraintCheck struct {
	Param     string
	Arg       string
	Satisfied bool
	Reason    string
}
