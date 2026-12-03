package model

import (
	"encoding/json"
	"testing"
)

func TestNativeInlineTLSRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
		dst  interface {
			UnmarshalJSON([]byte) error
			MarshalJSON() ([]byte, error)
		}
	}{
		{
			"service",
			`{"type":"api","tag":"test","tls":{"enabled":true,"certificate_path":"/inline.pem"}}`,
			&Service{},
		},
		{
			"endpoint",
			`{"type":"openvpn-server","tag":"test","tls":{"certificate_path":"/inline.pem"}}`,
			&Endpoint{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.dst.UnmarshalJSON([]byte(tc.data)); err != nil {
				t.Fatal(err)
			}
			raw, err := tc.dst.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			var result struct {
				TLS struct {
					CertificatePath string `json:"certificate_path"`
				} `json:"tls"`
			}
			if err := json.Unmarshal(raw, &result); err != nil {
				t.Fatal(err)
			}
			if result.TLS.CertificatePath != "/inline.pem" {
				t.Fatal("inline TLS lost:", string(raw))
			}
		})
	}
}

func TestNativeServiceTLSPrecedence(t *testing.T) {
	s := Service{
		Type:  "api",
		Tag:   "test",
		TlsId: 1,
		Tls: &Tls{
			Server: json.RawMessage(`{"enabled":true,"certificate_path":"/template.pem"}`),
		},
		Options: json.RawMessage(`{"tls":{"certificate_path":"/inline.pem"}}`),
	}
	raw, err := s.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		TLS struct {
			CertificatePath string `json:"certificate_path"`
		} `json:"tls"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	if result.TLS.CertificatePath != "/template.pem" {
		t.Fatal("TLS template must take precedence:", string(raw))
	}
}
