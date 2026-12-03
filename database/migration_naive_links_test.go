package database

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shenaba/2s-ui/database/model"
)

func TestMigrateNaiveLinks(t *testing.T) {
	if err := InitDB(filepath.Join(t.TempDir(), "naive.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = CloseDBForTest() })

	in := model.Inbound{
		Type:    "naive",
		Tag:     "naive-local",
		Enable:  true,
		Options: json.RawMessage(`{"listen_port":443}`),
		OutJson: json.RawMessage(`{
            "type":"naive",
            "server":"original.example",
            "server_port":443,
            "quic":true
        }`),
		Addrs: json.RawMessage(`[
            {"server":"one.example","server_port":443},
            {"server":"two.example","server_port":8443}
        ]`),
	}

	if err := db.Create(&in).Error; err != nil {
		t.Fatal(err)
	}

	client := model.Client{
		Name:     "migration-test",
		Config:   json.RawMessage(`{"naive":{"username":"u","password":"p"}}`),
		Inbounds: json.RawMessage(fmt.Sprintf("[%d]", in.Id)),
		Links: json.RawMessage(`[
            {"type":"local","remark":"naive-local","uri":"http2://old"},
            {"type":"local","remark":"naive-local","uri":"naive+https://old"},
            {"type":"local","remark":"naive-local","uri":"naive+quic://old"},
            {"type":"external","remark":"naive-local","uri":"http2://manual"}
        ]`),
	}

	if err := db.Create(&client).Error; err != nil {
		t.Fatal(err)
	}

	if err := db.Where("key = ?", "migratedNaiveLinks").
		Delete(&model.Setting{}).Error; err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		if err := migrateNaiveLinks(); err != nil {
			t.Fatal(err)
		}

		var got model.Client
		if err := db.First(&got, client.Id).Error; err != nil {
			t.Fatal(err)
		}

		var links []map[string]string
		if err := json.Unmarshal(got.Links, &links); err != nil {
			t.Fatal(err)
		}

		if len(links) != 3 {
			t.Fatalf("want two addresses and one external link, got %d", len(links))
		}

		if !strings.HasPrefix(links[0]["uri"], "naive+quic://") ||
			!strings.Contains(links[0]["uri"], "one.example:443") ||
			!strings.Contains(links[1]["uri"], "two.example:8443") {
			t.Fatal("Address or transport lost")
		}

		if links[2]["uri"] != "http2://manual" ||
			links[2]["type"] != "external" {
			t.Fatal("External link changed")
		}

		if string(got.Inbounds) != string(client.Inbounds) {
			t.Fatal("Assignments changed")
		}
	}
}
