package packages

// SupportStatus describes stdlib package support status.
type SupportStatus string

const (
	StatusSupported   SupportStatus = "supported"
	StatusPartial     SupportStatus = "partial"
	StatusUnsupported SupportStatus = "unsupported"
)

// PackageStatus describes support for a stdlib package.
type PackageStatus struct {
	Name   string
	Status SupportStatus
	Notes  string
}
