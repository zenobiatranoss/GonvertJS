package artifacts

import "testing"

func TestManifestAdd(t *testing.T) {
	var m Manifest
	m.Add(Artifact{Name: "n"})
	if m.List()[0].Name != "n" {
		t.Fatalf("%#v", m.List())
	}
}
