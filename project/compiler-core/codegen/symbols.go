package codegen

// Symbol describes an emitted symbol.
type Symbol struct {
	Name     string
	Exported bool
	Kind     string
}
