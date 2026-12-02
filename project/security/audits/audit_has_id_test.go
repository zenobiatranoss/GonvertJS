package audits

import "testing"

func TestAuditHasIDField(t *testing.T) {
	if !(Audit{ID: "A"}).HasIDField() {
		t.Fatal("expected")
	}
}
