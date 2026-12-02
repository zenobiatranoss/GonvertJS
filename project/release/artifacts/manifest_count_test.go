package artifacts

import "testing"

func TestManifestCount(t *testing.T) {
	var m Manifest
	m.Add(Artifact{})
	if m.Count() != 1 {
		t.Fatal(m.Count())
	}
}
