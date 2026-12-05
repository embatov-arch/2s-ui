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
	case "tls-server":
		t = reflect.TypeFor[option.InboundTLSOptions]()
	case "tls-client":
		t = reflect.TypeFor[option.OutboundTLSOptions]()
	default:
		return nil, fmt.Errorf("unsupported schema section %q", section)
	}
	return schema.Generate(c.GetCtx(), t)
}
