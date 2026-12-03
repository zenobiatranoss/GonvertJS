package javascript

import (
	"go/ast"
	gotypesstd "go/types"

	gotypes "github.com/zenobiatranoss/GonvertJS/types"
)

// go2jsFieldName is the JavaScript property name of a Go struct field. Most
// field names are usable as they are. A class cannot declare a field called
// constructor, __proto__ is an accessor on Object.prototype rather than a plain
// own property, and a field called toString, valueOf or hasOwnProperty hides a
// method the runtime may call on any instance. Those names are given a suffix
// that no Go identifier can contain. The Go name is kept in type information
// and in the reflect descriptors.
func go2jsFieldName(name string) string {
	switch name {
	case "constructor", "__proto__", "toString", "valueOf", "hasOwnProperty":
		return name + "$go2js"
	default:
		return name
	}
}

// renameReservedFields rewrites the fields whose names are reserved by
// JavaScript and every reference to them in this file. The names come from type
// information rather than from the spelling of the selector, so a method or a
// local variable that happens to be called constructor is left alone. Running
// the pass twice is harmless: a renamed field is no longer reserved.
func renameReservedFields(file *ast.File, analysis *gotypes.Result) {
	if file == nil || analysis == nil {
		return
	}

	rename := func(ident *ast.Ident, object gotypesstd.Object) {
		if ident == nil || object == nil || ident.Name == go2jsFieldName(ident.Name) {
			return
		}

		field, ok := object.(*gotypesstd.Var)
		if !ok || !field.IsField() {
			return
		}

		ident.Name = go2jsFieldName(ident.Name)
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.StructType:
			for _, field := range n.Fields.List {
				for _, name := range field.Names {
					rename(name, analysis.Defs[name])
				}
			}

		case *ast.SelectorExpr:
			rename(n.Sel, analysis.Uses[n.Sel])

		case *ast.KeyValueExpr:
			if key, ok := n.Key.(*ast.Ident); ok {
				rename(key, analysis.Uses[key])
			}
		}

		return true
	})
}
