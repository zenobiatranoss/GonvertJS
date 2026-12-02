package semantics

// SymbolKind identifies a symbol kind.
type SymbolKind string

const (
	SymbolVar  SymbolKind = "var"
	SymbolFunc SymbolKind = "func"
	SymbolType SymbolKind = "type"
)
