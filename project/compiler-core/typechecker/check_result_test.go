package typechecker

import "testing"

func TestCheckResult(t *testing.T) {
	r := CheckResult{Diagnostics: []Diagnostic{{}}}
	if len(r.Diagnostics) != 1 {
		t.Fatalf("%#v", r)
	}
}
