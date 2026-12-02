package internal

// HasStage reports whether artifact has stage.
func (a Artifact) HasStage() bool { return a.Stage != "" }
