package javascript

import (
	"go/ast"
	"strconv"
)

// sort.* is one of the few packages that gets special treatment instead of a shim:
// the slice types are already js arrays, so sort.IntSlice(x) is just x, and the
// interface-based entry points hand off to small runtime helpers.
// returns true when it wrote something, so the caller knows not to try again.
func (e *emitter) emitSortCall(call *ast.CallExpr, selector *ast.SelectorExpr) (bool, error) {
	if !e.isPackageSelector(selector) {
		return false, nil
	}

	pkg, ok := selector.X.(*ast.Ident)
	if !ok || pkg.Name != "sort" {
		return false, nil
	}

	switch selector.Sel.Name {
	// conversions to the stdlib slice types change nothing at runtime. the
	// methods hang off the type name the checker already knows about.
	case "IntSlice", "StringSlice", "Float64Slice":
		if len(call.Args) != 1 {
			return false, nil
		}

		return true, e.emitExpr(call.Args[0])

	// Reverse wraps whatever it was given; the type name rides along so the
	// runtime can find Len/Less/Swap on the right class later.
	case "Reverse":
		if len(call.Args) != 1 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("new go2jsSortReverse(")

		if err := e.emitSortData(call.Args[0]); err != nil {
			return true, err
		}

		e.write(", ")
		e.write(strconv.Quote(e.sortInterfaceTypeName(call.Args[0])))
		e.write(")")
		return true, nil

	// IsSorted never mutates, so it only needs the same data+name pair.
	case "IsSorted":
		if len(call.Args) != 1 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("go2jsSortIsSortedInterface(")

		if err := e.emitSortData(call.Args[0]); err != nil {
			return true, err
		}

		e.write(", ")
		e.write(strconv.Quote(e.sortInterfaceTypeName(call.Args[0])))
		e.write(")")

		return true, nil

	// Sort runs Go's pdqsort, so equal items land where go puts them; Stable
	// runs the insertion plus symMerge sort that keeps them in order.
	case "Sort", "Stable":
		if len(call.Args) != 1 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("go2jsSortInterface(")

		if err := e.emitSortData(call.Args[0]); err != nil {
			return true, err
		}

		e.write(", ")
		e.write(strconv.Quote(e.sortInterfaceTypeName(call.Args[0])))

		if selector.Sel.Name == "Stable" {
			e.write(", true")
		}

		e.write(")")
		return true, nil
	}

	return false, nil
}

// peels the sort.IntSlice(...) style conversions off an argument so the runtime
// sees the raw array. anything it does not recognise is emitted untouched.
func (e *emitter) emitSortData(expr ast.Expr) error {
	value, ok := expr.(*ast.CallExpr)
	if !ok {
		return e.emitExpr(expr)
	}

	selector, ok := value.Fun.(*ast.SelectorExpr)
	if !ok || len(value.Args) != 1 {
		return e.emitExpr(expr)
	}

	switch name := selector.Sel.Name; {
	case name == "IntSlice" || name == "StringSlice" || name == "Float64Slice":
		return e.emitExpr(value.Args[0])

	case isPackageFunc(selector, "sort", "Reverse") && isSortSliceCall(value.Args[0]):
		e.write("new go2jsSortReverse(")

		if err := e.emitSortData(value.Args[0]); err != nil {
			return err
		}

		e.write(", ")
		e.write(strconv.Quote(e.sortInterfaceTypeName(value.Args[0])))
		e.write(")")
		return nil
	}

	return e.emitExpr(expr)
}

// the dynamic type's bare name, or empty when the checker has nothing. an
// empty string just means "dispatch on the value itself" at runtime.
func (e *emitter) sortInterfaceTypeName(expr ast.Expr) string {
	if e.analysis == nil {
		return ""
	}

	named, ok := derefNamed(e.analysis.TypeOf(expr))
	if !ok {
		return ""
	}

	return named.Obj().Name()
}

// true for sort.IntSlice(x), sort.StringSlice(x) and sort.Float64Slice(x)
// spelled out as calls, which is the only shape sort.Reverse needs to look through.
func isSortSliceCall(expr ast.Expr) bool {
	value, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}

	selector, ok := value.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	switch selector.Sel.Name {
	case "IntSlice", "StringSlice", "Float64Slice":
		return isPackageFunc(selector, "sort", selector.Sel.Name)
	}

	return false
}

// cheap syntactic match for pkg.Name. it does not resolve imports, so a local
// variable called sort would fool it. callers check isPackageSelector first.
func isPackageFunc(selector *ast.SelectorExpr, pkg, name string) bool {
	qualifier, ok := selector.X.(*ast.Ident)

	return ok && qualifier.Name == pkg && selector.Sel.Name == name
}
