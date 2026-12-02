package profiles

// Format identifies a profile format.
type Format string

const (
	FormatPprof Format = "pprof"
	FormatJSON  Format = "json"
	FormatText  Format = "text"
)
