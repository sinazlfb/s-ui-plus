package sub

import (
	"encoding/json"
	"errors"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/service"

	"gorm.io/gorm"
)

// nodeLinkType is how a node's local link is marked in the joined links of a
// subscription. It is served to clients like a local link, and the formats
// that build outbounds from this server's inbounds parse it from its URI
// instead of taking it for one of this server's own.
const nodeLinkType = "node"

// subscription is one user's subscription as every format serves it: the one
// sub link of a user carries the configs of this server and of every node the
// same user lives on.
type subscription struct {
	// client is the row the headers and the page are built from: this
	// server's client when the user has one here, else the first node's.
	client *model.Client
	// links holds this server's links (its enabled inbounds' links and the
	// user's external ones) followed by each node's local links.
	links json.RawMessage
	// inbounds are this server's enabled inbounds the client is on; empty
	// when the user only lives on nodes.
	inbounds []*model.Inbound
}

// resolveSubscription reads the user's clients from this server and its nodes
// and joins their links into the one subscription every format serves.
func resolveSubscription(subId string) (*subscription, error) {
	db := database.GetDB()
	local := &model.Client{}
	hasLocal := true
	err := db.Model(model.Client{}).Where("enable = true and name = ?", subId).First(local).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			hasLocal = false
		} else {
			return nil, err
		}
	}
	nodeSubs := (&service.NodeService{}).ClientSubscriptions(subId)
	if !hasLocal && len(nodeSubs) == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	links := []Link{}
	// External and subscription links belong to the user, not to a server:
	// every server's client carries the same ones, so each is served once.
	seen := map[string]bool{}
	addLink := func(l Link) {
		if l.Uri == "" {
			return
		}
		if l.Type != "local" && l.Type != nodeLinkType {
			key := l.Type + "\x00" + l.Uri
			if seen[key] {
				return
			}
			seen[key] = true
		}
		links = append(links, l)
	}
	addRaw := func(raw json.RawMessage, fromNode bool) {
		var list []Link
		if json.Unmarshal(raw, &list) != nil {
			return
		}
		for _, l := range list {
			if fromNode && l.Type == "local" {
				l.Type = nodeLinkType
			}
			addLink(l)
		}
	}
	if hasLocal {
		filtered, err := dropDisabledLinks(local.Links)
		if err != nil {
			return nil, err
		}
		addRaw(filtered, false)
	}
	for _, nodeSub := range nodeSubs {
		addRaw(nodeSub.Client.Links, true)
	}
	encoded, err := json.Marshal(links)
	if err != nil {
		return nil, err
	}

	// Traffic is counted by the server each connection ran through: the
	// subscription page and every link's headers report the sum over this
	// panel and every node the user lives on.
	var totalUp, totalDown int64
	if hasLocal {
		totalUp += local.Up
		totalDown += local.Down
	}
	for _, nodeSub := range nodeSubs {
		totalUp += nodeSub.Client.Up
		totalDown += nodeSub.Client.Down
	}

	base := local
	if !hasLocal {
		base = &nodeSubs[0].Client
	}
	if len(base.Config) == 0 {
		base.Config = json.RawMessage(`{}`)
	}
	base.Links = encoded
	base.Up = totalUp
	base.Down = totalDown

	result := &subscription{client: base, links: encoded, inbounds: []*model.Inbound{}}
	if hasLocal {
		var ids []uint
		if json.Unmarshal(local.Inbounds, &ids) == nil {
			var inbounds []*model.Inbound
			if err := db.Model(model.Inbound{}).Preload("Tls").Where("id in ? AND enable = ?", ids, true).Order("position, id").Find(&inbounds).Error; err != nil {
				return nil, err
			}
			result.inbounds = inbounds
		}
	}
	return result, nil
}
