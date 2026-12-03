package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeConfigSchemas(t *testing.T) {
	s := maintenanceEnv(t)

	sections := []string{
		"config",
		"inbound",
		"outbound",
		"dns",
		"dns_server",
		"dns_rule",
		"route",
		"route_rule",
		"rule_set",
		"endpoint",
		"service",
		"certificate_provider",
		"http_client",
		"ntp",
		"tls_server",
		"tls_client",
	}

	for _, section := range sections {
		t.Run(section, func(t *testing.T) {
			raw, err := s.ConfigSchema(section)
			if err != nil {
				t.Fatal(err)
			}
			var schema map[string]json.RawMessage
			if err := json.Unmarshal(raw, &schema); err != nil {
				t.Fatal(err)
			}
			if len(schema) == 0 {
				t.Fatal("empty schema")
			}

			if dir := os.Getenv("SUI_SCHEMA_FIXTURE_DIR"); dir != "" {
				if err := os.WriteFile(
					filepath.Join(dir, section+".json"),
					raw, 0600,
				); err != nil {
					t.Fatal(err)
				}
			}
			t.Logf("%s: %d bytes", section, len(raw))
		})
	}
}
