package linters

import "testing"

type noopLinter struct{}

func (noopLinter) Name() string       { return "noop" }
func (noopLinter) Run([]string) error { return nil }

func TestLinter(t *testing.T) {
	var l Linter = noopLinter{}
	if l.Name() != "noop" {
		t.Fatalf("got %q", l.Name())
	}
	if err := l.Run(nil); err != nil {
		t.Fatal(err)
	}
}
