package emitters

import "testing"

type kEmitter struct{}

func (kEmitter) Kind() string { return "x" }
func TestEmitterKind(t *testing.T) {
	var e NodeEmitter = kEmitter{}
	if e.Kind() != "x" {
		t.Fatal(e.Kind())
	}
}
