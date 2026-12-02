package typechecker

import (
	"go/types"
	"testing"
)

func TestTypeInfo(t *testing.T) {
	ti := TypeInfo{Type: types.Typ[types.Int]}
	if ti.Type == nil {
		t.Fatal("nil")
	}
}
