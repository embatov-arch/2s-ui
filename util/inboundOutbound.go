package util

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/shenaba/2s-ui/database/model"
)

// PrepareInboundOutbound builds the structured client half of a listener.
// This shared operation does not expand addresses, assign tags or resolve detours.
func PrepareInboundOutbound(configs map[string]interface{}, inData *model.Inbound) (map[string]interface{}, error) {
	var err error
	if len(inData.OutJson) < 5 {
		return nil, nil
	}
	var outbound map[string]interface{}
	err = json.Unmarshal(inData.OutJson, &outbound)
	if err != nil {
		return nil, err
	}
	// A client half with no protocol: FillOutJson empties a ShadowTLS v1/v2
	// one down to its tls block, there being no client config the panel
	// can generate for those. Served anyway it is an outbound with no type,
	// and sing-box refuses the whole subscription over it.
	if protocol, _ := outbound["type"].(string); protocol == "" {
		return nil, nil
	}
	// Stored out_json may predate the server-only-field filter (#51), and
	// the SNI being trimmed with a blank one dropped.
	if outTlsBase, ok := outbound["tls"].(map[string]interface{}); ok {
		StripServerTlsFields(outTlsBase)
		NormalizeTlsServerName(outTlsBase)
	}
	// Stored out_json may also predate dropping uTLS from QUIC protocols,
	// which a sing-box client refuses outright on them.
	StripQuicOutboundTls(outbound)
	// Stored out_json may predate the IPv6 normalisation in FillOutJson and
	// still hold a bracketed literal, which sing-box would resolve as a
	// domain name (#1220). It is only rewritten when the inbound is saved.
	if server, ok := outbound["server"].(string); ok {
		outbound["server"] = NormalizeHost(server)
	}
	protocol, _ := outbound["type"].(string)

	if protocol == "naive" && inData.NodeId == nil {
		var options map[string]interface{}
		if json.Unmarshal(inData.Options, &options) == nil && options != nil {
			naiveOut(&outbound, options)
		}
	}

	// Shadowsocks
	if protocol == "shadowsocks" {
		var userPass []string
		var inbOptions map[string]interface{}
		err = json.Unmarshal(inData.Options, &inbOptions)
		if err != nil {
			return nil, err
		}
		method, _ := inbOptions["method"].(string)
		if strings.HasPrefix(method, "2022") {
			inbPass, _ := inbOptions["password"].(string)
			userPass = append(userPass, inbPass)
		}
		// Read in one guarded step. The chained form this replaces looked
		// harmless but was not: the inner assertion sat in single-value
		// context, so a client config missing the method's key -- after an
		// inbound was switched from aes-128-gcm to 2022-blake3-*, say --
		// panicked and took the whole subscription request down with it.
		// The comma-ok in `pass, _ :=` only ever covered the outer .(string).
		var pass string
		if cfg, ok := configs[ShadowsocksClientConfigKey(method)].(map[string]interface{}); ok {
			pass, _ = cfg["password"].(string)
		}
		userPass = append(userPass, pass)
		outbound["password"] = strings.Join(userPass, ":")

		// A shadowsocks listener restricted to one network can only carry
		// that network, and "network" is an outbound option too -- so the
		// restriction belongs in the client config rather than being left
		// for the client to discover by timing out. It also feeds the Clash
		// converter's udp decision, which has no other way to learn what
		// the inbound actually listens on. An explicit out_json value is
		// the operator's own override and wins.
		if _, set := outbound["network"]; !set {
			if network, ok := inbOptions["network"].(string); ok && network != "" {
				outbound["network"] = network
			}
		}
	} else { // Other protocols
		config, _ := configs[protocol].(map[string]interface{})
		for key, value := range config {
			if key == "name" || key == "alterId" {
				continue
			}
			if key == "flow" {
				// A replica has no local TLS foreign key. Its client-side TLS
				// snapshot is the authority for Vision eligibility.
				if inData.TlsId == 0 {
					tls, _ := outbound["tls"].(map[string]interface{})
					if inData.NodeId == nil || !AsBool(tls["enabled"]) {
						continue
					}
				}
				if tr, ok := outbound["transport"].(map[string]interface{}); ok {
					if transportType, _ := tr["type"].(string); transportType != "" {
						continue
					}
				}
			}
			outbound[key] = value
		}
		// mieru logs in as a named user: the client's name is the
		// username, which the generic copy above skips with every other
		// "name" key.
		if protocol == "mieru" {
			if name, _ := config["name"].(string); name != "" {
				outbound["username"] = name
			}
		}
	}

	// Stored out_json may predate the SNI shadowTlsOut now writes, and it
	// is only rewritten when the inbound is saved.
	if protocol == "shadowtls" {
		if outTls, ok := outbound["tls"].(map[string]interface{}); ok {
			if sni, _ := outTls["server_name"].(string); sni == "" {
				var inbOptions map[string]interface{}
				if json.Unmarshal(inData.Options, &inbOptions) == nil {
					if name := ShadowTlsServerName(inbOptions); name != "" {
						outTls["server_name"] = name
					}
				}
			}
		}
	}
	return outbound, nil
}

func ApplyOutboundDefaultHost(out map[string]interface{}) {
	tls, _ := out["tls"].(map[string]interface{})
	transport, _ := out["transport"].(map[string]interface{})
	if host := DefaultTransportHost(transport, tls); host != "" {
		out["transport"] = SetTransportHost(transport, host)
	}
}

func SplitMixedOutbound(protocol string, out map[string]interface{}) []map[string]interface{} {
	if protocol != "mixed" {
		return []map[string]interface{}{out}
	}
	socksOut := make(map[string]interface{}, 1)
	httpOut := make(map[string]interface{}, 1)
	for key, value := range out {
		socksOut[key] = value
		httpOut[key] = value
	}
	socksOut["type"] = "socks"
	httpOut["type"] = "http"
	socksOut["tag"] = fmt.Sprintf("%s-socks", out["tag"])
	httpOut["tag"] = fmt.Sprintf("%s-http", out["tag"])
	return []map[string]interface{}{socksOut, httpOut}
}
