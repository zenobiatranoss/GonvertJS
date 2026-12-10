package javascript

import (
	gotypesstd "go/types"

	repotypes "github.com/zenobiatranoss/GonvertJS/types"
)

// is this function declared in a package that was compiled along with the
// program, one of its own packages or a library built from source? those are
// written out the same way the main package is, methods as generators included,
// while a package the runtime answers for has nothing written out.
func methodOfCompiledPackage(fn *gotypesstd.Func) bool {
	if fn == nil || fn.Pkg() == nil {
		return false
	}

	path := fn.Pkg().Path()

	if path == "" || path == "main" {
		return false
	}

	if isStandardLibraryPath(path) || repotypes.IsVirtualPackage(path) {
		return false
	}

	return true
}

// ScalarMethodFunction names the function a method of a named scalar type is
// written as, for a type like `type Level int`. a package hands these over
// beside its exported names, because a package that uses the type calls the
// function and not a method on the number.
func ScalarMethodFunction(receiver gotypesstd.Type, method string) (string, bool) {
	if pointer, ok := receiver.(*gotypesstd.Pointer); ok {
		receiver = pointer.Elem()
	}

	name, ok := scalarNamedTypeName(receiver)

	if ok {
		return scalarNamedMethodName(name, method), true
	}

	// a named slice, map or array has its methods written under a name of
	// their own
	if named, isNamed := gotypesstd.Unalias(receiver).(*gotypesstd.Named); isNamed && named.Obj() != nil {
		switch named.Underlying().(type) {
		case *gotypesstd.Slice, *gotypesstd.Map, *gotypesstd.Array:
			return namedAggregateMethodName(namedMethodRegisteredName(named), method), true
		}
	}

	return "", false
}

// the name a function of another package is written under: the qualifier the
// package was imported as, or the bare name inside the package itself.
func (e *emitter) qualifiedFunction(pkg *gotypesstd.Package, name string) string {
	if pkg == nil || e.selfPackagePath == "" || pkg.Path() == e.selfPackagePath {
		return name
	}

	if qualifier, ok := e.qualifiers[pkg.Path()]; ok && qualifier != "" {
		return qualifier + "." + name
	}

	if pkgName := pkg.Name(); pkgName != "" && pkgName != "." && pkgName != "_" {
		return javaScriptIdentifier(pkgName) + "." + name
	}

	return name
}
