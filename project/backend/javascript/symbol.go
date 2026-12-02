package javascript

// SymbolKind describes an emitted JavaScript symbol kind.
type SymbolKind string

const (
	SymbolFunction SymbolKind = "function"
	SymbolValue    SymbolKind = "value"
	SymbolType     SymbolKind = "type"
	SymbolRuntime  SymbolKind = "runtime"
)

// Symbol describes an emitted symbol.
type Symbol struct {
	Name     string
	Kind     SymbolKind
	Exported bool
}
