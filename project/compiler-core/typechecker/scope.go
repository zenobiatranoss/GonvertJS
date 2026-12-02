package typechecker

import "go/types"

// ScopeKind classifies a scope in the type checker.
type ScopeKind string

const (
	ScopePackage  ScopeKind = "package"
	ScopeFile     ScopeKind = "file"
	ScopeFunction ScopeKind = "function"
	ScopeBlock    ScopeKind = "block"
)

// ScopeInfo captures scope metadata for analysis.
type ScopeInfo struct {
	Kind   ScopeKind
	Scope  *types.Scope
	Parent *ScopeInfo
}
