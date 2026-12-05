package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeSchemaExperiment(t *testing.T) {
	c := NewCore()
	for _, section := range []string{"inbound", "outbound", "dns-server", "tls-server", "tls-client", "config", "endpoint", "service", "dns", "dns-rule", "dns-match", "route", "route-rule", "route-match", "rule-set", "experimental", "clash-api", "certificate-provider", "http-client"} {
		t.Run(section, func(t *testing.T) {
			data, err := c.NativeSchema(section)
			if err != nil {
				t.Fatal(err)
			}
			var root struct {
				Ref  string                     `json:"$ref"`
                OneOf []json.RawMessage `json:"oneOf"`
                AnyOf []json.RawMessage `json:"anyOf"`
                AllOf []json.RawMessage `json:"allOf"`
				Properties map[string]json.RawMessage `json:"properties"`
				Defs map[string]json.RawMessage `json:"$defs"`
			}
			if err := json.Unmarshal(data, &root); err != nil {
				t.Fatal(err)
			}
			if (root.Ref == "" || len(root.Defs) == 0) && len(root.Properties) == 0 && len(root.OneOf) == 0 && len(root.AnyOf) == 0 && len(root.AllOf) == 0 {
				t.Fatal("missing schema definitions")
			}
			if dir := os.Getenv("CORE_SCHEMA_TEST_DIR"); dir != "" {
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, section+".json"), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	if _, err := c.NativeSchema("invalid"); err == nil {
		t.Fatal("unknown section accepted")
	}
}
