package service

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/netip"
	"strconv"
	"sync"

	"github.com/shenaba/2s-ui/database/model"
	"github.com/shenaba/2s-ui/database/jsonsql"
	"github.com/shenaba/2s-ui/util"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
	"gorm.io/gorm"

	"github.com/shenaba/2s-ui/database"
	"github.com/shenaba/2s-ui/logger"
	"github.com/shenaba/2s-ui/util/common"

	"github.com/gofrs/uuid/v5"
)

// NewClientConfig builds the per-protocol credentials for a new client.
//
// This is the Go counterpart of randomConfigs() in
// frontend/src/types/clients.ts, which is where every client created through
// the panel gets its credentials. The panel had no server-side equivalent
// because nothing but the SPA ever created a client; the Telegram bot is the
// first caller that does.
//
// The two must stay in step -- a protocol added there and not here produces
// clients that work from the panel and silently do not from the bot. The shape
// is a map of protocol name to that protocol's credential fields, which
// ConfigService.Save stores verbatim in Client.Config.
func NewClientConfig(name string) (json.RawMessage, error) {
	shared := common.Random(10)
	ss32, err := randomKey(32)
	if err != nil {
		return nil, err
	}
	ss16, err := randomKey(16)
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV4()
	if err != nil {
		return nil, err
	}
	uid := id.String()

	cfg := map[string]map[string]any{
		"mixed": {"username": name, "password": shared},
		"socks": {"username": name, "password": shared},
		"http":  {"username": name, "password": shared},
		"naive": {"username": name, "password": shared},
		// alterId is 0 because sing-box only supports VMess AEAD; the field is
		// carried for compatibility with clients that still read it.
		"vmess":  {"name": name, "uuid": uid, "alterId": 0},
		"vless":  {"name": name, "uuid": uid, "flow": "xtls-rprx-vision"},
		"trojan": {"name": name, "password": shared},
		"anytls": {"name": name, "password": shared},
		// mieru authenticates on the name as well as the password: the name is
		// the user the client logs in as, so it has to be the client's own.
		"mieru": {"name": name, "password": shared},
		// Shadowsocks keys are raw bytes in base64, and the length has to match
		// the method -- 16 for the -128- variants, 32 for -256-.
		"shadowsocks":   {"name": name, "password": ss32},
		"shadowsocks16": {"name": name, "password": ss16},
		"shadowtls":     {"name": name, "password": ss32},
		// The listener's psk is shared by everyone on it and lives on the
		// inbound; the userkey is what tells one client from another.
		"snell":     {"name": name, "userkey": common.Random(32)},
		"hysteria":  {"name": name, "auth_str": shared},
		"hysteria2": {"name": name, "password": shared},
		"tuic":      {"name": name, "uuid": uid, "password": shared},
	}
	return json.Marshal(cfg)
}

// randomKey returns n cryptographically random bytes in standard base64,
// matching the frontend's randomShadowsocksPassword.
func randomKey(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		logger.Warning("client config: reading random bytes failed: ", err)
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf), nil
}

// LocalInboundIDs lists the inbounds a new client should be attached to: every
// inbound this panel runs itself. Node replicas are excluded -- attaching one
// here would be attaching a client to an inbound that lives on another panel.
func LocalInboundIDs() ([]uint, error) {
	var ids []uint
	err := database.GetDB().Table("inbounds").Where("node_id IS NULL").Pluck("id", &ids).Error
	return ids, err
}

// prepareClientConfig is the single client credential/identity write path.
// Inbound credentials keep their existing shape; only missing endpoint-specific
// credentials are added. The endpoint's client half is derived by FillOutJson.
func prepareClientConfig(tx *gorm.DB, client *model.Client, hostname string, pending ...*model.Client) error {
    ids, err := assignedIDs(client.Endpoints)
    if err != nil { return err }
    if len(ids) == 0 && (client.Name == "" || len(client.Config) < 2) { return nil }
    configs := map[string]map[string]interface{}{}
    if len(client.Config) > 0 {
        if err = json.Unmarshal(client.Config, &configs); err != nil { return err }
    }
    if configs == nil { configs = map[string]map[string]interface{}{} }
    if len(ids) > 0 {
        if client.MasterId != 0 || client.Group == clusterGroup { return fmt.Errorf("endpoint assignments belong to local clients") }
        var endpoints []model.Endpoint
        if err = tx.Preload("Tls").Where("id IN ?", ids).Find(&endpoints).Error; err != nil { return err }
        byID := make(map[uint]*model.Endpoint,len(endpoints))
        for i := range endpoints { byID[endpoints[i].Id] = &endpoints[i] }
        seen := map[uint]bool{}
        unique := []uint{}
        for _, id := range ids {
            if seen[id] { continue }; seen[id] = true; unique = append(unique,id)
            ep := byID[id]
            if ep == nil { return fmt.Errorf("endpoint %d not found",id) }
            kind := util.EndpointClientType(ep)
            if kind == "" || (kind != "wireguard" && !corePtr.EndpointHasPasswordUsers(ep.Type)) { return fmt.Errorf("endpoint %s cannot be assigned to clients",ep.Tag) }
            if len(ep.OutJson) < 5 {
                var options map[string]interface{}
                if err = json.Unmarshal(ep.Options,&options); err != nil { return err }
                if users, _ := options["users"].([]interface{}); len(users) > 0 { return fmt.Errorf("endpoint %s has manually configured users",ep.Tag) }
                if err = util.FillOutJson(ep,hostname); err != nil { return err }
                if err = tx.Model(ep).Update("out_json",ep.OutJson).Error; err != nil { return err }
            }
            cfg := configs[ep.Type]
            if cfg == nil { cfg = map[string]interface{}{}; configs[ep.Type] = cfg }
            if kind == "wireguard" {
                key := strconv.FormatUint(uint64(id),10)
                peer, _ := cfg[key].(map[string]interface{})
                if peer == nil { peer = map[string]interface{}{}; cfg[key] = peer }
                if private, _ := peer["private_key"].(string); private == "" {
                    pair, err := (&ServerService{}).generateWireGuardKey("")
                    if err != nil { return err }
                    peer["private_key"] = pair[0][len("PrivateKey: "):]
                }
                if _, err := wgtypes.ParseKey(peer["private_key"].(string)); err != nil { return fmt.Errorf("invalid client WireGuard key") }
                address, _ := peer["address"].(string)
                address, err = allocatePeerAddress(tx, ep, client.Id, address, pending)
                if err != nil { return err }
                peer["address"] = address
            } else {
                if pass, _ := cfg["password"].(string); pass == "" {
                    pass, err := randomKey(32)
                    if err != nil { return err }
                    cfg["password"] = pass
                }
                cfg["username"] = client.Name
            }
        }
        if len(unique) != len(ids) {
            if client.Endpoints, err = json.Marshal(unique); err != nil { return err }
        }
    }
    for _, cfg := range configs {
        if _, ok := cfg["name"]; ok { cfg["name"] = client.Name } else if _, ok := cfg["username"]; ok { cfg["username"] = client.Name }
    }
    client.Config, err = json.Marshal(configs)
    return err
}

// A server with no enabled password users must not become anonymous. This
// process-local credential is never stored, assigned or sent in a subscription.
var closedUserPassword = sync.OnceValues(func() (string,error) { return randomKey(32) })

// Allocate only within the configured server prefixes; never invent a network.
func allocatePeerAddress(tx *gorm.DB, ep *model.Endpoint, clientID uint, existing string, pending []*model.Client) (string,error) {
    var options map[string]interface{}
    if err := json.Unmarshal(ep.Options,&options); err != nil { return "",err }
    var used []netip.Prefix
    add := func(value interface{}, own bool) {
        var values []interface{}
        switch v := value.(type) { case string: values=[]interface{}{v}; case []interface{}: values=v }
        for _, v := range values {
            if s, ok := v.(string); ok { if p, err := netip.ParsePrefix(s); err == nil {
                if own { p = netip.PrefixFrom(p.Addr(),p.Addr().BitLen()) }
                used=append(used,p)
            } }
        }
    }
    add(options["address"],true)
    if peers, ok := options["peers"].([]interface{}); ok { for _, item := range peers {
        if peer, ok := item.(map[string]interface{}); ok { add(peer["allowed_ips"],false) }
    } }
    var clients []model.Client
    condition := "? IN (SELECT je.value FROM "+jsonsql.Each("clients.endpoints")+" AS je)"
    if err := tx.Model(model.Client{}).Select("id","config").Where(condition,ep.Id).Find(&clients).Error; err != nil { return "",err }
    key:=strconv.FormatUint(uint64(ep.Id),10)
    for _, c := range pending { if c.Id == 0 || c.Id != clientID { clients=append(clients,*c) } }
    for _, c := range clients {
        if clientID != 0 && c.Id == clientID { continue }
        var cfg map[string]map[string]interface{}
        if err := json.Unmarshal(c.Config,&cfg); err != nil { return "",err }
        if peer, ok := cfg["wireguard"][key].(map[string]interface{}); ok { add(peer["address"],false) }
    }
    var pools []netip.Prefix
    var addresses []interface{}
    switch v:=options["address"].(type) { case string: addresses=[]interface{}{v}; case []interface{}: addresses=v }
    for _,v:=range addresses { if value,ok:=v.(string);ok { if pool,err:=netip.ParsePrefix(value);err==nil && pool.Bits()<pool.Addr().BitLen() { pools=append(pools,pool.Masked()) } } }
    available:=func(addr netip.Addr)bool {
        for _,prefix:=range used { if prefix.Contains(addr) {return false} }
        for _,pool:=range pools { if pool.Contains(addr) && addr!=pool.Addr() && (!addr.Is4() || pool.Contains(addr.Next())) { return true } }
        return false
    }
    if old,err:=netip.ParsePrefix(existing);err==nil && available(old.Addr()) { return netip.PrefixFrom(old.Addr(),old.Addr().BitLen()).String(),nil }
    if existing!="" { return "",fmt.Errorf("endpoint %s: existing WireGuard peer address conflicts with server settings or another peer",ep.Tag) }
    for _,pool:=range pools {
        for addr,n:=pool.Addr().Next(),0;addr.IsValid() && pool.Contains(addr) && n<65536;addr,n=addr.Next(),n+1 {
            if available(addr) { return netip.PrefixFrom(addr,addr.BitLen()).String(),nil }
        }
    }
    return "",fmt.Errorf("endpoint %s: no free WireGuard peer address",ep.Tag)
}
