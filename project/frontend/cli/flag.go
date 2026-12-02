package cli

// Flag describes a CLI flag.
type Flag struct {
	Name        string
	Description string
	Default     string
	Required    bool
}
