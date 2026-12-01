package service

import (
	"encoding/json"
	"testing"

	"github.com/shenaba/2s-ui/database/model"
)

func TestBuildDirectNodeOutbound(t *testing.T) {
	nodeId := uint(1)
	in := &model.Inbound{Type: "hysteria2", Tag: "hy2", NodeId: &nodeId,
		Options: json.RawMessage(`{"listen_port":8443}`),
		Addrs:   json.RawMessage(`[{"server":"relay.example","server_port":9443,"tls":{"server_name":"relay.example"}}]`),
		OutJson: json.RawMessage(`{"type":"hysteria2","tag":"hy2","server":"origin.example","server_port":8443,"obfs":{"type":"salamander","password":"obfs-secret"},"tls":{"enabled":true,"server_name":"origin.example"},"detour":"relay"}`)}
	cfg := map[string]interface{}{"hysteria2": map[string]interface{}{"password": "client-secret"}}
	outs, err := buildDirectNodeOutbounds("node", in, cfg)
	if err != nil || len(outs) != 1 {
		t.Fatalf("build: %v", err)
	}
	out := outs[0]
	if out["server"] != "origin.example" || out["server_port"] != float64(8443) || out["password"] != "client-secret" || out["tag"] != "node / hy2" {
		t.Fatalf("wrong direct outbound")
	}
	if out["detour"] != nil || out["tls"].(map[string]interface{})["server_name"] != "origin.example" || out["obfs"].(map[string]interface{})["password"] != "obfs-secret" {
		t.Fatal("incorrect TLS, obfs or detour")
	}
	if _, err := buildDirectNodeOutbounds("node", in, map[string]interface{}{}); err == nil {
		t.Fatal("accepted missing client credentials")
	}
	if string(in.Addrs) != `[{"server":"relay.example","server_port":9443,"tls":{"server_name":"relay.example"}}]` {
		t.Fatal("mutated inbound addresses")
	}
}

func TestBuildDirectNodeOutboundNativeOptions(t *testing.T) {
	nodeId := uint(1)
	tests := []struct{ name, protocol, options, out, config, key, value string }{
		{"naive", "naive", `{"listen_port":443}`, `{"type":"naive","server":"origin.example","server_port":443,"quic":true,"quic_congestion_control":"bbr","tls":{"enabled":true,"server_name":"origin.example"}}`, `{"naive":{"username":"node-user","password":"node-pass"}}`, "quic_congestion_control", "bbr"},
		{"ss2022", "shadowsocks", `{"method":"2022-blake3-aes-128-gcm","password":"server-key","network":"udp"}`, `{"type":"shadowsocks","server":"origin.example","server_port":443,"method":"2022-blake3-aes-128-gcm"}`, `{"shadowsocks16":{"password":"client-key"}}`, "password", "server-key:client-key"},
		{"vision", "vless", `{"listen_port":443}`, `{"type":"vless","server":"origin.example","server_port":443,"tls":{"enabled":true,"server_name":"origin.example"}}`, `{"vless":{"uuid":"11111111-2222-3333-4444-555555555555","flow":"xtls-rprx-vision"}}`, "flow", "xtls-rprx-vision"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := &model.Inbound{Type: tt.protocol, Tag: tt.name, NodeId: &nodeId, Options: json.RawMessage(tt.options), OutJson: json.RawMessage(tt.out), Addrs: json.RawMessage(`[{"server":"relay.example","server_port":444}]`)}
			var cfg map[string]interface{}
			if err := json.Unmarshal([]byte(tt.config), &cfg); err != nil {
				t.Fatal(err)
			}
			outs, err := buildDirectNodeOutbounds("node", in, cfg)
			if err != nil || len(outs) != 1 {
				t.Fatalf("build: %v", err)
			}
			if outs[0][tt.key] != tt.value || outs[0]["server"] != "origin.example" {
				t.Fatal("lost direct protocol settings")
			}
		})
	}
}
