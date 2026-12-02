package reflection

// Kind represents a Go reflect kind name.
type Kind string

const (
	KindStruct    Kind = "struct"
	KindInterface Kind = "interface"
	KindSlice     Kind = "slice"
	KindMap       Kind = "map"
	KindFunc      Kind = "func"
)
