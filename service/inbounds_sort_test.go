package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"

	"gorm.io/gorm"
)

func sortInbounds(t *testing.T, s *InboundService, data string) error {
	t.Helper()
	tx := database.GetDB().Begin()
	if err := s.Save(tx, "sort", json.RawMessage(data), "", "localhost"); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

func inboundTags(t *testing.T, db *gorm.DB) []string {
	t.Helper()
	var tags []string
	if err := db.Model(model.Inbound{}).Order("position, id").Pluck("tag", &tags).Error; err != nil {
		t.Fatal(err)
	}
	return tags
}

// A new inbound is placed after every other, and an edit keeps the place the
// inbound had instead of sending it back to the start.
func TestInboundPositionFollowsSaveOrder(t *testing.T) {
	s := enableTestService(t)
	db := database.GetDB()

	saveInbound(t, s, "new", `{"type":"mixed","tag":"a","listen":"::","listen_port":1080}`)
	saveInbound(t, s, "new", `{"type":"mixed","tag":"b","listen":"::","listen_port":1081}`)
	saveInbound(t, s, "new", `{"type":"mixed","tag":"c","listen":"::","listen_port":1082}`)

	var b model.Inbound
	if err := db.Where("tag = ?", "b").First(&b).Error; err != nil {
		t.Fatal(err)
	}
	saveInbound(t, s, "edit", `{"id":`+itoa(b.Id)+`,"type":"mixed","tag":"b","listen":"::","listen_port":1081}`)
	saveInbound(t, s, "new", `{"type":"mixed","tag":"d","listen":"::","listen_port":1083}`)

	want := []string{"a", "b", "c", "d"}
	if got := inboundTags(t, db); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", got, want)
	}
	data, err := s.GetAll()
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(*data))
	for _, item := range *data {
		got = append(got, item["tag"].(string))
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("GetAll order = %v, want %v", got, want)
	}
}

// Sorting puts the inbounds in the order the page sends, the configs and the
// stored client links follow it, and the external links stay after the local
// ones.
func TestSortInboundsReordersConfigsAndClientLinks(t *testing.T) {
	s := enableTestService(t)
	db := database.GetDB()

	saveInbound(t, s, "new", `{"type":"mixed","tag":"a","listen":"::","listen_port":1080}`)
	saveInbound(t, s, "new", `{"type":"mixed","tag":"b","listen":"::","listen_port":1081}`)
	saveInbound(t, s, "new", `{"type":"mixed","tag":"c","listen":"::","listen_port":1082}`)

	var ids []uint
	if err := db.Model(model.Inbound{}).Order("position, id").Pluck("id", &ids).Error; err != nil {
		t.Fatal(err)
	}
	client := model.Client{
		Name:     "alice",
		Enable:   true,
		Config:   json.RawMessage(`{"mixed":{"name":"alice","username":"alice","password":"pass"}}`),
		Inbounds: json.RawMessage(`[` + itoa(ids[0]) + `,` + itoa(ids[1]) + `,` + itoa(ids[2]) + `]`),
		Links: json.RawMessage(`[
			{"remark":"a","type":"local","uri":"mixed://a"},
			{"remark":"b","type":"local","uri":"mixed://b"},
			{"remark":"c","type":"local","uri":"mixed://c"},
			{"remark":"ext","type":"external","uri":"mixed://ext"}
		]`),
	}
	if err := db.Create(&client).Error; err != nil {
		t.Fatal(err)
	}

	order := `{"ids":[` + itoa(ids[2]) + `,` + itoa(ids[0]) + `,` + itoa(ids[1]) + `],"from":[` + itoa(ids[0]) + `,` + itoa(ids[1]) + `,` + itoa(ids[2]) + `]}`
	if err := sortInbounds(t, s, order); err != nil {
		t.Fatal(err)
	}

	want := []string{"c", "a", "b"}
	if got := inboundTags(t, db); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", got, want)
	}

	var stored model.Client
	if err := db.First(&stored, client.Id).Error; err != nil {
		t.Fatal(err)
	}
	var links []map[string]string
	if err := json.Unmarshal(stored.Links, &links); err != nil {
		t.Fatal(err)
	}
	gotLinks := make([]string, 0, len(links))
	for _, link := range links {
		gotLinks = append(gotLinks, link["remark"])
	}
	if strings.Join(gotLinks, ",") != "c,a,b,ext" {
		t.Fatalf("client links = %v, want c,a,b,ext", gotLinks)
	}

	configs, err := s.GetAllConfig(db, 0)
	if err != nil {
		t.Fatal(err)
	}
	gotConfig := make([]string, 0, len(configs))
	for _, raw := range configs {
		var cfg map[string]any
		if err := json.Unmarshal(raw, &cfg); err != nil {
			t.Fatal(err)
		}
		if _, leaked := cfg["position"]; leaked {
			t.Fatalf("position leaked into the core config: %s", raw)
		}
		gotConfig = append(gotConfig, cfg["tag"].(string))
	}
	if strings.Join(gotConfig, ",") != "c,a,b" {
		t.Fatalf("config order = %v, want c,a,b", gotConfig)
	}
}

func TestSortInboundsRefusesStaleOrIncompleteOrder(t *testing.T) {
	s := enableTestService(t)
	db := database.GetDB()

	saveInbound(t, s, "new", `{"type":"mixed","tag":"a","listen":"::","listen_port":1080}`)
	saveInbound(t, s, "new", `{"type":"mixed","tag":"b","listen":"::","listen_port":1081}`)

	var ids []uint
	if err := db.Model(model.Inbound{}).Order("position, id").Pluck("id", &ids).Error; err != nil {
		t.Fatal(err)
	}

	stale := `{"ids":[` + itoa(ids[0]) + `,` + itoa(ids[1]) + `],"from":[` + itoa(ids[1]) + `,` + itoa(ids[0]) + `]}`
	if err := sortInbounds(t, s, stale); err == nil || !strings.Contains(err.Error(), "changed since") {
		t.Fatalf("stale order error = %v", err)
	}
	missing := `{"ids":[` + itoa(ids[0]) + `]}`
	if err := sortInbounds(t, s, missing); err == nil {
		t.Fatal("an order missing an id was accepted")
	}
}

// Inbounds stored before the position column all read zero and keep the id
// order they always had.
func TestInboundOrderWithoutPositionsKeepsIdOrder(t *testing.T) {
	s := enableTestService(t)
	db := database.GetDB()

	for _, tag := range []string{"first", "second", "third"} {
		if err := db.Create(&model.Inbound{Type: "mixed", Tag: tag, Enable: true, Options: json.RawMessage(`{"listen":"::","listen_port":1080}`)}).Error; err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"first", "second", "third"}
	if got := inboundTags(t, db); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", got, want)
	}
	data, err := s.GetAll()
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(*data))
	for _, item := range *data {
		got = append(got, item["tag"].(string))
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("GetAll order = %v, want %v", got, want)
	}
}
