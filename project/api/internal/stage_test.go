package internal

import "testing"

func TestStages(t *testing.T) {
	stages := []Stage{StageParse, StageCheck, StageLower, StageEmit, StageRuntime}
	seen := map[Stage]bool{}
	for _, s := range stages {
		if s == "" || seen[s] {
			t.Fatalf("invalid stage %q", s)
		}
		seen[s] = true
	}
}
