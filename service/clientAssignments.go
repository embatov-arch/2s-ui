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

// Separate ID namespaces, one assignment write path. These values also name
// the existing columns; they are internal constants, never request strings.
type assignmentKind string

const (
	assignmentInbound assignmentKind = "inbounds"
	assignmentEndpoint assignmentKind = "endpoints"
)

func assignmentField(client *model.Client, kind assignmentKind) *json.RawMessage {
	if kind == assignmentEndpoint { return &client.Endpoints }
	return &client.Inbounds
}

func (s *ClientService) addClientAssignments(tx *gorm.DB, kind assignmentKind, clientIDs, objectIDs []uint, hostname string) ([]uint, error) {
	if len(clientIDs) == 0 || len(objectIDs) == 0 { return nil, nil }
	if kind != assignmentInbound && kind != assignmentEndpoint { return nil, fmt.Errorf("invalid assignment kind %q", kind) }
	columns := []string{"id", "config", string(kind)}
	var inbounds []model.Inbound
	localTags := map[string]bool{}
	var remarkPrefix bool
	if kind == assignmentInbound {
		columns = append(columns, "links", "remark")
		if err := tx.Model(model.Inbound{}).Preload("Tls").Where("id in ?", objectIDs).Find(&inbounds).Error; err != nil { return nil, err }
		objectIDs = make([]uint, 0, len(inbounds))
		for _, inbound := range inbounds {
			objectIDs = append(objectIDs, inbound.Id)
			localTags[inbound.Tag] = true
		}
		remarkPrefix = (&SettingService{}).SubRemarkPrefix(tx)
	} else {
		columns = append(columns, "name", "group", "master_id")
	}
	var clients []model.Client
	if err := tx.Model(model.Client{}).Select(columns).Where("id in ? AND "+bindableClientsWhere, clientIDs, clusterGroup).Find(&clients).Error; err != nil { return nil, err }
	var bound []uint
	for i := range clients {
		client := &clients[i]
		field := assignmentField(client, kind)
		raw, added, err := addAssignedIDs(*field, objectIDs)
		if err != nil { return nil, err }
		if !added { continue }
		*field = raw
		writeColumns := []string{string(kind)}
		if kind == assignmentEndpoint {
			if err = s.prepareEndpointCredentials(tx, client); err != nil { return nil, err }
			writeColumns = append(writeColumns, "config")
		} else {
			// The existing inbound link encoding is unchanged. Endpoint links
			// are not generated in this data-layer stage.
			var clientLinks []map[string]string
			newClientLinks := []map[string]string{}
			json.Unmarshal(client.Links, &clientLinks)
			for i := range inbounds {
				inbound := &inbounds[i]
				for _, uri := range inboundLinks(client.Config, inbound, hostname, linkRemark(remarkPrefix, client.Remark)) {
					newClientLinks = append(newClientLinks, map[string]string{"remark": inbound.Tag, "type": "local", "uri": uri})
				}
			}
			for _, link := range clientLinks {
				if link["type"] != "local" || !localTags[link["remark"]] { newClientLinks = append(newClientLinks, link) }
			}
			client.Links, err = json.MarshalIndent(newClientLinks, "", "  ")
			if err != nil { return nil, err }
			writeColumns = append(writeColumns, "links")
		}
		if err = tx.Model(client).Select(writeColumns).Updates(client).Error; err != nil { return nil, err }
		bound = append(bound, client.Id)
	}
	return bound, nil
}

// Only explicit object deletion/unassignment reaches this function. Do not
// touch another object's ID namespace or rotate a client's credentials.
func (s *ClientService) removeClientAssignment(tx *gorm.DB, kind assignmentKind, id uint, tag string) error {
	if kind != assignmentInbound && kind != assignmentEndpoint { return fmt.Errorf("invalid assignment kind %q", kind) }
	var clients []model.Client
	condition := "? IN (SELECT je.value FROM " + jsonsql.Each("clients."+string(kind)) + " AS je)"
	if err := tx.Where(condition, id).Find(&clients).Error; err != nil { return err }
	for i := range clients {
		client := &clients[i]
		field := assignmentField(client, kind)
		raw, changed, err := removeAssignedID(*field, id)
		if err != nil { return err }
		if !changed { continue }
		*field = raw
		writeColumns := []string{string(kind)}
		if kind == assignmentInbound {
			var clientLinks []map[string]string
			newClientLinks := []map[string]string{}
			json.Unmarshal(client.Links, &clientLinks)
			for _, link := range clientLinks {
				if link["type"] != "local" || link["remark"] != tag { newClientLinks = append(newClientLinks, link) }
			}
			client.Links, err = json.MarshalIndent(newClientLinks, "", "  ")
			if err != nil { return err }
			writeColumns = append(writeColumns, "links")
		}
		if err = tx.Model(client).Select(writeColumns).Updates(client).Error; err != nil { return err }
	}
	return nil
}
