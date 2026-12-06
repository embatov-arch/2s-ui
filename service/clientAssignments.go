package service

import (
    "encoding/json"
    "fmt"

    "github.com/shenaba/2s-ui/database/model"
    "github.com/shenaba/2s-ui/database/jsonsql"
    "gorm.io/gorm"
)

func assignedIDs(raw json.RawMessage) ([]uint, error) {
    ids := []uint{}
    if len(raw) != 0 {
        if err := json.Unmarshal(raw, &ids); err != nil { return nil, err }
    }
    if ids == nil { ids = []uint{} }
    return ids, nil
}

func addAssignedIDs(raw json.RawMessage, additions []uint) (json.RawMessage, bool, error) {
    ids, err := assignedIDs(raw)
    if err != nil { return nil, false, err }
    held := make(map[uint]bool, len(ids))
    for _, id := range ids { held[id] = true }
    added := false
    for _, id := range additions {
        if !held[id] { ids = append(ids, id); held[id] = true; added = true }
    }
    if !added { return raw, false, nil }
    out, err := json.MarshalIndent(ids, "", "  ")
    return out, true, err
}

func removeAssignedID(raw json.RawMessage, id uint) (json.RawMessage, bool, error) {
    ids, err := assignedIDs(raw)
    if err != nil { return nil, false, err }
    kept := []uint{}
    for _, v := range ids { if v != id { kept = append(kept, v) } }
    if len(kept) == len(ids) { return raw, false, nil }
    out, err := json.MarshalIndent(kept, "", "  ")
    return out, true, err
}

// prepareEndpointCredentials preserves the existing protocol credential map.
// A password-user server uses the same username/password shape as mixed,
// socks, http and naive. Existing keys are never rotated on assignment.
// No runtime endpoint is modified in this data-layer stage.
func (s *ClientService) prepareEndpointCredentials(tx *gorm.DB, client *model.Client) error {
    ids, err := assignedIDs(client.Endpoints)
    if err != nil { return err }
    if len(ids) == 0 { return nil }
    if client.MasterId != 0 || client.Group == clusterGroup {
        return fmt.Errorf("endpoint assignments belong to local clients")
    }
    var endpoints []model.Endpoint
    if err := tx.Where("id IN ?", ids).Find(&endpoints).Error; err != nil { return err }
    configs := map[string]map[string]any{}
    if len(client.Config) != 0 {
        if err := json.Unmarshal(client.Config, &configs); err != nil { return err }
    }
    if configs == nil { configs = map[string]map[string]any{} }
    byID := make(map[uint]model.Endpoint, len(endpoints))
    for _, ep := range endpoints { byID[ep.Id] = ep }
    seen := map[uint]bool{}
    unique := []uint{}
    changed := false
    for _, id := range ids {
        if seen[id] { continue }
        seen[id] = true
        unique = append(unique, id)
        ep, ok := byID[id]
        if !ok { return fmt.Errorf("endpoint %d not found", id) }
        if !corePtr.EndpointHasPasswordUsers(ep.Type) {
            return fmt.Errorf("endpoint %s has no native username/password user table", ep.Tag)
        }
        var options map[string]any
        if err := json.Unmarshal(ep.Options, &options); err != nil { return err }
        if options["mode"] == "static_key" { return fmt.Errorf("endpoint %s does not authenticate users in static_key mode", ep.Tag) }
        cfg := configs[ep.Type]
        if cfg == nil { cfg = map[string]any{}; configs[ep.Type] = cfg }
        if pass, _ := cfg["password"].(string); pass == "" {
            pass, err := randomKey(32)
            if err != nil { return err }
            cfg["password"] = pass
            changed = true
        }
        if cfg["username"] != client.Name { cfg["username"] = client.Name; changed = true }
    }
    if len(unique) != len(ids) {
        client.Endpoints, err = json.Marshal(unique)
        if err != nil { return err }
    }
    if changed { client.Config, err = json.Marshal(configs) }
    return err
}

// AddEndpointsToClients uses the same initUsers IDs and bindable-client
// restriction as AddInboundsToClients. Keep server runtime/subscription work
// separate until the endpoint's credential adapter and revocation path exist.
func (s *ClientService) AddEndpointsToClients(tx *gorm.DB, clientIDs, endpointIDs []uint) ([]uint, error) {
    if len(clientIDs) == 0 || len(endpointIDs) == 0 { return nil, nil }
    var clients []model.Client
    if err := tx.Where("id IN ? AND "+bindableClientsWhere, clientIDs, clusterGroup).Find(&clients).Error; err != nil { return nil, err }
    var bound []uint
    for i := range clients {
        client := &clients[i]
        raw, added, err := addAssignedIDs(client.Endpoints, endpointIDs)
        if err != nil { return nil, err }
        if !added { continue }
        client.Endpoints = raw
        if err := s.prepareEndpointCredentials(tx, client); err != nil { return nil, err }
        if err := tx.Model(client).Select("endpoints", "config").Updates(client).Error; err != nil { return nil, err }
        bound = append(bound, client.Id)
    }
    return bound, nil
}

// Explicit deletion/unassignment only. Never touch the inbound IDs, even when
// an endpoint has the same numeric ID as an inbound.
func (s *ClientService) RemoveEndpointFromClients(tx *gorm.DB, id uint) error {
    var clients []model.Client
    condition := "? IN (SELECT je.value FROM " + jsonsql.Each("clients.endpoints") + " AS je)"
    if err := tx.Where(condition, id).Find(&clients).Error; err != nil { return err }
    for i := range clients {
        client := &clients[i]
        raw, changed, err := removeAssignedID(client.Endpoints, id)
        if err != nil { return err }
        if changed {
            if err := tx.Model(client).Update("endpoints", raw).Error; err != nil { return err }
        }
    }
    return nil
}
