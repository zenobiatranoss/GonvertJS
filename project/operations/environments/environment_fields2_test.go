package environments

import "testing"

func TestEnvironmentVersion(t *testing.T) {
	e := Environment{Version: "v"}
	if e.Version != "v" {
		t.Fatalf("%#v", e)
	}
}
