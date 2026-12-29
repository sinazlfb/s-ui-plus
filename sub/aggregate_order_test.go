package sub

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
)

// The inbounds a subscription builds its configs from come in the panel's
// order, not in the order of their ids.
func TestResolveSubscriptionInboundsFollowPosition(t *testing.T) {
	if err := database.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	db := database.GetDB()
	late := model.Inbound{Type: "vless", Tag: "late", Enable: true, Position: 1,
		Addrs: json.RawMessage(`[]`), OutJson: json.RawMessage(`{"type":"vless","tag":"late","server":"local.example","server_port":443}`)}
	if err := db.Create(&late).Error; err != nil {
		t.Fatal(err)
	}
	early := model.Inbound{Type: "vless", Tag: "early", Enable: true, Position: 0,
		Addrs: json.RawMessage(`[]`), OutJson: json.RawMessage(`{"type":"vless","tag":"early","server":"local.example","server_port":443}`)}
	if err := db.Create(&early).Error; err != nil {
		t.Fatal(err)
	}
	// The ids run the other way from the positions.
	if err := db.Model(&model.Inbound{}).Where("id = ?", late.Id).Update("position", 1).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.Inbound{}).Where("id = ?", early.Id).Update("position", 0).Error; err != nil {
		t.Fatal(err)
	}
	client := model.Client{
		Name:     "alice",
		Enable:   true,
		Config:   json.RawMessage(`{"vless":{"name":"alice","uuid":"33333333-3333-4333-8333-333333333333"}}`),
		Inbounds: json.RawMessage(`[` + strconv.FormatUint(uint64(late.Id), 10) + `,` + strconv.FormatUint(uint64(early.Id), 10) + `]`),
		Links:    json.RawMessage(`[]`),
	}
	if err := db.Create(&client).Error; err != nil {
		t.Fatal(err)
	}

	subscription, err := resolveSubscription("alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(subscription.inbounds) != 2 || subscription.inbounds[0].Tag != "early" || subscription.inbounds[1].Tag != "late" {
		t.Fatalf("subscription inbounds order = %v", subscription.inbounds)
	}
}
