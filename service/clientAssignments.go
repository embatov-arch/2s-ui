package service

import (
	"encoding/json"
	"fmt"

	"github.com/shenaba/2s-ui/database/jsonsql"
	"github.com/shenaba/2s-ui/database/model"
	"gorm.io/gorm"
)

func assignedIDs(raw json.RawMessage) ([]uint, error) {
	ids := []uint{}
	if len(raw) != 0 {
		if err := json.Unmarshal(raw, &ids); err != nil {
			return nil, err
		}
	}
	if ids == nil {
		ids = []uint{}
	}
	return ids, nil
}

func addAssignedIDs(raw json.RawMessage, additions []uint) (json.RawMessage, bool, error) {
	ids, err := assignedIDs(raw)
	if err != nil {
		return nil, false, err
	}
	held := make(map[uint]bool, len(ids))
	for _, id := range ids {
		held[id] = true
	}
	added := false
	for _, id := range additions {
		if !held[id] {
			ids = append(ids, id)
			held[id] = true
			added = true
		}
	}
	if !added {
		return raw, false, nil
	}
	out, err := json.MarshalIndent(ids, "", "  ")
	return out, true, err
}

func removeAssignedID(raw json.RawMessage, id uint) (json.RawMessage, bool, error) {
	ids, err := assignedIDs(raw)
	if err != nil {
		return nil, false, err
	}
	kept := []uint{}
	for _, v := range ids {
		if v != id {
			kept = append(kept, v)
		}
	}
	if len(kept) == len(ids) {
		return raw, false, nil
	}
	out, err := json.MarshalIndent(kept, "", "  ")
	return out, true, err
}

// Separate ID namespaces, one assignment write path. These values also name
// the existing columns; they are internal constants, never request strings.
type assignmentKind string

const (
	assignmentInbound  assignmentKind = "inbounds"
	assignmentEndpoint assignmentKind = "endpoints"
)

func assignmentField(client *model.Client, kind assignmentKind) *json.RawMessage {
	if kind == assignmentEndpoint {
		return &client.Endpoints
	}
	return &client.Inbounds
}

func (s *ClientService) addClientAssignments(tx *gorm.DB, kind assignmentKind, clientIDs, objectIDs []uint, hostname string) ([]uint, error) {
	if len(clientIDs) == 0 || len(objectIDs) == 0 {
		return nil, nil
	}
	if kind != assignmentInbound && kind != assignmentEndpoint {
		return nil, fmt.Errorf("invalid assignment kind %q", kind)
	}
	columns := []string{"id", "config", string(kind)}
	var inbounds []model.Inbound
	localTags := map[string]bool{}
	var remarkPrefix bool
	if kind == assignmentInbound {
		columns = append(columns, "links", "remark")
		if err := tx.Model(model.Inbound{}).Preload("Tls").Where("id in ?", objectIDs).Find(&inbounds).Error; err != nil {
			return nil, err
		}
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
	if err := tx.Model(model.Client{}).Select(columns).Where("id in ? AND "+bindableClientsWhere, clientIDs, clusterGroup).Find(&clients).Error; err != nil {
		return nil, err
	}
	var bound []uint
	for i := range clients {
		client := &clients[i]
		field := assignmentField(client, kind)
		raw, added, err := addAssignedIDs(*field, objectIDs)
		if err != nil {
			return nil, err
		}
		if !added {
			continue
		}
		*field = raw
		writeColumns := []string{string(kind)}
		if kind == assignmentEndpoint {
			if err = prepareClientConfig(tx, client, hostname); err != nil {
				return nil, err
			}
			writeColumns = append(writeColumns, "config")
		} else {
			// Endpoint access is delivered through JSON and Clash subscriptions only.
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
				if link["type"] != "local" || !localTags[link["remark"]] {
					newClientLinks = append(newClientLinks, link)
				}
			}
			client.Links, err = json.MarshalIndent(newClientLinks, "", "  ")
			if err != nil {
				return nil, err
			}
			writeColumns = append(writeColumns, "links")
		}
		if err = tx.Model(client).Select(writeColumns).Updates(client).Error; err != nil {
			return nil, err
		}
		bound = append(bound, client.Id)
	}
	return bound, nil
}

// Only explicit object deletion/unassignment reaches this function. Do not
// touch another object's ID namespace or rotate a client's credentials.
func (s *ClientService) removeClientAssignment(tx *gorm.DB, kind assignmentKind, id uint, tag string) error {
	if kind != assignmentInbound && kind != assignmentEndpoint {
		return fmt.Errorf("invalid assignment kind %q", kind)
	}
	var clients []model.Client
	condition := "? IN (SELECT je.value FROM " + jsonsql.Each("clients."+string(kind)) + " AS je)"
	if err := tx.Where(condition, id).Find(&clients).Error; err != nil {
		return err
	}
	for i := range clients {
		client := &clients[i]
		field := assignmentField(client, kind)
		raw, changed, err := removeAssignedID(*field, id)
		if err != nil {
			return err
		}
		if !changed {
			continue
		}
		*field = raw
		writeColumns := []string{string(kind)}
		if kind == assignmentInbound {
			var clientLinks []map[string]string
			newClientLinks := []map[string]string{}
			json.Unmarshal(client.Links, &clientLinks)
			for _, link := range clientLinks {
				if link["type"] != "local" || link["remark"] != tag {
					newClientLinks = append(newClientLinks, link)
				}
			}
			client.Links, err = json.MarshalIndent(newClientLinks, "", "  ")
			if err != nil {
				return err
			}
			writeColumns = append(writeColumns, "links")
		}
		if err = tx.Model(client).Select(writeColumns).Updates(client).Error; err != nil {
			return err
		}
	}
	return nil
}

func collectAssignedEndpoints(targets []*[]uint, raw json.RawMessage) {
	ids, err := assignedIDs(raw)
	if err != nil {
		return
	}
	for _, target := range targets {
		if target == nil {
			continue
		}
		for _, id := range ids {
			found := false
			for _, held := range *target {
				if held == id {
					found = true
					break
				}
			}
			if !found {
				*target = append(*target, id)
			}
		}
	}
}
