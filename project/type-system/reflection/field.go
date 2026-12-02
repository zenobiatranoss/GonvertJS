package reflection

// FieldInfo describes a struct field for reflection.
type FieldInfo struct {
	Name      string
	Type      string
	Tag       string
	Anonymous bool
	Exported  bool
}
