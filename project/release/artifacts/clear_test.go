package artifacts

import "testing"

func TestManifestClear(t *testing.T) {
	var m Manifest
	m.Add(Artifact{})
	m.Clear()
	if m.Count() != 0 {
		t.Fatal(m.Count())
	}
}
