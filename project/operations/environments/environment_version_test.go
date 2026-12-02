package environments

import "testing"

func TestEnvironmentVersion2(t *testing.T) {
	e := Environment{Version: "1"}
	if e.Version != "1" {
		t.Fatalf("%#v", e)
	}
}
