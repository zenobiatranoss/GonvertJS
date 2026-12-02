package internal

import "testing"

func TestArtifactData(t *testing.T) {
	a := Artifact{Data: []byte("x")}
	if string(a.Data) != "x" {
		t.Fatalf("%#v", a)
	}
}
