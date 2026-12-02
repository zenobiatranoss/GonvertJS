package lowering

import "testing"

func TestResultHasPassName(t *testing.T) {
	if !(Result{PassName: "p"}).HasPassName() {
		t.Fatal("expected")
	}
}
