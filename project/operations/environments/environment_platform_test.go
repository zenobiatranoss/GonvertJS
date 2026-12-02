package environments

import "testing"

func TestEnvironmentPlatform(t *testing.T) {
	e := Environment{Platform: "p"}
	if e.Platform != "p" {
		t.Fatalf("%#v", e)
	}
}
