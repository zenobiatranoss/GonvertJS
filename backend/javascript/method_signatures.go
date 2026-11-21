package javascript

import (
	"go/ast"
	gotypesstd "go/types"
	"strconv"
)

func (e *emitter) usesReflect() bool {
	if e.analysis == nil {
		return false
	}

	if !e.reflectChecked {
		e.reflectChecked = true

		for _, object := range e.analysis.Uses {
			if pkg, ok := object.(*gotypesstd.PkgName); ok && pkg.Imported() != nil && pkg.Imported().Path() == "reflect" {
				e.reflectUsed = true

				break
			}
		}
	}

	return e.reflectUsed
}

func (e *emitter) emitMethodSignature(key string, fn *ast.FuncDecl) {
	if e.analysis == nil || fn == nil || fn.Name == nil {
		return
	}

	method, ok := e.analysis.Defs[fn.Name].(*gotypesstd.Func)
	if !ok {
		return
	}

	signature, ok := method.Type().(*gotypesstd.Signature)
	if !ok || signature.Recv() == nil {
		return
	}

	bare := gotypesstd.NewSignatureType(nil, nil, nil, signature.Params(), signature.Results(), signature.Variadic())

	members := []*gotypesstd.Var{signature.Recv()}

	for i := 0; i < signature.Params().Len(); i++ {
		members = append(members, signature.Params().At(i))
	}

	withReceiver := gotypesstd.NewSignatureType(nil, nil, nil, gotypesstd.NewTuple(members...), signature.Results(), signature.Variadic())

	e.write("go2jsRegisterMethodSignature(")
	e.write(strconv.Quote(key))
	e.write(", ")
	e.write(strconv.Quote(goTypeName(bare)))
	e.write(", ")
	e.write(strconv.Quote(goTypeName(withReceiver)))
	e.write(");")
	e.newline()
}

type interfaceMethodSignature struct {
	name      string
	signature string
}

// interfaceMethodSignatures reads the methods an interface requires, including
// their parameter and result types. The compiler knows those types even when
// the interface is written in place, so an assertion can check more than the
// method names a value carries.
func (e *emitter) interfaceMethodSignatures(expr ast.Expr) []interfaceMethodSignature {
	t := e.analyzedType(expr)
	if t == nil {
		return nil
	}

	iface, ok := gotypesstd.Unalias(t).Underlying().(*gotypesstd.Interface)
	if !ok {
		return nil
	}

	iface.Complete()

	methods := make([]interfaceMethodSignature, 0, iface.NumMethods())

	for i := 0; i < iface.NumMethods(); i++ {
		method := iface.Method(i)
		signature, ok := method.Type().(*gotypesstd.Signature)
		if !ok {
			continue
		}

		methods = append(methods, interfaceMethodSignature{
			name:      method.Name(),
			signature: goTypeName(signature),
		})
	}

	return methods
}

// writeInterfaceMethodSignatures writes the required methods of an interface
// assertion as runtime data. A type that is not an interface writes null, so an
// assertion to a concrete type cannot be satisfied merely by a method set.
func (e *emitter) writeInterfaceMethodSignatures(expr ast.Expr) {
	methods := e.interfaceMethodSignatures(expr)
	if methods == nil {
		e.write("null")
		return
	}

	e.write("[")

	for i, method := range methods {
		if i > 0 {
			e.write(", ")
		}

		e.write("[")
		e.write(strconv.Quote(method.name))
		e.write(", ")
		e.write(strconv.Quote(method.signature))
		e.write("]")
	}

	e.write("]")
}
