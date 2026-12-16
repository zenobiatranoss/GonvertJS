package semantic

import (
	"fmt"
	"go/types"
)

// the broad family a type belongs to. unlike go/types there is one entry for each
// family, which makes switch statements in the backend a lot shorter.
type TypeKind uint8

const (
	// also what a nil type becomes, so a zero model is safely "nothing".
	TypeInvalid TypeKind = iota
	TypeBasic
	TypeNamed
	// aliases are kept apart from named types: since go 1.22 they are real nodes
	// in the type graph and not just a different spelling.
	TypeAlias
	TypePointer
	TypeInterface
	TypeStruct
	TypeSlice
	TypeArray
	TypeMap
	TypeChan
	TypeSignature
	TypeTuple
	TypeTypeParam
	TypeUnion
)

// one type, taken apart once so nobody has to run the same type switch again.
// Type is what the caller passed in, Underlying is after unaliasing.
type TypeModel struct {
	Type       types.Type
	Underlying types.Type
	Kind       TypeKind
	Name       string
	// import path + name for declared types, the checker's own spelling otherwise.
	Qualified  string
	Comparable bool
	Nilable    bool
	Ordered    bool
	Methods    *types.MethodSet
}

// fills in a TypeModel. kind is decided by the declared type first (named,
// alias) and by the underlying type for everything else. a type this does
// not recognise ends up as TypeInvalid rather than guessing.
func InspectType(t types.Type) TypeModel {
	if t == nil {
		return TypeModel{Kind: TypeInvalid}
	}

	unaliased := types.Unalias(t)
	underlying := unaliased.Underlying()

	model := TypeModel{
		Type:       t,
		Underlying: underlying,
		Comparable: types.Comparable(unaliased),
		Nilable:    isNilable(unaliased),
		Ordered:    isOrdered(unaliased),
		Methods:    types.NewMethodSet(unaliased),
		Qualified:  types.TypeString(unaliased, nil),
	}

	switch x := t.(type) {
	case *types.Named:
		model.Kind = TypeNamed
		model.Name = x.Obj().Name()
		if x.Obj().Pkg() != nil {
			model.Qualified = x.Obj().Pkg().Path() + "." + x.Obj().Name()
		}
		return model
	case *types.Alias:
		model.Kind = TypeAlias
		model.Name = x.Obj().Name()
		if x.Obj().Pkg() != nil {
			model.Qualified = x.Obj().Pkg().Path() + "." + x.Obj().Name()
		}
		return model
	}

	switch underlying.(type) {
	case *types.Basic:
		model.Kind = TypeBasic
	case *types.Pointer:
		model.Kind = TypePointer
	case *types.Interface:
		model.Kind = TypeInterface
	case *types.Struct:
		model.Kind = TypeStruct
	case *types.Slice:
		model.Kind = TypeSlice
	case *types.Array:
		model.Kind = TypeArray
	case *types.Map:
		model.Kind = TypeMap
	case *types.Chan:
		model.Kind = TypeChan
	case *types.Signature:
		model.Kind = TypeSignature
	case *types.Tuple:
		model.Kind = TypeTuple
	case *types.TypeParam:
		model.Kind = TypeTypeParam
	case *types.Union:
		model.Kind = TypeUnion
	default:
		model.Kind = TypeInvalid
	}

	return model
}

// unqualified name for declared types, printed form for the rest.
func TypeName(t types.Type) string {
	if t == nil {
		return ""
	}

	switch x := t.(type) {
	case *types.Named:
		return x.Obj().Name()
	case *types.Alias:
		return x.Obj().Name()
	default:
		return types.TypeString(t, nil)
	}
}

// strips aliases and then names, one call instead of two.
func UnderlyingType(t types.Type) types.Type {
	if t == nil {
		return nil
	}
	return types.Unalias(t).Underlying()
}

// true for declared types and aliases, false for int, []byte and the like.
func IsNamed(t types.Type) bool {
	switch t.(type) {
	case *types.Named, *types.Alias:
		return true
	default:
		return false
	}
}

// looks through names: a named type over an interface counts.
func IsInterface(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := UnderlyingType(t).(*types.Interface)
	return ok
}

// looks through names the same way IsInterface does.
func IsPointer(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := UnderlyingType(t).(*types.Pointer)
	return ok
}

// can the zero value be nil? true for pointers, interfaces, slices, maps, funcs and
// chans (and the untyped nil itself).
func IsNilable(t types.Type) bool {
	return isNilable(t)
}

// supports < and >. numbers and strings only; complex numbers are not ordered.
func IsOrdered(t types.Type) bool {
	return isOrdered(t)
}

// a nil on either side is never assignable, instead of a panic inside go/types.
func AssignableTo(from, to types.Type) bool {
	if from == nil || to == nil {
		return false
	}
	return types.AssignableTo(from, to)
}

// same nil rule as AssignableTo.
func ConvertibleTo(from, to types.Type) bool {
	if from == nil || to == nil {
		return false
	}
	return types.ConvertibleTo(from, to)
}

// exact type identity. two nils count as identical.
func Identical(a, b types.Type) bool {
	if a == nil || b == nil {
		return a == b
	}
	return types.Identical(a, b)
}

// like Identical but two structs differing only in field tags match.
func IdenticalIgnoreTags(a, b types.Type) bool {
	if a == nil || b == nil {
		return a == b
	}
	return types.IdenticalIgnoreTags(a, b)
}

// does t satisfy the interface? iface can be a named interface type; anything
// that is not an interface at heart gives false.
func Implements(t, iface types.Type) bool {
	if t == nil || iface == nil {
		return false
	}

	target, ok := UnderlyingType(iface).(*types.Interface)
	if !ok {
		return false
	}

	return types.Implements(t, target)
}

// could a value of interface type iface hold a t at runtime?
func AssertableTo(t, iface types.Type) bool {
	if t == nil || iface == nil {
		return false
	}

	target, ok := UnderlyingType(iface).(*types.Interface)
	if !ok {
		return false
	}

	return types.AssertableTo(target, t)
}

// never nil, even for a nil type.
func MethodSet(t types.Type) *types.MethodSet {
	if t == nil {
		return types.NewMethodSet(nil)
	}
	return types.NewMethodSet(t)
}

// method names in the method set's own order (sorted by the checker).
func MethodNames(t types.Type) []string {
	methods := MethodSet(t)
	names := make([]string, 0, methods.Len())

	for i := 0; i < methods.Len(); i++ {
		names = append(names, methods.At(i).Obj().Name())
	}

	return names
}

// first method by that name in the type's method set.
func Method(t types.Type, name string) (*types.Func, bool) {
	methods := MethodSet(t)

	for i := 0; i < methods.Len(); i++ {
		obj := methods.At(i).Obj()
		if obj.Name() == name {
			fn, ok := obj.(*types.Func)
			return fn, ok
		}
	}

	return nil, false
}

// for a func type, or a named type whose underlying type is one. no alias handling.
func SignatureOf(t types.Type) (*types.Signature, bool) {
	if t == nil {
		return nil, false
	}

	if signature, ok := t.(*types.Signature); ok {
		return signature, true
	}

	if named, ok := t.(*types.Named); ok {
		if signature, ok := named.Underlying().(*types.Signature); ok {
			return signature, true
		}
	}

	return nil, false
}

// the type a pointer points at, or false for non-pointers.
func PointerBase(t types.Type) (types.Type, bool) {
	if t == nil {
		return nil, false
	}

	pointer, ok := UnderlyingType(t).(*types.Pointer)
	if !ok {
		return nil, false
	}

	return pointer.Elem(), true
}

// the Basic case is for the untyped nil constant only; no other basic type can be nil.
func isNilable(t types.Type) bool {
	if t == nil {
		return false
	}

	switch x := types.Unalias(t).Underlying().(type) {
	case *types.Pointer:
		return true
	case *types.Interface:
		return true
	case *types.Slice:
		return true
	case *types.Map:
		return true
	case *types.Signature:
		return true
	case *types.Chan:
		return true
	case *types.Basic:
		return x.Kind() == types.UntypedNil
	default:
		return false
	}
}

// only the basic kinds listed qualify; untyped constants and booleans do not.
func isOrdered(t types.Type) bool {
	if t == nil {
		return false
	}

	t = types.Unalias(t)

	switch x := t.Underlying().(type) {
	case *types.Basic:
		switch x.Kind() {
		case types.Int,
			types.Int8,
			types.Int16,
			types.Int32,
			types.Int64,
			types.Uint,
			types.Uint8,
			types.Uint16,
			types.Uint32,
			types.Uint64,
			types.Uintptr,
			types.Float32,
			types.Float64,
			types.String:
			return true
		}
	}

	return false
}

// single line summary for logs and test messages.
func DescribeType(t types.Type) string {
	if t == nil {
		return "<nil>"
	}

	model := InspectType(t)

	return fmt.Sprintf(
		"%s kind=%d comparable=%t nilable=%t ordered=%t",
		model.Qualified,
		model.Kind,
		model.Comparable,
		model.Nilable,
		model.Ordered,
	)
}
