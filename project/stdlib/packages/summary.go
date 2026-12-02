package packages

// Summarize counts package statuses.
func Summarize(items []PackageStatus) Report {
	var r Report
	for _, item := range items {
		switch item.Status {
		case StatusSupported:
			r.Supported++
		case StatusPartial:
			r.Partial++
		case StatusUnsupported:
			r.Unsupported++
		}
	}
	return r
}
