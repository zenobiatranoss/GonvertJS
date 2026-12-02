package reflection

// MethodInfo describes a method for reflection.
type MethodInfo struct {
	Name     string
	Type     string
	Pointer  bool
	Exported bool
}
