//go:build with_openvpn

package core

import (
	"github.com/sagernet/sing-box/dns"
	"github.com/sagernet/sing-box/protocol/openvpn"
)

func registerOpenVPNDNSTransport(registry *dns.TransportRegistry) {
	openvpn.RegisterDNSTransport(registry)
}
