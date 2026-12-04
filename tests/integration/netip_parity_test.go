package integration_test

import "testing"

func TestNetipBasicParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"net/netip"
)

func main() {
	a, err := netip.ParseAddr("1.2.3.4")
	fmt.Println(a.String(), a.Is4(), a.Is6(), err)

	a6, err := netip.ParseAddr("2001:db8::1")
	fmt.Println(a6.String(), a6.Is6(), err)

	p, err := netip.ParsePrefix("10.0.0.0/8")
	fmt.Println(p.String(), p.Contains(netip.MustParseAddr("10.1.2.3")), p.Contains(netip.MustParseAddr("11.0.0.1")), err)

	ap, err := netip.ParseAddrPort("127.0.0.1:8080")
	fmt.Println(ap.String(), ap.Addr().IsLoopback(), ap.Port(), err)
}
`)
}
