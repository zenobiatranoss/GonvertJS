package audits

import "testing"

func TestFindingEmpty(t *testing.T) {
	f := Finding{}
	if f.AuditID != "" {
		t.Fatalf("%#v", f)
	}
}
