package service

import (
	"encoding/json"
	"testing"

	"github.com/shenaba/2s-ui/database/model"
)

func TestMultiDomainImport(t *testing.T) {
	for _, typ := range []string{
		"hysteria", "hysteria2", "anytls", "naive",
		"tuic", "trojan", "vless", "vmess",
		"http", "socks", "shadowsocks",
	} {
		t.Run(typ, func(t *testing.T) {
			node := model.Inbound{
				Type: typ,
				Addrs: json.RawMessage(`[
					{"server":"relay.example","server_port":8443}
				]`),
				OutJson: json.RawMessage(`{
					"server":"origin.example",
					"server_port":9443,
					"tls":{
						"enabled":true,
						"server_name":"origin.example"
					}
				}`),
			}

			out := map[string]interface{}{
				"type":        typ,
				"server":      "relay.example",
				"server_port": 8443,
				"tls": map[string]interface{}{
					"enabled":     true,
					"server_name": "origin.example",
				},
			}

			if !resolveMultiDomain(
				out, []model.Inbound{node}, "relay.example",
			) {
				t.Fatal("address was not resolved")
			}

			if out["server"] != "origin.example" ||
				out["server_port"] != 9443 {
				t.Fatal("incorrect destination")
			}
		})
	}
}

func TestMultiDomainUnknownNode(t *testing.T) {
	out := map[string]interface{}{
		"type":        "hysteria2",
		"server":      "relay.example",
		"server_port": 8443,
		"tls": map[string]interface{}{
			"enabled":     true,
			"server_name": "unknown.example",
		},
	}

	if resolveMultiDomain(out, nil, "relay.example") {
		t.Fatal("unknown address was rewritten")
	}

	if out["server"] != "relay.example" {
		t.Fatal("original address changed")
	}
}
