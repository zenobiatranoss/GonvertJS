package typechecker

import "go/types"

// Info holds type-checker results.
type Info struct {
	Types map[string]types.TypeAndValue
}
