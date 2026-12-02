package linters

// Linter checks project files.
type Linter interface {
	Name() string
	Run(paths []string) error
}
