package codegen

// Emitter emits JavaScript source from a compiled unit.
type Emitter interface {
	Emit(unit Unit) ([]byte, error)
}
