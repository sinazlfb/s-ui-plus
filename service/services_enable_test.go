package service

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/core"
	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
)

func enableTestServices(t *testing.T) {
	t.Helper()
	if err := database.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	prev := corePtr
	corePtr = core.NewCore()
	t.Cleanup(func() { corePtr = prev })
}

func saveServiceJSON(t *testing.T, act string, data string) {
	t.Helper()
	s := &ServicesService{}
	tx := database.GetDB().Begin()
	if err := s.Save(tx, act, json.RawMessage(data)); err != nil {
		tx.Rollback()
		t.Fatalf("save %s: %v", act, err)
	}
	if err := tx.Commit().Error; err != nil {
		t.Fatal(err)
	}
}

func serviceID(t *testing.T, tag string) uint {
	t.Helper()
	var id uint
	if err := database.GetDB().Model(model.Service{}).Select("id").Where("tag = ?", tag).Scan(&id).Error; err != nil {
		t.Fatal(err)
	}
	if id == 0 {
		t.Fatalf("service %q was not saved", tag)
	}
	return id
}

func serviceEnabled(t *testing.T, tag string) bool {
	t.Helper()
	var srv model.Service
	if err := database.GetDB().Where("tag = ?", tag).First(&srv).Error; err != nil {
		t.Fatal(err)
	}
	return srv.Enable
}

// GORM leaves a false bool out of an INSERT when the column has a default, so
// a new service saved as disabled came back enabled.
func TestSaveNewServiceKeepsEnableFlag(t *testing.T) {
	enableTestServices(t)

	saveServiceJSON(t, "new", `{"type":"resolved","tag":"on","listen":"::","listen_port":5353}`)
	saveServiceJSON(t, "new", `{"type":"resolved","tag":"off","enable":false,"listen":"::","listen_port":5354}`)

	if !serviceEnabled(t, "on") {
		t.Fatal("a service saved without enable must default to enabled")
	}
	if serviceEnabled(t, "off") {
		t.Fatal("a service saved with enable=false was stored enabled")
	}

	saved, err := (&ServicesService{}).GetAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, srv := range *saved {
		tag, _ := srv["tag"].(string)
		enable, ok := srv["enable"].(bool)
		if !ok {
			t.Fatalf("%s: GetAll did not report enable: %v", tag, srv)
		}
		if enable != (tag == "on") {
			t.Fatalf("%s: GetAll enable = %v", tag, enable)
		}
	}
}

func TestDisabledServiceIsLeftOutOfConfig(t *testing.T) {
	enableTestServices(t)

	saveServiceJSON(t, "new", `{"type":"resolved","tag":"on","listen":"::","listen_port":5353}`)
	saveServiceJSON(t, "new", `{"type":"resolved","tag":"off","enable":false,"listen":"::","listen_port":5354}`)

	configs, err := (&ServicesService{}).GetAllConfig(database.GetDB())
	if err != nil {
		t.Fatal(err)
	}
	joined := string(json.RawMessage(strings.Join(rawStrings(configs), ",")))
	if !strings.Contains(joined, `"tag":"on"`) {
		t.Fatalf("enabled service missing from config: %s", joined)
	}
	if strings.Contains(joined, `"tag":"off"`) {
		t.Fatalf("disabled service present in config: %s", joined)
	}
	if strings.Contains(joined, `"enable"`) {
		t.Fatalf("enable is a panel field and must not reach sing-box: %s", joined)
	}
}

// Only a new service reads a missing enable as on. An edit without it, which
// is what a type change posts, must keep a disabled service disabled.
func TestEditServiceWithoutEnableKeepsStoredFlag(t *testing.T) {
	enableTestServices(t)

	saveServiceJSON(t, "new", `{"type":"resolved","tag":"off","enable":false,"listen":"::","listen_port":5353}`)
	saveServiceJSON(t, "new", `{"type":"resolved","tag":"on","listen":"::","listen_port":5354}`)
	off := serviceID(t, "off")
	on := serviceID(t, "on")

	saveServiceJSON(t, "edit", `{"id":`+itoa(off)+`,"type":"resolved","tag":"off","listen":"::","listen_port":5353}`)
	if serviceEnabled(t, "off") {
		t.Fatal("an edit without enable switched a disabled service on")
	}
	saveServiceJSON(t, "edit", `{"id":`+itoa(on)+`,"type":"resolved","tag":"on","listen":"::","listen_port":5354}`)
	if !serviceEnabled(t, "on") {
		t.Fatal("an edit without enable switched an enabled service off")
	}

	saveServiceJSON(t, "edit", `{"id":`+itoa(off)+`,"type":"resolved","tag":"off","enable":true,"listen":"::","listen_port":5353}`)
	if !serviceEnabled(t, "off") {
		t.Fatal("an edit with enable=true did not switch the service on")
	}
	saveServiceJSON(t, "edit", `{"id":`+itoa(on)+`,"type":"resolved","tag":"on","enable":false,"listen":"::","listen_port":5354}`)
	if serviceEnabled(t, "on") {
		t.Fatal("an edit with enable=false did not switch the service off")
	}
}

func TestServiceEnableRoundTrip(t *testing.T) {
	var srv model.Service
	if err := srv.UnmarshalJSON([]byte(`{"type":"resolved","tag":"t","enable":false,"listen_port":5353}`)); err != nil {
		t.Fatal(err)
	}
	if srv.Enable {
		t.Fatal("enable=false was not read")
	}
	if strings.Contains(string(srv.Options), "enable") {
		t.Fatalf("enable leaked into options: %s", srv.Options)
	}
	full, err := srv.MarshalFull()
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := (*full)["enable"].(bool); !ok || v {
		t.Fatalf("MarshalFull enable = %v, want false", (*full)["enable"])
	}
	config, err := srv.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(config), `"enable"`) {
		t.Fatalf("enable reached the sing-box config: %s", config)
	}
}
