package service

import (
	"encoding/json"
	"os"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/util/common"

	"gorm.io/gorm"
)

type EndpointService struct {
	WarpService
}

func (o *EndpointService) GetAll() (*[]map[string]interface{}, error) {
	db := database.GetDB()
	endpoints := []*model.Endpoint{}
	err := db.Model(model.Endpoint{}).Scan(&endpoints).Error
	if err != nil {
		return nil, err
	}
	var data []map[string]interface{}
	for _, endpoint := range endpoints {
		epData := map[string]interface{}{
			"id":     endpoint.Id,
			"type":   endpoint.Type,
			"tag":    endpoint.Tag,
			"enable": endpoint.Enable,
			"ext":    endpoint.Ext,
		}
		if endpoint.Options != nil {
			var restFields map[string]json.RawMessage
			if err := json.Unmarshal(endpoint.Options, &restFields); err != nil {
				return nil, err
			}
			for k, v := range restFields {
				epData[k] = v
			}
		}
		data = append(data, epData)
	}
	return &data, nil
}

func (o *EndpointService) GetAllConfig(db *gorm.DB) ([]json.RawMessage, error) {
	var endpointsJson []json.RawMessage
	var endpoints []*model.Endpoint
	err := db.Model(model.Endpoint{}).Where("enable = ?", true).Find(&endpoints).Error
	if err != nil {
		return nil, err
	}
	for _, endpoint := range endpoints {
		endpointJson, err := endpoint.MarshalJSON()
		if err != nil {
			return nil, err
		}
		endpointsJson = append(endpointsJson, endpointJson)
	}
	return endpointsJson, nil
}

func (s *EndpointService) Save(tx *gorm.DB, act string, data json.RawMessage) error {
	var err error

	switch act {
	case "new", "edit":
		var endpoint model.Endpoint
		err = endpoint.UnmarshalJSON(data)
		if err != nil {
			return err
		}
		err = checkTagUnused(tx, model.Outbound{}, "outbound", endpoint.Tag)
		if err != nil {
			return err
		}
		var old model.Endpoint
		oldTag := ""
		oldEnable := false
		if act == "edit" {
			// An edit needs its row: tx.Save would insert a deleted endpoint again
			err = tx.Model(model.Endpoint{}).Where("id = ?", endpoint.Id).First(&old).Error
			if err != nil {
				return err
			}
			oldTag = old.Tag
			oldEnable = old.Enable
			// An edit that says nothing about the switch keeps what is stored
			if !endpoint.EnableSet {
				endpoint.Enable = old.Enable
			}
			if oldTag != endpoint.Tag {
				err = checkRouteReferences(tx, "endpoint", oldTag)
				if err != nil {
					return err
				}
				// Rules match an endpoint that listens through their inbound selector.
				err = checkRuleSelectors(tx, "endpoint", "inbound", oldTag, endpoint.Tag)
				if err != nil {
					return err
				}
			}
		}
		if endpoint.Type == "warp" {
			if act == "new" {
				err = s.WarpService.RegisterWarp(&endpoint)
				if err != nil {
					return err
				}
			} else {
				var old_license string
				err = tx.Model(model.Endpoint{}).Select("json_extract(CAST(ext AS TEXT), '$.license_key')").Where("id = ?", endpoint.Id).Find(&old_license).Error
				if err != nil {
					return err
				}
				err = s.WarpService.SetWarpLicense(old_license, &endpoint)
				if err != nil {
					return err
				}
			}
		}

		held := false // see tagUse
		if act == "edit" {
			_, use, err := useOfEdited(tx, model.Endpoint{}, data)
			if err != nil {
				return err
			}
			held = use.held
		}
		enable := endpoint.Enable

		// The core is only called now: a rollback cannot close an endpoint
		// again. A disabled endpoint lives in the database alone.
		if corePtr.IsRunning() {
			if act == "edit" && !held && (oldEnable || oldTag != endpoint.Tag) {
				err = corePtr.RemoveEndpoint(oldTag)
				if err != nil && err != os.ErrInvalid {
					return err
				}
			}
			if enable {
				configData, err := endpoint.MarshalJSON()
				if err != nil {
					return err
				}
				if held {
					// Built and closed again, nothing more: the core is
					// restarted by ConfigService.Save once the edit is stored
					err = corePtr.CheckEndpoint(configData)
				} else {
					err = corePtr.AddEndpoint(configData)
				}
				if err != nil {
					return err
				}
			}
		}

		// Create skips a false bool for the column default and reads the
		// default back into the struct, so the flag is kept and set after it
		err = tx.Save(&endpoint).Error
		if err != nil {
			return err
		}
		if act == "new" && !enable {
			endpoint.Enable = false
			err = tx.Model(model.Endpoint{}).Where("id = ?", endpoint.Id).Update("enable", false).Error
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
		err = checkRouteReferences(tx, "endpoint", tag)
		if err != nil {
			return err
		}
		if corePtr.IsRunning() {
			err = corePtr.RemoveEndpoint(tag)
			if err != nil && err != os.ErrInvalid {
				return err
			}
		}
		err = tx.Where("tag = ?", tag).Delete(model.Endpoint{}).Error
		if err != nil {
			return err
		}
	default:
		return common.NewErrorf("unknown action: %s", act)
	}
	return nil
}
