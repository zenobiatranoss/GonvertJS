package typechecker

import "go/types"

// TypeInfo describes a resolved type.
type TypeInfo struct {
	Type  types.Type
	Named *types.Named
}
