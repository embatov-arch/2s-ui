//go:build with_openconnect

package core

import (
	"github.com/sagernet/sing-box/dns"
	"github.com/sagernet/sing-box/protocol/openconnect"
)

func registerOpenConnectDNSTransport(registry *dns.TransportRegistry) {
	openconnect.RegisterDNSTransport(registry)
}
