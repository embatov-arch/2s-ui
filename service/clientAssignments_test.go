package service

import (
    "encoding/json"
    "reflect"
    "testing"

    "github.com/shenaba/2s-ui/database/model"
)

func TestSharedClientAssignments(t *testing.T) {
    raw, added, err := addAssignedIDs(json.RawMessage(`[4,2]`), []uint{2,7,7})
    if err != nil || !added { t.Fatalf("add: %s %v %v", raw, added, err) }
    got, err := assignedIDs(raw)
    if err != nil || !reflect.DeepEqual(got, []uint{4,2,7}) { t.Fatalf("ids: %v %v", got, err) }
    raw, changed, err := removeAssignedID(raw, 2)
    if err != nil || !changed { t.Fatalf("remove: %v %v", changed, err) }
    got, _ = assignedIDs(raw)
    if !reflect.DeepEqual(got, []uint{4,7}) { t.Fatalf("ids: %v", got) }
    raw, _, err = removeAssignedID(json.RawMessage(`[7]`), 7)
    if err != nil || string(raw) != "[]" { t.Fatalf("last removal: %s %v", raw, err) }
}

func TestEndpointAssignmentsPreserveInboundIDsAndCredentials(t *testing.T) {
    db := newTestDB(t)
    if err := db.AutoMigrate(&model.Endpoint{}); err != nil { t.Fatal(err) }
    ep := model.Endpoint{Type:"openvpn-server",Tag:"vpn",Options:json.RawMessage(`{"mode":"tls"}`)}
    if err := db.Create(&ep).Error; err != nil { t.Fatal(err) }
    client := model.Client{Name:"alice",Enable:true,Config:json.RawMessage(`{"mixed":{"username":"alice","password":"old"}}`),Inbounds:json.RawMessage(`[1]`),Links:json.RawMessage(`[]`)}
    if err := db.Create(&client).Error; err != nil { t.Fatal(err) }
    svc := &ClientService{}
    bound, err := svc.addClientAssignments(db, assignmentEndpoint, []uint{client.Id}, []uint{ep.Id,ep.Id}, "example.com")
    if err != nil || len(bound) != 1 { t.Fatalf("bind: %v %v",bound,err) }
    var got model.Client
    if err := db.First(&got, client.Id).Error; err != nil { t.Fatal(err) }
    var cfg map[string]map[string]any
    if err := json.Unmarshal(got.Config,&cfg); err != nil { t.Fatal(err) }
    secret := cfg[ep.Type]["password"]
    if secret == nil || secret == "" || cfg["mixed"]["password"] != "old" { t.Fatal("credential missing or overwritten") }
    if string(got.Inbounds) != "[1]" { t.Fatal("inbound assignment changed") }
    if _, err := svc.addClientAssignments(db, assignmentEndpoint, []uint{client.Id}, []uint{ep.Id}, "example.com"); err != nil { t.Fatal(err) }
    if err := db.First(&got, client.Id).Error; err != nil { t.Fatal(err) }
    if err := json.Unmarshal(got.Config,&cfg); err != nil { t.Fatal(err) }
    if cfg[ep.Type]["password"] != secret { t.Fatal("key rotated") }
    if err := svc.removeClientAssignment(db, assignmentEndpoint, ep.Id, ep.Tag); err != nil { t.Fatal(err) }
    if err := db.First(&got, client.Id).Error; err != nil { t.Fatal(err) }
    if string(got.Endpoints) != "[]" || string(got.Inbounds) != "[1]" { t.Fatal("wrong ID namespace removed") }
    inbound := model.Inbound{Id:ep.Id,Type:"direct",Tag:"direct-test",Enable:false}
    if err := db.Create(&inbound).Error; err != nil { t.Fatal(err) }
    if _, err := svc.addClientAssignments(db, assignmentEndpoint, []uint{client.Id}, []uint{ep.Id}, "example.com"); err != nil { t.Fatal(err) }
    if err := svc.UpdateClientsOnInboundDelete(db,inbound.Id,inbound.Tag); err != nil { t.Fatal(err) }
    if err := db.First(&got, client.Id).Error; err != nil { t.Fatal(err) }
    ids, err := assignedIDs(got.Endpoints)
    if err != nil || !reflect.DeepEqual(ids,[]uint{ep.Id}) || string(got.Inbounds) != "[]" { t.Fatal("inbound deletion changed endpoint assignment") }
    if _, err := svc.AddInboundsToClients(db, []uint{client.Id}, []uint{inbound.Id}, "example.com"); err != nil { t.Fatal(err) }
    if err := db.First(&got, client.Id).Error; err != nil { t.Fatal(err) }
    ids, err = assignedIDs(got.Inbounds)
    if err != nil || !reflect.DeepEqual(ids,[]uint{inbound.Id}) { t.Fatal("inbound assignment failed") }
    ids, err = assignedIDs(got.Endpoints)
    if err != nil || !reflect.DeepEqual(ids,[]uint{ep.Id}) { t.Fatal("inbound assignment changed endpoint assignment") }
}
