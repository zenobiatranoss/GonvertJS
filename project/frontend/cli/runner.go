package cli

// Runner executes a CLI command.
type Runner interface {
	Run(args []string) error
}
