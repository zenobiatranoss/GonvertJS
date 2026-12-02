package values

import "testing"

func TestBoxHasConcrete(t *testing.T) {
	if !(BoxedValue{Concrete: 1}).HasConcrete() {
		t.Fatal("expected")
	}
}
