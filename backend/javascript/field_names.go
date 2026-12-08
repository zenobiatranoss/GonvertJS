package javascript

import (
	"go/ast"
	gotypesstd "go/types"

	gotypes "github.com/zenobiatranoss/GonvertJS/types"
)

// the js property name for a go struct field. most names are fine as is. a class
// can't declare a field called constructor, __proto__ is an accessor on
// Object.prototype and not a plain own property, and a field named toString,
// valueOf or hasOwnProperty hides a method the runtime might call on any
// instance. those get a suffix no go identifier can contain. the real go name
// lives on in the type info and the reflect descriptors
func go2jsFieldName(name string) string {
	switch name {
	case "constructor", "__proto__", "toString", "valueOf", "hasOwnProperty":
		return name + "$go2js"
	default:
		return name
	}
}

// renames fields with js-reserved names, plus every reference to them in this
// file. names come from type info, not from how the selector is spelled, so a
// method or local called constructor is left alone. running it twice is fine,
// a renamed field isn't reserved anymore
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
