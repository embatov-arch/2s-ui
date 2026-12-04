package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/shenaba/2s-ui/database"
	"github.com/shenaba/2s-ui/database/model"
	"github.com/shenaba/2s-ui/util"
	"gorm.io/gorm"
)

// Managed access is panel metadata. Endpoint IDs and inbound IDs remain
// independent; the native endpoint schema and registry are not modified.
type endpointAccess struct {
	Clients      []uint            `json:"managed_clients"`
	Passwords    map[string]string `json:"managed_passwords"`
	DenyPassword string            `json:"managed_deny_password"`
	Server       string            `json:"public_server"`
}

type endpointUser struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func readEndpointAccess(e *model.Endpoint) (*endpointAccess, error) {
	if e.Type != "masque-server" || len(e.Ext) == 0 {
		return nil, nil
	}
	var ext map[string]json.RawMessage
	if err := json.Unmarshal(e.Ext, &ext); err != nil {
		return nil, err
	}
	if _, ok := ext["managed_clients"]; !ok {
		return nil, nil
	}
	var access endpointAccess
	if err := json.Unmarshal(e.Ext, &access); err != nil {
		return nil, err
	}
	return &access, nil
}

// Keep the existing manually configured user password when adopting a server
// with a matching client name. New assignments get independent random secrets.
func prepareEndpointAccess(tx *gorm.DB, e *model.Endpoint, act string) error {
	if e.Type != "masque-server" {
		return nil
	}
	access, err := readEndpointAccess(e)
	if err != nil {
		return err
	}
	var old *endpointAccess
	existingOptions := e.Options
	if act == "edit" {
		var stored model.Endpoint
		if err := tx.First(&stored, e.Id).Error; err != nil {
			return err
		}
		existingOptions = stored.Options
		old, err = readEndpointAccess(&stored)
		if err != nil {
			return err
		}
		if old != nil && access == nil {
			return fmt.Errorf("managed endpoint access must be edited explicitly")
		}
	}
	if access == nil {
		return nil
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(e.Ext, &raw); err != nil {
		return err
	}
	var opts struct {
		Users []endpointUser `json:"users"`
	}
	if err := json.Unmarshal(existingOptions, &opts); err != nil {
		return err
	}
	access.Passwords = map[string]string{}
	access.DenyPassword = ""
	if old != nil {
		access.DenyPassword = old.DenyPassword
	}
	if access.DenyPassword == "" {
		access.DenyPassword, err = randomKey(32)
		if err != nil {
			return err
		}
	}
	seen := map[uint]bool{}
	ids := make([]uint, 0, len(access.Clients))
	for _, id := range access.Clients {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		var client model.Client
		if err := tx.Select("id", "name", "group").Where("id = ?", id).First(&client).Error; err != nil {
			return err
		}
		if client.Group == clusterGroup {
			return fmt.Errorf("cluster client cannot be assigned locally")
		}
		key := strconv.FormatUint(uint64(id), 10)
		password := ""
		if old != nil {
			password = old.Passwords[key]
		} else {
			for _, u := range opts.Users {
				if u.Username == client.Name && u.Password != "" {
					password = u.Password
					break
				}
			}
		}
		if password == "" {
			password, err = randomKey(32)
			if err != nil {
				return err
			}
		}
		access.Passwords[key] = password
		ids = append(ids, id)
	}
	access.Clients = ids
	encoded, err := json.Marshal(access)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(encoded, &fields); err != nil {
		return err
	}
	for k, v := range fields {
		raw[k] = v
	}
	e.Ext, err = json.Marshal(raw)
	if err != nil {
		return err
	}
	// Store a deny-only credential in the raw native options too. A binary
	// without managed-access support must not expose an unauthenticated server.
	var native map[string]json.RawMessage
	if err := json.Unmarshal(e.Options, &native); err != nil {
		return err
	}
	native["users"], err = json.Marshal([]endpointUser{{Username: "__sui_no_access__", Password: access.DenyPassword}})
	if err != nil {
		return err
	}
	e.Options, err = json.Marshal(native)
	if err != nil {
		return err
	}
	rawConfig, err := e.MarshalJSON()
	if err != nil {
		return err
	}
	var public struct {
		Port int `json:"listen_port"`
		TLS  struct {
			Enabled    bool   `json:"enabled"`
			ServerName string `json:"server_name"`
		} `json:"tls"`
	}
	if err := json.Unmarshal(rawConfig, &public); err != nil {
		return err
	}
	host := strings.TrimSpace(access.Server)
	if host == "" {
		host = strings.TrimSpace(public.TLS.ServerName)
	}
	if host == "" || strings.ContainsAny(host, "/ ") || public.Port < 1 || public.Port > 65535 || !public.TLS.Enabled {
		return fmt.Errorf("MASQUE requires public server address, port and enabled TLS")
	}
	return nil
}

func endpointConfig(db *gorm.DB, e *model.Endpoint) ([]byte, error) {
	raw, err := e.MarshalJSON()
	if err != nil {
		return nil, err
	}
	access, err := readEndpointAccess(e)
	if err != nil {
		return nil, err
	}
	if access == nil {
		return raw, nil
	}
	var opts map[string]json.RawMessage
	if err := json.Unmarshal(raw, &opts); err != nil {
		return nil, err
	}
	users := []endpointUser{}
	if len(access.Clients) > 0 {
		var clients []model.Client
		if err := db.Select("id", "name").Where("id IN ? AND enable = ?", access.Clients, true).Order("id").Find(&clients).Error; err != nil {
			return nil, err
		}
		for _, c := range clients {
			p := access.Passwords[strconv.FormatUint(uint64(c.Id), 10)]
			if p == "" {
				return nil, fmt.Errorf("managed endpoint %q lacks assigned credentials", e.Tag)
			}
			users = append(users, endpointUser{Username: c.Name, Password: p})
		}
	}
	// Empty users on upstream MASQUE means no authentication. Never emit it.
	if len(users) == 0 {
		if access.DenyPassword == "" {
			return nil, fmt.Errorf("managed endpoint %q lacks deny credential", e.Tag)
		}
		users = append(users, endpointUser{Username: "__sui_no_access__", Password: access.DenyPassword})
	}
	opts["users"], err = json.Marshal(users)
	if err != nil {
		return nil, err
	}
	return json.Marshal(opts)
}

func managedEndpointSnapshot(db *gorm.DB) (map[uint][]byte, error) {
	var rows []model.Endpoint
	if err := db.Preload("Tls").Where("type = ?", "masque-server").Find(&rows).Error; err != nil {
		return nil, err
	}
	result := map[uint][]byte{}
	for i := range rows {
		a, err := readEndpointAccess(&rows[i])
		if err != nil {
			return nil, err
		}
		if a == nil {
			continue
		}
		raw, err := endpointConfig(db, &rows[i])
		if err != nil {
			return nil, err
		}
		result[rows[i].Id] = raw
	}
	return result, nil
}

func changedEndpointAccess(db *gorm.DB, before map[uint][]byte) ([]uint, error) {
	after, err := managedEndpointSnapshot(db)
	if err != nil {
		return nil, err
	}
	var ids []uint
	for id, raw := range after {
		if !bytes.Equal(before[id], raw) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// Used after the existing expiry/reset jobs commit their client state changes.
func (s *EndpointService) RefreshManagedAccess(db *gorm.DB) (bool, error) {
	if corePtr == nil || !corePtr.IsRunning() {
		return false, nil
	}
	configs, err := managedEndpointSnapshot(db)
	if err != nil {
		return false, err
	}
	ids := make([]uint, 0, len(configs))
	for id := range configs {
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return false, nil
	}
	return s.RestartEndpoints(db, ids)
}

// SubscriptionEndpoints returns only the assigned client's half, and only
// public TLS settings. No server key, provider, or other user's secret.
func SubscriptionEndpoints(client *model.Client) ([]map[string]interface{}, error) {
	if client == nil || !client.Enable {
		return nil, nil
	}
	var rows []model.Endpoint
	if err := database.GetDB().Preload("Tls").Where("type = ?", "masque-server").Order("id").Find(&rows).Error; err != nil {
		return nil, err
	}
	var result []map[string]interface{}
	for i := range rows {
		e := &rows[i]
		access, err := readEndpointAccess(e)
		if err != nil {
			return nil, err
		}
		if access == nil {
			continue
		}
		assigned := false
		for _, id := range access.Clients {
			if id == client.Id {
				assigned = true
				break
			}
		}
		if !assigned {
			continue
		}
		password := access.Passwords[strconv.FormatUint(uint64(client.Id), 10)]
		if password == "" {
			return nil, fmt.Errorf("MASQUE %q missing assigned credential", e.Tag)
		}
		raw, err := e.MarshalJSON()
		if err != nil {
			return nil, err
		}
		var options struct {
			Port    int             `json:"listen_port"`
			Version json.RawMessage `json:"version"`
			Path    string          `json:"path"`
			MTU     int             `json:"mtu"`
			TLS     struct {
				Enabled     bool            `json:"enabled"`
				ServerName  string          `json:"server_name"`
				Certificate json.RawMessage `json:"certificate"`
			} `json:"tls"`
		}
		if err := json.Unmarshal(raw, &options); err != nil {
			return nil, err
		}
		host := util.NormalizeHost(strings.TrimSpace(access.Server))
		if host == "" {
			host = util.NormalizeHost(strings.TrimSpace(options.TLS.ServerName))
		}
		if host == "" || options.Port < 1 || options.Port > 65535 || !options.TLS.Enabled {
			return nil, fmt.Errorf("MASQUE %q requires public address, port and TLS", e.Tag)
		}
		sni := strings.TrimSpace(options.TLS.ServerName)
		if sni == "" {
			sni = host
		}
		version := 3
		if len(options.Version) > 0 && string(options.Version) != "null" {
			var versions []int
			if err := json.Unmarshal(options.Version, &versions); err != nil {
				var v int
				if err := json.Unmarshal(options.Version, &v); err != nil {
					return nil, err
				}
				versions = []int{v}
			}
			if len(versions) > 0 {
				version = 0
				for _, v := range versions {
					if v >= 1 && v <= 3 && v > version {
						version = v
					}
				}
				if version == 0 {
					return nil, fmt.Errorf("MASQUE %q: invalid HTTP version", e.Tag)
				}
			}
		}
		tls := map[string]interface{}{"enabled": true, "server_name": sni}
		if len(options.TLS.Certificate) > 0 && string(options.TLS.Certificate) != "null" {
			tls["certificate"] = options.TLS.Certificate
		}
		out := map[string]interface{}{"type": "masque-client", "tag": e.Tag, "server": host, "server_port": options.Port, "username": client.Name, "password": password, "version": version, "system": false, "tls": tls}
		if options.Path != "" {
			out["path"] = options.Path
		}
		if options.MTU > 0 {
			out["mtu"] = options.MTU
		}
		result = append(result, out)
	}
	return result, nil
}
