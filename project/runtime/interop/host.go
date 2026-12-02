package interop

// Host identifies a JavaScript host environment.
type Host string

const (
	HostNode    Host = "node"
	HostBrowser Host = "browser"
	HostDeno    Host = "deno"
)
