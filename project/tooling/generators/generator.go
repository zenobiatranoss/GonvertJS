package generators

// Generator generates project artifacts.
type Generator interface {
	Name() string
	Run() error
}
