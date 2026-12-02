package maintenance

import "testing"

func TestTaskHasOwnerField(t *testing.T) {
	if !(Task{Owner: "o"}).HasOwnerField() {
		t.Fatal("expected")
	}
}
