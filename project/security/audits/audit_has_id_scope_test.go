package audits

import "testing"

func TestAuditHasIDScope(t *testing.T) {
	if !(Audit{ID: "i", Scope: "s"}).HasIDScope() {
		t.Fatal("expected")
	}
}
