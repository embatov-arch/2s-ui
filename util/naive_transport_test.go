package util

import (
	"strings"
	"testing"
)

func TestUnifiedNaiveTransport(t *testing.T) {
	cases := []struct {
		network    string
		clientQUIC bool
		wantQUIC   bool
	}{
		{"tcp", true, false},
		{"udp", false, true},
		{"", false, false},
		{"", true, true},
	}

	for _, c := range cases {
		in := map[string]interface{}{
			"network":                 c.network,
			"quic_congestion_control": "bbr",
		}
		out := map[string]interface{}{
			"type":                    "naive",
			"quic":                    c.clientQUIC,
			"quic_congestion_control": "cubic",
		}

		naiveOut(&out, in)

		if out["quic"] != c.wantQUIC {
			t.Fatal("Incorrect transport")
		}
		if out["quic_congestion_control"] != "cubic" {
			t.Fatal("Client congestion control overwritten")
		}

		links := naiveLink(
			map[string]interface{}{
				"username": "u",
				"password": "p",
			},
			out,
			[]map[string]interface{}{
				{"server": "one.example", "server_port": float64(443)},
				{"server": "two.example", "server_port": float64(8443)},
			},
		)

		if len(links) != 2 {
			t.Fatal("Incorrect link count")
		}

		scheme := "naive+https://"
		if c.wantQUIC {
			scheme = "naive+quic://"
		}

		for i, link := range links {
			if !strings.HasPrefix(link, scheme) {
				t.Fatal("Incorrect scheme")
			}
			parsed, _, err := GetOutbound(link, i)
			if err != nil {
				t.Fatal(err)
			}
			if ((*parsed)["quic"] == true) != c.wantQUIC {
				t.Fatal("URI and JSON disagree")
			}
		}
	}
}
