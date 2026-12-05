package core

import (
    "reflect"
    "testing"
)

type capabilityUserFields struct {
    Users []struct{} `json:"users,omitempty"`
}

func TestInboundUserCapabilityFromOptions(t *testing.T) {
    // Synthetic option shape demonstrates the mechanism without registering a
    // real protocol or teaching the panel another protocol name.
    cases := []struct {
        name string
        options any
        want bool
    }{
        {"direct", capabilityUserFields{}, true},
        {"embedded", struct{ capabilityUserFields }{}, true},
        {"named child", struct{ Child capabilityUserFields `json:"handshake"` }{}, false},
        {"ignored", struct{ capabilityUserFields `json:"-"` }{}, false},
        {"omitted", struct{ capabilityUserFields `schema:"omit"` }{}, false},
        {"not list", struct{ Users string `json:"users"` }{}, false},
        {"missing", struct{ Tag string `json:"tag"` }{}, false},
    }
    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            if got := optionsHaveUsers(reflect.TypeOf(tc.options)); got != tc.want {
                t.Fatalf("users = %v, want %v", got, tc.want)
            }
        })
    }
}

func TestInboundUserCapabilityNativeRegistry(t *testing.T) {
    native := NewCore()
    for _, typ := range []string{"vless", "mixed", "snell", "mieru", "naive"} {
        if !native.InboundHasUsers(typ) {
            t.Errorf("registered %s user field was not found", typ)
        }
    }
    for _, typ := range []string{"direct", "tun", "not-a-registered-inbound"} {
        if native.InboundHasUsers(typ) {
            t.Errorf("%s was incorrectly identified as user-bearing", typ)
        }
    }
    var absent *Core
    if !absent.InboundHasUsers("vless") || absent.InboundHasUsers("tun") {
        t.Error("pre-start registry differs from the native registry")
    }
}
