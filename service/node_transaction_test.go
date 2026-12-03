package service

import (
	"testing"

	"github.com/shenaba/2s-ui/database"
	"github.com/shenaba/2s-ui/database/model"
)

func TestSaveSchedulesNodeTransactionally(t *testing.T) {
	s := runningPanel(t)
	db := database.GetDB()

	node := model.Node{
		Name:    "transaction-test",
		BaseUrl: "http://127.0.0.1:19099",
		Enable:  true,
	}

	if err := db.Create(&node).Error; err != nil {
		t.Fatal(err)
	}

	before := corePtr.GetInstance()

	result, err := s.Save(
		"inbounds",
		"new",
		[]byte(`{
			"type":"mixed",
			"tag":"transaction-in",
			"listen":"127.0.0.1",
			"listen_port":0
		}`),
		"",
		"test",
		"localhost",
		true,
	)

	if err != nil || result == nil {
		t.Fatalf("save failed: %v", err)
	}

	var stored model.Node

	if err := db.First(&stored, node.Id).Error; err != nil {
		t.Fatal(err)
	}

	if !stored.Dirty {
		t.Fatal("committed change did not schedule node")
	}

	if corePtr.GetInstance() != before {
		t.Fatal("local core restarted")
	}

	if err := db.Model(&stored).
		Update("dirty", false).Error; err != nil {
		t.Fatal(err)
	}

	_, err = s.Save(
		"inbounds",
		"new",
		[]byte(`{
			"type":"mixed",
			"tag":"no-fanout-in",
			"listen":"127.0.0.1",
			"listen_port":0
		}`),
		"",
		"test",
		"localhost",
		false,
	)

	if err != nil {
		t.Fatal(err)
	}

	if err := db.First(&stored, node.Id).Error; err != nil {
		t.Fatal(err)
	}

	if stored.Dirty {
		t.Fatal("save without fanout scheduled a node")
	}
}
