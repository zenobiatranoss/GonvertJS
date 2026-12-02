package golden

// Runner executes golden cases.
type Runner interface {
	Run(cases []Case) error
}
