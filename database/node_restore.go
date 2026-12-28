package database

import (
	"io"
	"mime/multipart"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/util/common"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// maxNodeRestoreSize bounds the backup a node restore uploads.
const maxNodeRestoreSize = 256 << 20

// NodeRestoreOptions are the fields the panel writes into a node's backup
// before the node is asked to restore it.
type NodeRestoreOptions struct {
	// Token is the node API token the panel uses now. It is written into the
	// backup's tokens table so the connection survives the import replacing
	// the node's database.
	Token string
	// UpdateAddress replaces the old node address in the backup's panel and
	// subscription address settings when they still point at it. A new server
	// reached under a new address would otherwise answer only the old Host or
	// hand out links to the old server.
	UpdateAddress bool
	OldAddress    string
	NewAddress    string
}

// PrepareNodeRestore reads an uploaded node backup, checks that it is an s-ui
// database, and returns the bytes to send to the node. The backup is changed
// in a temporary copy: the original upload is left as it was.
func PrepareNodeRestore(file multipart.File, opts NodeRestoreOptions) ([]byte, error) {
	token := strings.TrimSpace(opts.Token)
	if token == "" {
		return nil, common.NewError("node API token must not be empty")
	}
	if strings.ContainsAny(token, "\r\n") {
		return nil, common.NewError("node API token must be a single line")
	}

	tmp, err := os.CreateTemp("", "s-ui-node-restore-*.db")
	if err != nil {
		return nil, err
	}
	path := tmp.Name()
	defer os.Remove(path)

	written, err := io.Copy(tmp, io.LimitReader(file, maxNodeRestoreSize+1))
	closeErr := tmp.Close()
	if err != nil {
		return nil, common.NewErrorf("Error saving backup: %v", err)
	}
	if closeErr != nil {
		return nil, common.NewErrorf("Error saving backup: %v", closeErr)
	}
	if written > maxNodeRestoreSize {
		return nil, common.NewError("the backup is too large")
	}

	handle, err := os.Open(path)
	if err != nil {
		return nil, common.NewErrorf("Error checking db file format: %v", err)
	}
	isValidDb, checkErr := IsSQLiteDB(handle)
	handle.Close()
	if checkErr != nil {
		return nil, common.NewErrorf("Error checking db file format: %v", checkErr)
	}
	if !isValidDb {
		return nil, common.NewError("Invalid db file format")
	}
	if err := validateImport(path); err != nil {
		return nil, err
	}

	candidate, err := gorm.Open(sqlite.Open(path), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		return nil, common.NewErrorf("Error opening backup: %v", err)
	}
	closed := false
	closeCandidate := func() {
		if closed {
			return
		}
		closed = true
		if sqlDB, e := candidate.DB(); e == nil {
			_ = sqlDB.Close()
		}
	}
	defer closeCandidate()

	// A backup from an older panel may predate one of these tables.
	if err := candidate.AutoMigrate(&model.User{}, &model.Tokens{}); err != nil {
		return nil, common.NewErrorf("Error preparing backup: %v", err)
	}
	var user model.User
	if err := candidate.Order("id").First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.NewError("the backup holds no admin user for the node's token")
		}
		return nil, common.NewErrorf("Error reading backup user: %v", err)
	}

	if opts.UpdateAddress {
		if err := replaceBackupAddress(candidate, opts.OldAddress, opts.NewAddress); err != nil {
			return nil, err
		}
	}

	if err := candidate.Where("token = ?", token).Delete(&model.Tokens{}).Error; err != nil {
		return nil, common.NewErrorf("Error preparing backup token: %v", err)
	}
	nodeToken := &model.Tokens{
		Token:  token,
		Desc:   "node restore",
		Expiry: 0,
		UserId: user.Id,
	}
	if err := candidate.Create(nodeToken).Error; err != nil {
		return nil, common.NewErrorf("Error writing backup token: %v", err)
	}
	closeCandidate()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, common.NewErrorf("Error reading prepared backup: %v", err)
	}
	return data, nil
}

// replaceBackupAddress rewrites the panel and subscription addresses stored in
// the backup when they name the node's old address. Values that hold a domain
// or an address of their own are left untouched.
func replaceBackupAddress(candidate *gorm.DB, oldAddress, newAddress string) error {
	oldHost := strings.Trim(strings.TrimSpace(oldAddress), "[]")
	newHost := strings.Trim(strings.TrimSpace(newAddress), "[]")
	if oldHost == "" || newHost == "" || strings.EqualFold(oldHost, newHost) {
		return nil
	}

	update := func(key string, replace func(string) (string, bool)) error {
		var row model.Setting
		if err := candidate.Where("key = ?", key).Limit(1).Find(&row).Error; err != nil {
			return common.NewErrorf("Error reading setting %s: %v", key, err)
		}
		if row.Id == 0 || row.Value == "" {
			return nil
		}
		next, ok := replace(row.Value)
		if !ok || next == row.Value {
			return nil
		}
		if err := candidate.Model(&model.Setting{}).Where("id = ?", row.Id).Update("value", next).Error; err != nil {
			return common.NewErrorf("Error updating setting %s: %v", key, err)
		}
		return nil
	}

	for _, key := range []string{"webDomain", "subDomain"} {
		if err := update(key, func(value string) (string, bool) {
			if !strings.EqualFold(strings.Trim(strings.TrimSpace(value), "[]"), oldHost) {
				return "", false
			}
			return newHost, true
		}); err != nil {
			return err
		}
	}
	return update("subURI", func(value string) (string, bool) {
		u, err := url.Parse(strings.TrimSpace(value))
		if err != nil || u.Host == "" {
			return "", false
		}
		if !strings.EqualFold(u.Hostname(), oldHost) {
			return "", false
		}
		port := u.Port()
		if port != "" {
			u.Host = net.JoinHostPort(newHost, port)
		} else if strings.Contains(newHost, ":") {
			u.Host = "[" + newHost + "]"
		} else {
			u.Host = newHost
		}
		return u.String(), true
	})
}
