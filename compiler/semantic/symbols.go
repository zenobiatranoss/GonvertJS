package semantic

import (
	"go/ast"
	"go/types"
	"sort"
)

// what flavour of thing a name refers to. deliberately coarser than go/types,
// which has no single enum for this.
type SymbolKind uint8

const (
	// zero value on purpose: an unrecognised object reads as invalid instead of
	// silently looking like a variable.
	SymbolInvalid SymbolKind = iota
	SymbolPackage
	SymbolConst
	SymbolVar
	SymbolFunc
	SymbolType
	SymbolField
	SymbolMethod
)

// one named thing in the program plus the identifier that introduced it.
type Symbol struct {
	Name   string
	Kind   SymbolKind
	Object types.Object
	// where the name was declared. nil for objects with no source identifier.
	Definition *ast.Ident
}

// flat name -> symbol lookup. not scope aware, so two things sharing a name
// in different scopes will overwrite each other. fine for the callers so far,
// which only want package level names.
type Table struct {
	symbols map[string]*Symbol
}

// an empty table, ready for Add.
func NewTable() *Table {
	return &Table{
		symbols: make(map[string]*Symbol),
	}
}

// later adds win. a nil table or nil object is ignored rather than panicking,
// so callers can pass whatever the checker handed them.
func (t *Table) Add(object types.Object, definition *ast.Ident) {
	if t == nil || object == nil {
		return
	}

	if t.symbols == nil {
		t.symbols = make(map[string]*Symbol)
	}

	t.symbols[object.Name()] = &Symbol{
		Name:       object.Name(),
		Kind:       kindOf(object),
		Object:     object,
		Definition: definition,
	}
}

// nil when the name is unknown (or the table itself is nil).
func (t *Table) Lookup(name string) *Symbol {
	if t == nil || t.symbols == nil {
		return nil
	}

	return t.symbols[name]
}

// Lookup, but you only care about yes or no.
func (t *Table) Has(name string) bool {
	return t.Lookup(name) != nil
}

// number of distinct names.
func (t *Table) Len() int {
	if t == nil {
		return 0
	}

	return len(t.symbols)
}

// sorted, so output built from it is the same on every run. map order is not.
func (t *Table) Names() []string {
	if t == nil {
		return nil
	}

	names := make([]string, 0, len(t.symbols))

	for name := range t.symbols {
		names = append(names, name)
	}

	sort.Strings(names)
	return names
}

// symbols in name order, same reason as Names.
func (t *Table) Symbols() []*Symbol {
	if t == nil {
		return nil
	}

	names := t.Names()
	result := make([]*Symbol, 0, len(names))

	for _, name := range names {
		result = append(result, t.symbols[name])
	}

	return result
}

// maps a go/types object onto our smaller enum. fields and methods land in
// SymbolInvalid because Defs does not give us a clean way to tell them apart here.
func kindOf(object types.Object) SymbolKind {
	switch object.(type) {
	case *types.Const:
		return SymbolConst
	case *types.Var:
		return SymbolVar
	case *types.Func:
		return SymbolFunc
	case *types.TypeName:
		return SymbolType
	case *types.PkgName:
		return SymbolPackage
	default:
		return SymbolInvalid
	}
}

// fills a table from everything the checker defined. a nil info gives an empty
// table instead of an error.
func Build(info *types.Info) *Table {
	table := NewTable()

	if info == nil {
		return table
	}

	for ident, object := range info.Defs {
		if ident != nil && object != nil {
			table.Add(object, ident)
		}
	}

	return table
}
