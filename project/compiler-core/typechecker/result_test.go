package typechecker

import (
	"go/types"
	"testing"
)

func TestInfo(t *testing.T) {
	i := Info{Types: map[string]types.TypeAndValue{"x": {}}}
	if i.Types == nil {
		t.Fatal("nil")
	}
}
