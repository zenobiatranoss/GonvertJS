package internal

// Stage identifies a compiler pipeline stage.
type Stage string

const (
	StageParse   Stage = "parse"
	StageCheck   Stage = "check"
	StageLower   Stage = "lower"
	StageEmit    Stage = "emit"
	StageRuntime Stage = "runtime"
)
