package lowering

// Common pass names used by the compiler blueprint.
const (
	PassNormalize   = "normalize"
	PassDesugar     = "desugar"
	PassControlFlow = "control-flow"
	PassClosure     = "closure"
	PassDefer       = "defer"
)
