package semantics

import (
	"fmt"
	"go/types"
)

// a flattened description of a type, good enough to key a runtime table with.
// not a replacement for go/types: two different types can print the same name.
type Identity struct {
	Name       string
	Underlying string
	Kind       Kind
	Pointer    bool
	Comparable bool
}

// coarse shape of a type, after named types are unwrapped.
type Kind uint8

const (
	// zero value means "no idea", which is also what a nil type resolves to.
	KindInvalid Kind = iota
	KindBasic
	KindNamed
	KindPointer
	KindInterface
	KindSlice
	KindArray
	KindMap
	KindStruct
	KindSignature
	KindChan
)

// walks one level into named and pointer types and fills in an Identity.
// comparable is what the language spec says, not what the runtime can manage.
func Resolve(t types.Type) Identity {
	if t == nil {
		return Identity{Kind: KindInvalid}
	}

	switch value := t.(type) {
	// a named type inherits the look of its underlying type but keeps its own name
	// and is always reported as KindNamed.
	case *types.Named:
		identity := Resolve(value.Underlying())
		identity.Kind = KindNamed
		identity.Name = value.Obj().Name()
		identity.Underlying = value.Underlying().String()
		identity.Comparable = types.Comparable(value)
		return identity

	// pointers are always comparable, whatever they point at. the name gets a star
	// in front; if the element has no usable name, fall back to its full string.
	case *types.Pointer:
		identity := Resolve(value.Elem())
		identity.Pointer = true
		identity.Name = "*" + identity.Name
		if identity.Name == "*" {
			identity.Name = "*" + value.Elem().String()
		}
		identity.Underlying = value.String()
		identity.Kind = KindPointer
		identity.Comparable = true
		return identity

	case *types.Basic:
		return Identity{
			Name:       value.Name(),
			Underlying: value.Name(),
			Kind:       KindBasic,
			Comparable: types.Comparable(value),
		}

	// an interface value can be compared, even though comparing one that holds a
	// slice panics at runtime. the static answer is still yes.
	case *types.Interface:
		return Identity{
			Name:       value.String(),
			Underlying: value.String(),
			Kind:       KindInterface,
			Comparable: true,
		}

	// slices, maps and funcs only compare against nil.
	case *types.Slice:
		return Identity{
			Name:       value.String(),
			Underlying: value.String(),
			Kind:       KindSlice,
			Comparable: false,
		}

	case *types.Array:
		return Identity{
			Name:       value.String(),
			Underlying: value.String(),
			Kind:       KindArray,
			Comparable: types.Comparable(value),
		}

	case *types.Map:
		return Identity{
			Name:       value.String(),
			Underlying: value.String(),
			Kind:       KindMap,
			Comparable: false,
		}

	case *types.Struct:
		return Identity{
			Name:       value.String(),
			Underlying: value.String(),
			Kind:       KindStruct,
			Comparable: types.Comparable(value),
		}

	case *types.Signature:
		return Identity{
			Name:       value.String(),
			Underlying: value.String(),
			Kind:       KindSignature,
			Comparable: false,
		}

	case *types.Chan:
		return Identity{
			Name:       value.String(),
			Underlying: value.String(),
			Kind:       KindChan,
			Comparable: true,
		}

	// tuples, type params and friends: report the printed form and let the type
	// checker decide comparability.
	default:
		return Identity{
			Name:       t.String(),
			Underlying: t.String(),
			Comparable: types.Comparable(t),
		}
	}
}

// the identity's name, nothing else.
func Name(t types.Type) string {
	return Resolve(t).Name
}

// types.Comparable with a nil guard.
func Comparable(t types.Type) bool {
	if t == nil {
		return false
	}
	return types.Comparable(t)
}

// strict identity (same type, not merely assignable). two nils are equal.
func Equal(a, b types.Type) bool {
	if a == nil || b == nil {
		return a == b
	}

	return types.Identical(a, b)
}

// whether `value.(target)` could ever succeed. a non-interface value never can.
func Assertable(value, target types.Type) bool {
	if value == nil || target == nil {
		return false
	}

	iface, ok := value.Underlying().(*types.Interface)
	if !ok {
		return false
	}

	return types.AssertableTo(iface, target)
}

// one line of key=value pairs for debug output and test failures.
func Describe(t types.Type) string {
	if t == nil {
		return "<invalid>"
	}

	identity := Resolve(t)

	return fmt.Sprintf(
		"name=%s kind=%d underlying=%s comparable=%t pointer=%t",
		identity.Name,
		identity.Kind,
		identity.Underlying,
		identity.Comparable,
		identity.Pointer,
	)
}
