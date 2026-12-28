package database

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/database/model"
)

func TestPrepareNodeRestoreWritesThePanelsToken(t *testing.T) {
	if err := InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Setting{Key: "webDomain", Value: "old.example"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Setting{Key: "subDomain", Value: "old.example"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Setting{Key: "subURI", Value: "https://old.example:2096/sub/"}).Error; err != nil {
		t.Fatal(err)
	}
	backup, err := GetDb("stats,changes")
	if err != nil {
		t.Fatal(err)
	}

	prepared, err := PrepareNodeRestore(uploadFile{bytes.NewReader(backup)}, NodeRestoreOptions{
		Token:         "panel-node-token",
		UpdateAddress: true,
		OldAddress:    "old.example",
		NewAddress:    "203.0.113.7",
	})
	if err != nil {
		t.Fatal(err)
	}
	restored := openBackup(t, prepared)

	var tok model.Tokens
	if err := restored.Where("token = ?", "panel-node-token").First(&tok).Error; err != nil {
		t.Fatalf("the node's token was not written into the backup: %v", err)
	}
	var admin model.User
	if err := restored.Order("id").First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	if tok.UserId != admin.Id || tok.Expiry != 0 || tok.Desc != "node restore" {
		t.Errorf("token row = %+v, want user %d with no expiry", tok, admin.Id)
	}
	for key, want := range map[string]string{
		"webDomain": "203.0.113.7",
		"subDomain": "203.0.113.7",
		"subURI":    "https://203.0.113.7:2096/sub/",
	} {
		var row model.Setting
		if err := restored.Where("key = ?", key).First(&row).Error; err != nil {
			t.Fatal(err)
		}
		if row.Value != want {
			t.Errorf("%s = %q, want %q", key, row.Value, want)
		}
	}

	// The prepared file must still pass the checks node import runs.
	path := filepath.Join(t.TempDir(), "prepared.db")
	if err := writeFile(path, prepared); err != nil {
		t.Fatal(err)
	}
	if err := validateImport(path); err != nil {
		t.Fatalf("the prepared backup would be rejected by import: %v", err)
	}
}

func TestPrepareNodeRestoreKeepsAddressesThatAreNotTheOldNode(t *testing.T) {
	if err := InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Setting{Key: "webDomain", Value: "panel.example"}).Error; err != nil {
		t.Fatal(err)
	}
	backup, err := GetDb("")
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := PrepareNodeRestore(uploadFile{bytes.NewReader(backup)}, NodeRestoreOptions{
		Token:         "other-token",
		UpdateAddress: true,
		OldAddress:    "old.example",
		NewAddress:    "203.0.113.7",
	})
	if err != nil {
		t.Fatal(err)
	}
	restored := openBackup(t, prepared)
	var row model.Setting
	if err := restored.Where("key = ?", "webDomain").First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if row.Value != "panel.example" {
		t.Errorf("webDomain = %q, want the original domain", row.Value)
	}
}

func TestPrepareNodeRestoreRejectsWhatIsNotABackup(t *testing.T) {
	_, err := PrepareNodeRestore(uploadFile{bytes.NewReader([]byte("not a database"))}, NodeRestoreOptions{Token: "token"})
	if err == nil || !strings.Contains(err.Error(), "SQLite") && !strings.Contains(err.Error(), "db file format") {
		t.Fatalf("error = %v, want an invalid database error", err)
	}
	if _, err := PrepareNodeRestore(uploadFile{bytes.NewReader(nil)}, NodeRestoreOptions{Token: "  "}); err == nil {
		t.Fatal("a missing token was accepted")
	}
}

func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o600)
}
