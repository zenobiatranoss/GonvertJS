package typechecker

import "go/types"

// ObjectInfo describes a resolved object.
type ObjectInfo struct {
	Name     string
	Package  string
	Type     types.Type
	Exported bool
}
