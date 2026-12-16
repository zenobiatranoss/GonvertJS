package types

import (
	"go/ast"
	"go/constant"
	gotypes "go/types"
)

// what the type checker found, kept as separate maps so callers can grab just
// the piece they need. Info, when set, is the original *types.Info and wins.
type Result struct {
	Info         *gotypes.Info
	Types        map[ast.Expr]gotypes.TypeAndValue
	Defs         map[*ast.Ident]gotypes.Object
	Uses         map[*ast.Ident]gotypes.Object
	Implicits    map[ast.Node]gotypes.Object
	Instances    map[*ast.Ident]gotypes.Instance
	Selections   map[*ast.SelectorExpr]*gotypes.Selection
	Scopes       map[ast.Node]*gotypes.Scope
	InitOrder    []*gotypes.Initializer
	FileVersions map[*ast.File]string
	Package      *gotypes.Package
	// functions found able to run as plain js functions because nothing in them
	// can wait on a channel or yield. filled in later by the emitter's analysis.
	Plain map[*gotypes.Func]bool
}

// the same bundle without our extras. mostly a convenience for code that
// wants to pass something shaped like go/types.Info around.
type Info struct {
	Types        map[ast.Expr]gotypes.TypeAndValue
	Defs         map[*ast.Ident]gotypes.Object
	Uses         map[*ast.Ident]gotypes.Object
	Implicits    map[ast.Node]gotypes.Object
	Instances    map[*ast.Ident]gotypes.Instance
	Selections   map[*ast.SelectorExpr]*gotypes.Selection
	Scopes       map[ast.Node]*gotypes.Scope
	InitOrder    []*gotypes.Initializer
	FileVersions map[*ast.File]string
	Package      *gotypes.Package
}

// nil gives empty (but usable) maps; a result with its own Info reuses those
// maps rather than copying them.
func NewInfo(result *Result) *Info {
	if result == nil {
		return &Info{
			Types:        make(map[ast.Expr]gotypes.TypeAndValue),
			Defs:         make(map[*ast.Ident]gotypes.Object),
			Uses:         make(map[*ast.Ident]gotypes.Object),
			Implicits:    make(map[ast.Node]gotypes.Object),
			Instances:    make(map[*ast.Ident]gotypes.Instance),
			Selections:   make(map[*ast.SelectorExpr]*gotypes.Selection),
			Scopes:       make(map[ast.Node]*gotypes.Scope),
			FileVersions: make(map[*ast.File]string),
		}
	}

	if result.Info != nil {
		return &Info{
			Types:        result.Info.Types,
			Defs:         result.Info.Defs,
			Uses:         result.Info.Uses,
			Implicits:    result.Info.Implicits,
			Instances:    result.Info.Instances,
			Selections:   result.Info.Selections,
			Scopes:       result.Info.Scopes,
			InitOrder:    result.Info.InitOrder,
			FileVersions: result.Info.FileVersions,
			Package:      result.Package,
		}
	}

	return &Info{
		Types:        result.Types,
		Defs:         result.Defs,
		Uses:         result.Uses,
		Implicits:    result.Implicits,
		Instances:    result.Instances,
		Selections:   result.Selections,
		Scopes:       result.Scopes,
		InitOrder:    result.InitOrder,
		FileVersions: result.FileVersions,
		Package:      result.Package,
	}
}

// every accessor from here on is nil safe, so chains of lookups do not need
// guards in front of them.
//
// TypeOf: the type recorded for an expression.
func (r *Result) TypeOf(expr ast.Expr) gotypes.Type {
	if r == nil {
		return nil
	}
	value, ok := r.Types[expr]
	if !ok {
		return nil
	}
	return value.Type
}

// the compile time constant value, nil for anything not constant.
func (r *Result) ValueOf(expr ast.Expr) constant.Value {
	if r == nil {
		return nil
	}
	value, ok := r.Types[expr]
	if !ok {
		return nil
	}
	return value.Value
}

// the object an identifier declares. nil when it is only a use.
func (r *Result) Definition(ident *ast.Ident) gotypes.Object {
	if r == nil || ident == nil {
		return nil
	}
	return r.Defs[ident]
}

// the object an identifier refers to. nil when it is a declaration.
func (r *Result) Usage(ident *ast.Ident) gotypes.Object {
	if r == nil || ident == nil {
		return nil
	}
	return r.Uses[ident]
}

// objects the source never names: the variable of a type switch clause, an
// unnamed parameter, an import with no alias.
func (r *Result) Implicit(node ast.Node) gotypes.Object {
	if r == nil || node == nil {
		return nil
	}
	return r.Implicits[node]
}

// type arguments chosen for a generic function or type at this identifier.
func (r *Result) Instance(ident *ast.Ident) (gotypes.Instance, bool) {
	if r == nil || ident == nil {
		return gotypes.Instance{}, false
	}
	instance, ok := r.Instances[ident]
	return instance, ok
}

// field or method selection details. package qualified names are not in here.
func (r *Result) Selection(expr *ast.SelectorExpr) *gotypes.Selection {
	if r == nil || expr == nil {
		return nil
	}
	return r.Selections[expr]
}

// the scope opened by a node.
func (r *Result) Scope(node ast.Node) *gotypes.Scope {
	if r == nil || node == nil {
		return nil
	}
	return r.Scopes[node]
}

// definition first, then use, whichever applies.
func (r *Result) Object(ident *ast.Ident) gotypes.Object {
	if r == nil || ident == nil {
		return nil
	}
	if object := r.Defs[ident]; object != nil {
		return object
	}
	return r.Uses[ident]
}

// true when the identifier is where a name comes into being.
func (r *Result) IsDefined(ident *ast.Ident) bool {
	return r.Definition(ident) != nil
}

// true when the identifier merely refers to a name from elsewhere.
func (r *Result) IsUsed(ident *ast.Ident) bool {
	return r.Usage(ident) != nil
}

// the identifier as a func, or nil.
func (r *Result) Function(ident *ast.Ident) *gotypes.Func {
	object := r.Object(ident)
	function, _ := object.(*gotypes.Func)
	return function
}

// the identifier as a declared type, or nil.
func (r *Result) TypeName(ident *ast.Ident) *gotypes.TypeName {
	object := r.Object(ident)
	typeName, _ := object.(*gotypes.TypeName)
	return typeName
}

// the identifier as a variable or struct field, or nil.
func (r *Result) Variable(ident *ast.Ident) *gotypes.Var {
	object := r.Object(ident)
	variable, _ := object.(*gotypes.Var)
	return variable
}

// the identifier as a named constant, or nil.
func (r *Result) Constant(ident *ast.Ident) *gotypes.Const {
	object := r.Object(ident)
	constant, _ := object.(*gotypes.Const)
	return constant
}

// the identifier as an import name, or nil.
func (r *Result) PackageName(ident *ast.Ident) *gotypes.PkgName {
	object := r.Object(ident)
	packageName, _ := object.(*gotypes.PkgName)
	return packageName
}

// like Function but only when the func has a receiver.
func (r *Result) Method(ident *ast.Ident) *gotypes.Func {
	function := r.Function(ident)
	if function == nil {
		return nil
	}
	signature, ok := function.Type().(*gotypes.Signature)
	if !ok || signature.Recv() == nil {
		return nil
	}
	return function
}

// how many package level variables have initialisers to run.
func (r *Result) InitCount() int {
	if r == nil {
		return 0
	}
	return len(r.InitOrder)
}

// the go version a file asked for, via //go:build or the module. empty if unknown.
func (r *Result) FileVersion(file *ast.File) string {
	if r == nil || file == nil {
		return ""
	}
	return r.FileVersions[file]
}
