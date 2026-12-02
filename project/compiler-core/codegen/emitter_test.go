package codegen

import "testing"

type noopEmitter struct{}

func (noopEmitter) Emit(Unit) ([]byte, error) { return []byte("ok"), nil }
func TestEmitter(t *testing.T) {
	var e Emitter = noopEmitter{}
	b, err := e.Emit(Unit{})
	if err != nil || string(b) != "ok" {
		t.Fatalf("%q %v", b, err)
	}
}
