package sub

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/shenaba/2s-ui/database"
	"github.com/shenaba/2s-ui/database/model"
	"github.com/shenaba/2s-ui/service"
)

func TestManagedMasqueSubscription(t *testing.T) {
	setupSubDB(t)
	db := database.GetDB()
	a := model.Client{Enable: true, Name: "masque-alice", Config: json.RawMessage("{}"), Inbounds: json.RawMessage("[]"), Links: json.RawMessage("[]")}
	b := model.Client{Enable: true, Name: "masque-bob", Config: json.RawMessage("{}"), Inbounds: json.RawMessage("[]"), Links: json.RawMessage("[]")}
	for _, c := range []*model.Client{&a, &b} {
		if err := db.Create(c).Error; err != nil {
			t.Fatal(err)
		}
	}
	access := map[string]interface{}{"managed_clients": []uint{a.Id}, "managed_passwords": map[uint]string{a.Id: "alice-secret"}, "managed_deny_password": "deny-secret", "public_server": "vpn.example"}
	ext, err := json.Marshal(access)
	if err != nil {
		t.Fatal(err)
	}
	row := model.Endpoint{Type: "masque-server", Tag: "MASQUE-RU", Ext: ext, Options: json.RawMessage(`{"listen_port":22667,"version":[1,2,3],"users":[{"username":"other","password":"other-secret"}],"tls":{"enabled":true,"server_name":"vpn.example","key":"server-private-key"}}`)}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	raw, _, err := (&JsonService{}).GetJson(a.Name, "json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Endpoints []map[string]interface{} `json:"endpoints"`
		Outbounds []map[string]interface{} `json:"outbounds"`
	}
	if err := json.Unmarshal([]byte(*raw), &cfg); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Endpoints) != 1 || cfg.Endpoints[0]["type"] != "masque-client" || cfg.Endpoints[0]["tag"] != "MASQUE-RU" || cfg.Endpoints[0]["password"] != "alice-secret" {
		t.Fatal("wrong endpoint export")
	}
	for _, secret := range []string{"other-secret", "deny-secret", "server-private-key"} {
		if strings.Contains(*raw, secret) {
			t.Fatal("secret leakage")
		}
	}
	found := false
	for _, o := range cfg.Outbounds {
		if o["type"] == "masque-client" {
			t.Fatal("wrong section")
		}
		if o["tag"] == "proxy" {
			for _, tag := range o["outbounds"].([]interface{}) {
				if tag == "MASQUE-RU" {
					found = true
				}
			}
		}
	}
	if !found {
		t.Fatal("missing selector member")
	}
	raw, _, err = (&JsonService{}).GetJson(b.Name, "json")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(*raw, "MASQUE-RU") || strings.Contains(*raw, "alice-secret") {
		t.Fatal("unassigned user received endpoint")
	}
	if err := db.Model(&a).Update("enable", false).Error; err != nil {
		t.Fatal(err)
	}
	configs, err := (&service.EndpointService{}).GetAllConfig(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(configs) != 1 || strings.Contains(string(configs[0]), "alice-secret") || strings.Contains(string(configs[0]), "other-secret") || !strings.Contains(string(configs[0]), "deny-secret") {
		t.Fatal("empty access is not fail closed")
	}
}
