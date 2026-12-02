package values

// Kind identifies a runtime value kind.
type Kind string

const (
	KindBool      Kind = "bool"
	KindNumber    Kind = "number"
	KindString    Kind = "string"
	KindObject    Kind = "object"
	KindArray     Kind = "array"
	KindFunction  Kind = "function"
	KindInterface Kind = "interface"
	KindPointer   Kind = "pointer"
)
