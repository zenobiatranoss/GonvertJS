package hooks

// DefaultHooks returns common hooks.
func DefaultHooks() []Hook {
	return []Hook{{Name: "pre-commit", Event: "pre-commit", Command: "go test ./project/..."}}
}
