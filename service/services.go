package service

import (
	"encoding/json"
	"os"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/util/common"

	"github.com/sagernet/sing-box/constant"
	"gorm.io/gorm"
)

type ServicesService struct{}

func (s *ServicesService) GetAll() (*[]map[string]interface{}, error) {
	db := database.GetDB()
	services := []model.Service{}
	err := db.Model(model.Service{}).Scan(&services).Error
	if err != nil {
		return nil, err
	}
	var data []map[string]interface{}
	for _, srv := range services {
		srvData := map[string]interface{}{
			"id":     srv.Id,
			"type":   srv.Type,
			"tag":    srv.Tag,
			"enable": srv.Enable,
			"tls_id": srv.TlsId,
		}
		if srv.Options != nil {
			var restFields map[string]json.RawMessage
			if err := json.Unmarshal(srv.Options, &restFields); err != nil {
				return nil, err
			}
			for k, v := range restFields {
				srvData[k] = v
			}
		}

		data = append(data, srvData)
	}
	return &data, nil
}

func (s *ServicesService) GetAllConfig(db *gorm.DB) ([]json.RawMessage, error) {
	var servicesJson []json.RawMessage
	var services []*model.Service
	err := db.Model(model.Service{}).Where("enable = ?", true).Preload("Tls").Find(&services).Error
	if err != nil {
		return nil, err
	}
	for _, srv := range services {
		srvJson, err := srv.MarshalJSON()
		if err != nil {
			return nil, err
		}
		servicesJson = append(servicesJson, srvJson)
	}
	return servicesJson, nil
}

func (s *ServicesService) Save(tx *gorm.DB, act string, data json.RawMessage) error {
	var err error

	switch act {
	case "new", "edit":
		var srv model.Service
		err = srv.UnmarshalJSON(data)
		if err != nil {
			return err
		}

		if srv.Type == "api" {
			err = ensureAPISecret(&srv)
			if err != nil {
				return err
			}
		}

		if srv.TlsId > 0 {
			// First and not Find: for a deleted pair Find returns no error and an
			// empty pair, and the service would be saved and started without TLS
			err = tx.Model(model.Tls{}).Where("id = ?", srv.TlsId).First(&srv.Tls).Error
			if err != nil {
				return common.NewErrorf("tls %d: %v", srv.TlsId, err)
			}
		}

		var old model.Service
		oldTag := ""
		oldEnable := false
		if act == "edit" {
			// An edit needs its row, core running or not: tx.Save would insert a deleted service again
			err = tx.Model(model.Service{}).Where("id = ?", srv.Id).First(&old).Error
			if err != nil {
				return err
			}
			oldTag = old.Tag
			oldEnable = old.Enable
			// An edit that says nothing about the switch keeps what is stored
			if !srv.EnableSet {
				srv.Enable = old.Enable
			}
			if oldTag != srv.Tag || srv.Type != constant.TypeResolved {
				if err = checkServiceReferences(tx, oldTag); err != nil {
					return err
				}
			}
		}
		enable := srv.Enable

		// The core is only called now: a rollback cannot take a service out again
		if corePtr.IsRunning() {
			if act == "edit" && (oldEnable || oldTag != srv.Tag) {
				err = corePtr.RemoveService(oldTag)
				if err != nil && err != os.ErrInvalid {
					return err
				}
			}
			if enable {
				configData, err := srv.MarshalJSON()
				if err != nil {
					return err
				}
				err = corePtr.AddService(configData)
				if err != nil {
					return err
				}
			}
		}

		// Create skips a false bool for the column default and reads the
		// default back into the struct, so the flag is kept and set after it
		err = tx.Save(&srv).Error
		if err != nil {
			return err
		}
		if act == "new" && !enable {
			srv.Enable = false
			err = tx.Model(model.Service{}).Where("id = ?", srv.Id).Update("enable", false).Error
			if err != nil {
				return err
			}
		}
	case "del":
		var tag string
		err = json.Unmarshal(data, &tag)
		if err != nil {
			return err
		}
		if err = checkServiceReferences(tx, tag); err != nil {
			return err
		}
		if corePtr.IsRunning() {
			err = corePtr.RemoveService(tag)
			if err != nil && err != os.ErrInvalid {
				return err
			}
		}
		err = tx.Where("tag = ?", tag).Delete(model.Service{}).Error
		if err != nil {
			return err
		}
	default:
		return common.NewErrorf("unknown action: %s", act)
	}
	return nil
}

// An api service whose secret is empty is served by sing-box without any
// authentication, and the connections it lists carry each client's name, which
// is that client's subscription id. So a service saved without a secret is
// given a random one here; it is returned to the panel with the other options.
func ensureAPISecret(srv *model.Service) error {
	var options map[string]interface{}
	err := json.Unmarshal(srv.Options, &options)
	if err != nil {
		return err
	}
	if secret, _ := options["secret"].(string); secret != "" {
		return nil
	}
	options["secret"] = common.Random(32)
	srv.Options, err = json.MarshalIndent(options, "", "  ")
	return err
}

func (s *ServicesService) RestartServices(tx *gorm.DB, ids []uint) error {
	if !corePtr.IsRunning() {
		return nil
	}
	var services []*model.Service
	err := tx.Model(model.Service{}).Preload("Tls").Where("id in ? AND enable = ?", ids, true).Find(&services).Error
	if err != nil {
		return err
	}
	for _, srv := range services {
		err = corePtr.RemoveService(srv.Tag)
		if err != nil && err != os.ErrInvalid {
			return err
		}
		srvConfig, err := srv.MarshalJSON()
		if err != nil {
			return err
		}
		err = corePtr.AddService(srvConfig)
		if err != nil {
			return err
		}
	}
	return nil
}
