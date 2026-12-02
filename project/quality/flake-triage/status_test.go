package flaketriage

import "testing"

func TestStatuses(t *testing.T) {
	ss := []Status{StatusOpen, StatusInvestigating, StatusFixed, StatusIgnored}
	for _, s := range ss {
		if s == "" {
			t.Fatal("empty")
		}
	}
}
