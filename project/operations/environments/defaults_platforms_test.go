package environments

import "testing"

func TestDefaultsPlatforms(t *testing.T) {
	for _, e := range DefaultEnvironments() {
		if e.Platform == "" {
			t.Fatalf("%#v", e)
		}
	}
}
