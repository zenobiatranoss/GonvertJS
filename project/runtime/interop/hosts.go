package interop

// Hosts returns supported host names.
func Hosts() []Host {
	return []Host{HostBrowser, HostNode, HostDeno}
}
