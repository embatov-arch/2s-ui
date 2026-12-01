package service

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/shenaba/2s-ui/database/model"
	"github.com/shenaba/2s-ui/util"
	"github.com/shenaba/2s-ui/util/common"
)

// Only the information required by the picker leaves the server. In particular,
// no credentials or subscription links are returned by this inventory call.
type NodeOutboundClient struct {
	Id       uint   `json:"id"`
	Name     string `json:"name"`
	Remark   string `json:"remark"`
	Inbounds []uint `json:"inbounds"`
}

func activeNodeOutboundClient(c model.Client) bool {
	return c.Id != 0 && c.Enable && (c.Expiry <= 0 || c.Expiry > time.Now().Unix()) && (c.Volume <= 0 || c.Up+c.Down <= c.Volume)
}

func (s *NodeSyncService) FetchNodeOutboundClients(nodeId uint) ([]NodeOutboundClient, error) {
	node, err := s.getNodeById(nodeId)
	if err != nil {
		return nil, err
	}
	if !node.Enable {
		return nil, common.NewError("node is disabled")
	}
	client := nodePushClient(node)
	defer closeIdle(client)
	obj, err := s.nodeGet(node, client, "clients", nil)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Clients []model.Client `json:"clients"`
	}
	if err := json.Unmarshal(obj, &payload); err != nil {
		return nil, err
	}
	result := make([]NodeOutboundClient, 0, len(payload.Clients))
	for _, c := range payload.Clients {
		if !activeNodeOutboundClient(c) {
			continue
		}
		var ids []uint
		if err := json.Unmarshal(c.Inbounds, &ids); err != nil || len(ids) == 0 {
			continue
		}
		result = append(result, NodeOutboundClient{Id: c.Id, Name: c.Name, Remark: c.Remark, Inbounds: ids})
	}
	return result, nil
}

// Preview uses the owner panel's API, never subscription URLs or a replica's
// locally assigned client. It is read-only on the remote node.
func (s *NodeSyncService) PreviewNodeOutbounds(nodeId, clientId uint, ids []uint) ([]map[string]interface{}, error) {
	if nodeId == 0 || clientId == 0 || len(ids) == 0 || len(ids) > 100 {
		return nil, common.NewError("select a node, client and 1-100 inbounds")
	}
	node, err := s.getNodeById(nodeId)
	if err != nil {
		return nil, err
	}
	if !node.Enable {
		return nil, common.NewError("node is disabled")
	}
	client := nodePushClient(node)
	defer closeIdle(client)
	inventory, err := s.readNodeInbounds(node, client)
	if err != nil {
		return nil, err
	}
	byID := make(map[uint]remoteInbound, len(inventory))
	for _, ib := range inventory {
		byID[ib.Id] = ib
	}
	wanted := make(map[uint]remoteInbound, len(ids))
	strIDs := make([]string, 0, len(ids))
	for _, id := range ids {
		ib, ok := byID[id]
		if !ok || !ib.TakesUsers || wanted[id].Id != 0 {
			return nil, common.NewError("invalid, duplicate or unsupported node inbound")
		}
		wanted[id] = ib
		strIDs = append(strIDs, strconv.FormatUint(uint64(id), 10))
	}
	obj, err := s.nodeGet(node, client, "clients", url.Values{"id": {strconv.FormatUint(uint64(clientId), 10)}})
	if err != nil {
		return nil, err
	}
	var clients struct {
		Clients []model.Client `json:"clients"`
	}
	if err := json.Unmarshal(obj, &clients); err != nil {
		return nil, err
	}
	if len(clients.Clients) != 1 || clients.Clients[0].Id != clientId || !activeNodeOutboundClient(clients.Clients[0]) {
		return nil, common.NewError("selected node client is missing or inactive")
	}
	selected := clients.Clients[0]
	var bound []uint
	if err := json.Unmarshal(selected.Inbounds, &bound); err != nil {
		return nil, err
	}
	assigned := make(map[uint]bool, len(bound))
	for _, id := range bound {
		assigned[id] = true
	}
	for _, id := range ids {
		if !assigned[id] {
			return nil, common.NewError("selected client is not assigned to every selected inbound")
		}
	}
	var configs map[string]interface{}
	if err := json.Unmarshal(selected.Config, &configs); err != nil || configs == nil {
		return nil, common.NewError("selected client has no usable credentials")
	}
	obj, err = s.nodeGet(node, client, "inbounds", url.Values{"id": {strings.Join(strIDs, ",")}})
	if err != nil {
		return nil, err
	}
	var payload struct {
		Inbounds []json.RawMessage `json:"inbounds"`
	}
	if err := json.Unmarshal(obj, &payload); err != nil {
		return nil, err
	}
	snapshots := make(map[uint]*model.Inbound, len(ids))
	for _, raw := range payload.Inbounds {
		in, err := buildReplicaInbound(raw, nodeId)
		if err != nil {
			return nil, err
		}
		if in.RemoteId == nil {
			return nil, common.NewError("missing inbound identity")
		}
		id := *in.RemoteId
		old, ok := wanted[id]
		if !ok || snapshots[id] != nil || old.Tag != in.Tag || old.Type != in.Type || !in.Enable {
			return nil, common.NewError("node inbound changed or is disabled; reload the selection")
		}
		snapshots[id] = in
	}
	if len(snapshots) != len(ids) {
		return nil, common.NewError("incomplete inbound response from node")
	}
	result := make([]map[string]interface{}, 0, len(ids))
	tags := map[string]bool{}
	for _, id := range ids {
		in := snapshots[id]
		outs, err := buildDirectNodeOutbounds(node.Name, in, configs)
		if err != nil {
			return nil, err
		}
		for _, out := range outs {
			tag, _ := out["tag"].(string)
			if tags[tag] {
				return nil, common.NewError("duplicate outbound tag in selection")
			}
			tags[tag] = true
			if corePtr == nil {
				return nil, common.NewError("core not initialized")
			}
			raw, err := json.Marshal(out)
			if err != nil {
				return nil, err
			}
			// Validate against the same embedded core used by normal outbound saves.
			// Do not echo potentially secret-containing decoder errors to the browser.
			if corePtr.IsRunning() {
				err = corePtr.ValidateOutbound(raw)
			} else {
				err = corePtr.ValidateConfig(append(append([]byte(`{"outbounds":[`), raw...), []byte(`]}`)...))
			}
			if err != nil {
				return nil, common.NewErrorf("outbound %q: rejected by the installed core", tag)
			}
			result = append(result, out)
		}
	}
	return result, nil
}

// The subscription generator and this importer share credential and protocol
// preparation. Only address expansion and client-side detours are omitted.
func buildDirectNodeOutbounds(nodeName string, in *model.Inbound, configs map[string]interface{}) ([]map[string]interface{}, error) {
	key := in.Type
	if key == "shadowsocks" {
		var options map[string]interface{}
		if err := json.Unmarshal(in.Options, &options); err != nil {
			return nil, err
		}
		method, _ := options["method"].(string)
		key = util.ShadowsocksClientConfigKey(method)
	}
	if cfg, ok := configs[key].(map[string]interface{}); !ok || len(cfg) == 0 {
		return nil, common.NewErrorf("missing client credentials for %q", in.Tag)
	}
	out, err := util.PrepareInboundOutbound(configs, in)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, common.NewErrorf("inbound %q has no supported outbound configuration", in.Tag)
	}
	protocol, _ := out["type"].(string)
	if protocol == "mieru" {
		return nil, common.NewError("Mieru outbound is not supported by this core")
	}
	if protocol != in.Type {
		return nil, common.NewError("inbound/outbound protocol mismatch")
	}
	host, _ := out["server"].(string)
	port, ok := out["server_port"].(float64)
	ports, _ := out["server_ports"].([]interface{})
	validPort := ok && port >= 1 && port <= 65535 && port == float64(int(port))
	if _, realm := out["realm"]; !realm && (strings.TrimSpace(host) == "" || (!validPort && len(ports) == 0)) {
		return nil, common.NewErrorf("inbound %q has no valid original server endpoint", in.Tag)
	}
	delete(out, "detour")
	delete(out, "id")
	out["tag"] = fmt.Sprintf("%s / %s", nodeName, in.Tag)
	util.ApplyOutboundDefaultHost(out)
	util.StripNaiveTls(out)
	return util.SplitMixedOutbound(protocol, out), nil
}
