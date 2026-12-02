package versioning

import "testing"

func TestVersionHasMajor(t *testing.T) {
	if !(Version{Major: 1}).HasMajor() {
		t.Fatal("expected")
	}
}
