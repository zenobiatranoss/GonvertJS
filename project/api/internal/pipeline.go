package internal

// Pipeline executes compiler stages.
type Pipeline interface {
	Run() error
}
