package packages

import "testing"

func TestBuildMatrix(t *testing.T) {
	m := BuildMatrix([]PackageStatus{{Name: "fmt", Status: StatusSupported}})
	if len(m) != 1 || !m[0].Shim {
		t.Fatalf("%#v", m)
	}
}
