package typechecker

import "testing"

func TestTypeInfoNil(t *testing.T) {
	ti := TypeInfo{}
	if ti.Type != nil {
		t.Fatalf("%#v", ti)
	}
}
