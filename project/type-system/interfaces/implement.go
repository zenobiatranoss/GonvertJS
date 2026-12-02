package interfaces

// Implementation reports an implementation relationship.
type Implementation struct {
	Concrete  string
	Interface string
	Result    SatisfactionResult
}
