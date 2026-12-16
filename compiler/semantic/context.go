package semantic

import (
	"go/ast"
	"go/token"
	"go/types"

	typesresult "github.com/zenobiatranoss/GonvertJS/types"
)

// everything a semantic query needs, bundled so passes stop threading three
// values through every call. any field may be nil; the accessors below
// return zero values instead of blowing up.
type Context struct {
	Info    *types.Info
	Package *types.Package
	FileSet *token.FileSet
}

// straight field copy, nothing validated.
func NewContext(info *types.Info, pkg *types.Package, fset *token.FileSet) *Context {
	return &Context{
		Info:    info,
		Package: pkg,
		FileSet: fset,
	}
}

// builds a context from the checker's Result. prefers the original Info when the
// result kept one, otherwise reassembles an Info from the individual maps.
func NewResultContext(result *typesresult.Result, fset *token.FileSet) *Context {
	if result == nil {
		return NewContext(nil, nil, fset)
	}

	if result.Info != nil {
		return NewContext(result.Info, result.Package, fset)
	}

	info := &types.Info{
		Types:        result.Types,
		Defs:         result.Defs,
		Uses:         result.Uses,
		Implicits:    result.Implicits,
		Instances:    result.Instances,
		Selections:   result.Selections,
		Scopes:       result.Scopes,
		InitOrder:    result.InitOrder,
		FileVersions: result.FileVersions,
	}

	return NewContext(info, result.Package, fset)
}

// usable means there is an Info to ask. position lookups can still work without.
func (c *Context) Valid() bool {
	return c != nil && c.Info != nil
}

// what an identifier refers to, whether it defines or uses the name.
func (c *Context) Object(id *ast.Ident) types.Object {
	if c == nil || c.Info == nil || id == nil {
		return nil
	}
	return c.Info.ObjectOf(id)
}

// the checker's type for an expression, nil if it never saw it.
func (c *Context) Type(expr ast.Expr) types.Type {
	if c == nil || c.Info == nil || expr == nil {
		return nil
	}
	return c.Info.TypeOf(expr)
}

// Type, but already pulled apart into the shape the backend likes to read.
func (c *Context) TypeModel(expr ast.Expr) TypeModel {
	return InspectType(c.Type(expr))
}

// non-nil only for field and method selectors. package qualifiers (fmt.Println)
// are not selections, which trips people up.
func (c *Context) Selection(expr *ast.SelectorExpr) *types.Selection {
	if c == nil || c.Info == nil || expr == nil {
		return nil
	}
	return c.Info.Selections[expr]
}

// the scope a node opened, if it opened one (funcs, blocks, switch clauses).
func (c *Context) Scope(node ast.Node) *types.Scope {
	if c == nil || c.Info == nil || node == nil {
		return nil
	}
	return c.Info.Scopes[node]
}

// raw map of declared identifiers. shared with the checker, so do not mutate.
func (c *Context) Defs() map[*ast.Ident]types.Object {
	if c == nil || c.Info == nil {
		return nil
	}
	return c.Info.Defs
}

// raw map of referenced identifiers. same warning as Defs.
func (c *Context) Uses() map[*ast.Ident]types.Object {
	if c == nil || c.Info == nil {
		return nil
	}
	return c.Info.Uses
}

// file:line:col for a pos. an unset fileset or invalid pos gives the zero Position.
func (c *Context) Position(pos token.Pos) token.Position {
	if c == nil || c.FileSet == nil || !pos.IsValid() {
		return token.Position{}
	}
	return c.FileSet.Position(pos)
}

// shortcut for Object(id).Type() that survives an unresolved identifier.
func (c *Context) ObjectType(id *ast.Ident) types.Type {
	obj := c.Object(id)
	if obj == nil {
		return nil
	}
	return obj.Type()
}

// the func object behind an identifier, with ok=false when it is something else.
func (c *Context) Function(id *ast.Ident) (*types.Func, bool) {
	obj := c.Object(id)
	fn, ok := obj.(*types.Func)
	return fn, ok
}

// same idea as Function, for variables and fields.
func (c *Context) Variable(id *ast.Ident) (*types.Var, bool) {
	obj := c.Object(id)
	v, ok := obj.(*types.Var)
	return v, ok
}

// same idea again, for declared type names.
func (c *Context) TypeName(id *ast.Ident) (*types.TypeName, bool) {
	obj := c.Object(id)
	name, ok := obj.(*types.TypeName)
	return name, ok
}

// import names. note this is the local alias, not the package path.
func (c *Context) PackageName(id *ast.Ident) (*types.PkgName, bool) {
	obj := c.Object(id)
	name, ok := obj.(*types.PkgName)
	return name, ok
}

// the method a selector resolves to, including promoted ones.
func (c *Context) Method(expr *ast.SelectorExpr) (*types.Func, bool) {
	selection := c.Selection(expr)
	if selection == nil {
		return nil, false
	}

	fn, ok := selection.Obj().(*types.Func)
	return fn, ok
}

// x.M as a value bound to x, which is what most people mean by a method call.
func (c *Context) IsMethod(expr *ast.SelectorExpr) bool {
	selection := c.Selection(expr)
	return selection != nil && selection.Kind() == types.MethodVal
}

// T.M with the receiver as an explicit first argument.
func (c *Context) IsMethodExpr(expr *ast.SelectorExpr) bool {
	selection := c.Selection(expr)
	return selection != nil && selection.Kind() == types.MethodExpr
}
