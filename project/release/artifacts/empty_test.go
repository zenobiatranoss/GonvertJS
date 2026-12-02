package artifacts

import "testing"

func TestManifestEmptyMethod(t *testing.T) {
	var m Manifest
	if !m.Empty() {
		t.Fatal("expected")
	}
}
