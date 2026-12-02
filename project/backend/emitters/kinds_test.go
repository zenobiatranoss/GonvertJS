package emitters

import "testing"

func TestKinds(t *testing.T) {
	kinds := []string{KindFuncDecl, KindCallExpr, KindAssign, KindIf, KindFor, KindSwitch}
	for _, k := range kinds {
		if k == "" {
			t.Fatal("empty")
		}
	}
}
