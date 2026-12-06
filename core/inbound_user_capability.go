package core

import (
    "reflect"
    "strings"
    "sync"

    "github.com/sagernet/sing-box/option"
    "github.com/sagernet/sing/common/auth"
    "github.com/sagernet/sing/service"
)

var fallbackInboundOptions = sync.OnceValue(InboundRegistry)

// InboundHasUsers reads the JSON shape of the option type the embedded core
// actually registered. It does not construct an inbound, start a listener,
// generate credentials, or infer capabilities from protocol names.
// A nil Core is supported for service tests and pre-start code; in that case
// use the identical native registry factory, without starting the core.
func (c *Core) InboundHasUsers(inboundType string) bool {
    var registry option.InboundOptionsRegistry
    if c == nil || c.GetCtx() == nil {
        registry = fallbackInboundOptions()
    } else {
        registry = service.FromContext[option.InboundOptionsRegistry](c.GetCtx())
    }
    if registry == nil {
        return false
    }
    options, ok := registry.CreateOptions(inboundType)
    return ok && optionsHaveUsers(reflect.TypeOf(options))
}

// Embedded, unnamed JSON structs are flattened by the native options.
// Named child objects are not: e.g. a users key in a nested handshake must
// not make the listener itself a per-client user carrier.
func optionsHaveUsers(t reflect.Type) bool {
    return optionsUserField(t, func(kind reflect.Type) bool {
        for kind.Kind() == reflect.Pointer { kind = kind.Elem() }
        return kind.Kind() == reflect.Slice || kind.Kind() == reflect.Array
    })
}

func optionsUserField(t reflect.Type, accepts func(reflect.Type) bool) bool {
    seen := make(map[reflect.Type]bool)
    var visit func(reflect.Type) bool
    visit = func(t reflect.Type) bool {
        for t != nil && t.Kind() == reflect.Pointer {
            t = t.Elem()
        }
        if t == nil || t.Kind() != reflect.Struct || seen[t] {
            return false
        }
        seen[t] = true
        for i := 0; i < t.NumField(); i++ {
            field := t.Field(i)
            name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
            if name == "-" || field.Tag.Get("schema") == "omit" {
                continue
            }
            if field.IsExported() && name == "users" {
                return accepts(field.Type)
            }
            if field.Anonymous && name == "" && visit(field.Type) {
                return true
            }
        }
        return false
    }
    return visit(t)
}

var fallbackEndpointOptions = sync.OnceValue(EndpointRegistry)

// EndpointHasPasswordUsers uses the native registry, not protocol names.
func (c *Core) EndpointHasPasswordUsers(endpointType string) bool {
    var registry option.EndpointOptionsRegistry
    if c == nil || c.GetCtx() == nil {
        registry = fallbackEndpointOptions()
    } else {
        registry = service.FromContext[option.EndpointOptionsRegistry](c.GetCtx())
    }
    if registry == nil { return false }
    options, ok := registry.CreateOptions(endpointType)
    return ok && optionsUserField(reflect.TypeOf(options), func(kind reflect.Type) bool {
        return kind == reflect.TypeFor[[]auth.User]()
    })
}
