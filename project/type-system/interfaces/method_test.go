package interfaces

import "testing"

func TestMethodSetHas(t *testing.T) {
	s := MethodSet{Methods: []Method{{Name: "Read", Signature: "func([]byte)(int,error)"}}}
	if !s.Has("Read") || s.Has("Write") {
		t.Fatal("unexpected has result")
	}
}
