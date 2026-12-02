package artifacts

import "testing"

func TestManifestEmpty(t *testing.T) {
	var m Manifest
	if len(m.List()) != 0 {
		t.Fatal("expected empty")
	}
}
