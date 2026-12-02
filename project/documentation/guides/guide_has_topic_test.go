package guides

import "testing"

func TestGuideHasTopic(t *testing.T) {
	if !(Guide{Topic: "t"}).HasTopic() {
		t.Fatal("expected")
	}
}
