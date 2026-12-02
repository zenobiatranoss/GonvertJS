package values

// Converter converts between Go and runtime representations.
type Converter interface {
	ToRuntime(input any) (BoxedValue, error)
	FromRuntime(input BoxedValue) (any, error)
}
