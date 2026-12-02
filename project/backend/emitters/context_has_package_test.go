package emitters

import "testing"

func TestContextHasPackageName(t *testing.T) {
	if !(Context{PackageName: "p"}).HasPackageName() {
		t.Fatal("expected")
	}
}
