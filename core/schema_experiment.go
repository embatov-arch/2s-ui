package core

import (
	"fmt"
	"reflect"

	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/schema"
)

// NativeSchema uses the same registries as the embedded runtime. No core
// startup, database access, or protocol-specific field mapping is needed.
func (c *Core) NativeSchema(section string) ([]byte, error) {
	var t reflect.Type
	switch section {
	case "inbound":
		t = reflect.TypeFor[option.Inbound]()
	case "outbound":
		t = reflect.TypeFor[option.Outbound]()
	case "dns-server":
		t = reflect.TypeFor[option.DNSServerOptions]()
	case "config":
		t = reflect.TypeFor[option.Options]()
	case "endpoint":
		t = reflect.TypeFor[option.Endpoint]()
	case "service":
		t = reflect.TypeFor[option.Service]()
	case "dns":
		t = reflect.TypeFor[option.DNSOptions]()
	case "dns-rule":
		t = reflect.TypeFor[option.DNSRule]()
	case "dns-match":
		t = reflect.TypeFor[option.RawDefaultDNSRule]()
	case "route":
		t = reflect.TypeFor[option.RouteOptions]()
	case "route-rule":
		t = reflect.TypeFor[option.Rule]()
	case "route-match":
		t = reflect.TypeFor[option.RawDefaultRule]()
	case "rule-set":
		t = reflect.TypeFor[option.RuleSet]()
	case "experimental":
		t = reflect.TypeFor[option.ExperimentalOptions]()
	case "clash-api":
		t = reflect.TypeFor[option.ClashAPIOptions]()
	case "certificate-provider":
		t = reflect.TypeFor[option.CertificateProvider]()
	case "http-client":
		t = reflect.TypeFor[option.HTTPClient]()
	case "tls-server":
		t = reflect.TypeFor[option.InboundTLSOptions]()
	case "tls-client":
		t = reflect.TypeFor[option.OutboundTLSOptions]()
	default:
		return nil, fmt.Errorf("unsupported schema section %q", section)
	}
	return schema.Generate(c.GetCtx(), t)
}
