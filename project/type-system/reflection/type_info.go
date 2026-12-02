package reflection

// TypeInfo is runtime type metadata used by reflect shims.
type TypeInfo struct {
	Name    string
	Kind    string
	PkgPath string
}
