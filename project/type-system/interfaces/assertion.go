package interfaces

// Assertion describes an interface assertion operation.
type Assertion struct {
	TargetInterface string
	ConcreteType    string
	TwoValue        bool
}
