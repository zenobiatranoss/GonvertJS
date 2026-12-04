package javascript

import (
	"go/ast"
	gotypesstd "go/types"
)

// tupleSpreadNames returns the Go type string of each result of a multi-value
// call, and the kind of value it is, so a nil slice or map spread into a
// variadic interface parameter is boxed with the type it was declared as. A
// raw spread loses that type, and fmt then writes <nil> where Go writes [].
func (e *emitter) tupleSpreadNames(arg ast.Expr) ([]string, []string, bool) {
	tuple, ok := e.analyzedType(arg).(*gotypesstd.Tuple)
	if !ok || tuple == nil {
		return nil, nil, false
	}

	names := make([]string, tuple.Len())
	kinds := make([]string, tuple.Len())

	for i := 0; i < tuple.Len(); i++ {
		t := tuple.At(i).Type()
		names[i] = gotypesstd.TypeString(t, func(*gotypesstd.Package) string { return "" })
		kinds[i] = tupleSpreadKind(t)
	}

	return names, kinds, true
}

func tupleSpreadKind(t gotypesstd.Type) string {
	if t == nil {
		return ""
	}

	switch t.Underlying().(type) {
	case *gotypesstd.Slice:
		return "slice"
	case *gotypesstd.Map:
		return "map"
	case *gotypesstd.Pointer:
		return "ptr"
	case *gotypesstd.Chan:
		return "chan"
	case *gotypesstd.Signature:
		return "func"
	}

	return ""
}
