package integration_test

import "testing"

func TestNetFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"net"
)

func main() {
	fmt.Println("sizes", net.IPv4len, net.IPv6len)
	fmt.Println("flags", net.FlagUp, net.FlagBroadcast, net.FlagLoopback, net.FlagMulticast, net.FlagPointToPoint, net.FlagRunning)

	var addr net.Addr
	var conn net.Conn
	var listener net.Listener
	var packet net.PacketConn
	var ipNet net.IPNet
	var tcp net.TCPAddr
	var udp net.UDPAddr
	var unix net.UnixAddr
	var dialer net.Dialer
	var resolver net.Resolver
	var hardware net.HardwareAddr
	var flags net.Flags
	fmt.Println("interfaces", addr == nil, conn == nil, listener == nil, packet == nil)
	fmt.Printf("types %T %T %T %T %T %T %T %T %T %T\n", ipNet, tcp, udp, unix, dialer, resolver, hardware, flags, net.IPAddr{}, net.OpError{})
	fmt.Println("zero", flags == 0, len(hardware) == 0)

	fmt.Println("parse", net.ParseIP("192.168.1.2").String(), net.ParseIP("not-an-ip") == nil)
	fmt.Println("cidr", net.IPv4Mask(255, 255, 255, 0).String(), net.CIDRMask(24, 32).String())
}`)
}
