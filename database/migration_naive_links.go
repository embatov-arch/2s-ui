package database

import (
	"encoding/json"
	"log"
	"net/url"
	"strconv"

	"github.com/shenaba/2s-ui/database/model"
	"github.com/shenaba/2s-ui/util"
	"gorm.io/gorm"
)

func migrateNaiveLinks() error {
	const key = "migratedNaiveLinks"

	var flag model.Setting
	if err := db.Where("key = ?", key).First(&flag).Error; err == nil {
		return nil
	} else if err != gorm.ErrRecordNotFound {
		return err
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if err := rebuildNaiveLinks(tx); err != nil {
			return err
		}
		return tx.Create(&model.Setting{
			Key:   key,
			Value: "true",
		}).Error
	})
}

func rebuildNaiveLinks(tx *gorm.DB) error {
	var inbounds []model.Inbound
	if err := tx.Preload("Tls").
		Where("type = ?", "naive").
		Find(&inbounds).Error; err != nil {
		return err
	}

	if len(inbounds) == 0 {
		return nil
	}

	byTag := map[string]*model.Inbound{}
	for i := range inbounds {
		byTag[inbounds[i].Tag] = &inbounds[i]
	}

	var setting model.Setting
	if err := tx.Where("key = ?", "subRemarkPrefix").
		First(&setting).Error; err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	prefix, err := strconv.ParseBool(setting.Value)
	prefix = prefix || err != nil

	var clients []model.Client
	if err := tx.Select(
		"id", "inbounds", "links", "config", "remark",
	).Find(&clients).Error; err != nil {
		return err
	}

	for _, client := range clients {
		var ids []uint
		var links []json.RawMessage

		if json.Unmarshal(client.Inbounds, &ids) != nil ||
			json.Unmarshal(client.Links, &links) != nil {
			continue
		}

		assigned := map[uint]bool{}
		for _, id := range ids {
			assigned[id] = true
		}

		remark := ""
		if prefix {
			remark = client.Remark
		}

		kept := []json.RawMessage{}
		replaced := map[string]bool{}
		failed := map[string]bool{}
		changed := false

		for _, raw := range links {
			var link struct {
				Type   string `json:"type"`
				Remark string `json:"remark"`
			}

			_ = json.Unmarshal(raw, &link)
			in := byTag[link.Remark]

			if link.Type != "local" ||
				in == nil ||
				!assigned[in.Id] ||
				!in.Enable ||
				failed[link.Remark] {
				kept = append(kept, raw)
				continue
			}

			if replaced[link.Remark] {
				changed = true
				continue
			}

			generated := naiveMigrationLinks(&client, in, remark)

			if len(generated) == 0 {
				failed[link.Remark] = true
				kept = append(kept, raw)
				log.Printf(
					"naive migration: preserved links for client %d inbound %d",
					client.Id, in.Id,
				)
				continue
			}

			for _, uri := range generated {
				value, err := json.Marshal(map[string]string{
					"type":   "local",
					"remark": in.Tag,
					"uri":    uri,
				})
				if err != nil {
					return err
				}
				kept = append(kept, value)
			}

			replaced[link.Remark] = true
			changed = true
		}

		if changed {
			raw, err := json.Marshal(kept)
			if err != nil {
				return err
			}

			if err := tx.Model(&client).
				Update("links", raw).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func naiveMigrationLinks(
	client *model.Client,
	in *model.Inbound,
	remark string,
) (links []string) {
	defer func() {
		if recover() != nil {
			links = nil
		}
	}()

	var out map[string]interface{}
	if json.Unmarshal(in.OutJson, &out) != nil {
		return nil
	}

	hostname, _ := out["server"].(string)

	links = util.LinkGenerator(
		client.Config, in, hostname, remark,
	)

	for _, link := range links {
		u, err := url.Parse(link)
		if err != nil || u.Hostname() == "" {
			return nil
		}
		port, err := strconv.Atoi(u.Port())
		if err != nil || port < 1 || port > 65535 {
			return nil
		}
		if u.Scheme != "naive+https" &&
			u.Scheme != "naive+quic" {
			return nil
		}
	}

	return links
}
