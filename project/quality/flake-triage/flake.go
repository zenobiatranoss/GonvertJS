package flaketriage

// Flake describes a flaky test.
type Flake struct {
	TestName string
	Reason   string
	Status   string
}
