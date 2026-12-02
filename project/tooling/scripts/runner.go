package scripts

// Runner executes scripts.
type Runner interface {
	Run(name string, args []string) error
}
