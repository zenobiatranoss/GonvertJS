package values

// BoxedValue represents a boxed Go value in JavaScript runtime.
type BoxedValue struct {
	TypeName string
	Concrete any
}
