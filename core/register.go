package core

import (
	suiAnytls "github.com/shenaba/2s-ui/core/protocol/anytls"
	suiHysteria "github.com/shenaba/2s-ui/core/protocol/hysteria"
	suiHysteria2 "github.com/shenaba/2s-ui/core/protocol/hysteria2"
	suiMieru "github.com/shenaba/2s-ui/core/protocol/mieru"
	suiNaive "github.com/shenaba/2s-ui/core/protocol/naive"
	suiTrojan "github.com/shenaba/2s-ui/core/protocol/trojan"
	suiTuic "github.com/shenaba/2s-ui/core/protocol/tuic"
	suiVless "github.com/shenaba/2s-ui/core/protocol/vless"
	suiVmess "github.com/shenaba/2s-ui/core/protocol/vmess"

	"github.com/sagernet/sing-box/adapter/certificate"
	"github.com/sagernet/sing-box/adapter/endpoint"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/adapter/service"
	"github.com/sagernet/sing-box/dns"
	"github.com/sagernet/sing-box/dns/transport/dhcp"
	"github.com/sagernet/sing-box/dns/transport/quic"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/protocol/hysteria"
	"github.com/sagernet/sing-box/protocol/hysteria2"
	"github.com/sagernet/sing-box/protocol/tuic"
	"github.com/sagernet/sing-box/protocol/wireguard"
	"github.com/sagernet/sing-box/service/ccm"
	"github.com/sagernet/sing-box/service/ocm"
	_ "github.com/sagernet/sing-box/transport/v2rayquic"
)

// Start with the upstream registry and override only protocols
// requiring panel-specific extensions.
func InboundRegistry() *inbound.Registry {
	registry := include.InboundRegistry()

	suiAnytls.RegisterInbound(registry)
	suiHysteria.RegisterInbound(registry)
	suiHysteria2.RegisterInbound(registry)
	suiMieru.RegisterInbound(registry)
	suiNaive.RegisterInbound(registry)
	suiTrojan.RegisterInbound(registry)
	suiTuic.RegisterInbound(registry)
	suiVless.RegisterInbound(registry)
	suiVmess.RegisterInbound(registry)

	return registry
}

func OutboundRegistry() *outbound.Registry {
	registry := include.OutboundRegistry()

	// Preserve the panel's unconditional QUIC support.
	hysteria.RegisterOutbound(registry)
	hysteria2.RegisterOutbound(registry)
	tuic.RegisterOutbound(registry)

	return registry
}

func EndpointRegistry() *endpoint.Registry {
	registry := include.EndpointRegistry()

	// The panel has historically included WireGuard unconditionally.
	wireguard.RegisterEndpoint(registry)

	return registry
}

func DNSTransportRegistry() *dns.TransportRegistry {
	registry := include.DNSTransportRegistry()

	// Preserve transports previously available without extra build tags.
	dhcp.RegisterTransport(registry)
	quic.RegisterTransport(registry)
	quic.RegisterHTTP3Transport(registry)

	return registry
}

func ServiceRegistry() *service.Registry {
	registry := include.ServiceRegistry()

	ccm.RegisterService(registry)
	ocm.RegisterService(registry)
	hysteria2.RegisterRealmService(registry)

	return registry
}

func CertificateProviderRegistry() *certificate.Registry {
	return include.CertificateProviderRegistry()
}
