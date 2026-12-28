package api

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func nodeRestoreRequest(t *testing.T, srv *httptest.Server, cookie string, fields map[string]string, backup []byte) (int, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	part, err := writer.CreateFormFile("db", "node.db")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(backup); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/nodeRestore", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	answer, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(answer)
}

func mainBackupFixture(t *testing.T) []byte {
	t.Helper()
	if err := database.GetDB().Create(&model.Setting{Key: "webDomain", Value: "old.example"}).Error; err != nil {
		t.Fatal(err)
	}
	backup, err := database.GetDb("stats,changes")
	if err != nil {
		t.Fatal(err)
	}
	return backup
}

func TestNodeRestoreEndpointSendsTokenUpdatesAddressAndSavesConnection(t *testing.T) {
	panel := httptest.NewServer(loginEngine(t))
	t.Cleanup(panel.Close)
	cookie := login(t, panel, "admin", "admin")

	var uploaded []byte
	var importToken string
	var statusToken string
	nodeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/app/apiv2/importdb" && r.Method == http.MethodPost:
			importToken = r.Header.Get("Token")
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("parse import form: %v", err)
			}
			file, _, err := r.FormFile("db")
			if err != nil {
				t.Errorf("import file: %v", err)
			} else {
				uploaded, _ = io.ReadAll(file)
				file.Close()
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"clearedTls":[],"panelMoved":false}}`)
		case strings.HasSuffix(r.URL.Path, "/apiv2/status"):
			statusToken = r.Header.Get("Token")
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(nodeServer.Close)
	u, err := url.Parse(nodeServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	nodePort, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	node := &model.Node{
		Name: "de", Enable: true, Scheme: "http", Address: "old.example", Port: 1,
		BasePath: "/app/", Token: "old-token", TLSVerification: "verify", AllowPrivate: false,
	}
	if err := database.GetDB().Create(node).Error; err != nil {
		t.Fatal(err)
	}
	backup := mainBackupFixture(t)

	status, body := nodeRestoreRequest(t, panel, cookie, map[string]string{
		"node":          strconv.FormatUint(uint64(node.Id), 10),
		"scheme":        "http",
		"address":       "127.0.0.1",
		"port":          strconv.Itoa(nodePort),
		"basePath":      "/app/",
		"token":         "new-node-token",
		"allowPrivate":  "1",
		"updateAddress": "1",
	}, backup)
	if status != http.StatusOK {
		t.Fatalf("status = %d: %s", status, body)
	}
	var answer struct {
		Success bool   `json:"success"`
		Msg     string `json:"msg"`
		Obj     struct {
			Reachable bool `json:"reachable"`
			Node      struct {
				Id      uint   `json:"id"`
				Address string `json:"address"`
				Port    int    `json:"port"`
				Token   string `json:"token"`
			} `json:"node"`
		} `json:"obj"`
	}
	if err := json.Unmarshal([]byte(body), &answer); err != nil {
		t.Fatal(err)
	}
	if !answer.Success || !answer.Obj.Reachable || answer.Obj.Node.Address != "127.0.0.1" || answer.Obj.Node.Port != nodePort || answer.Obj.Node.Token != "new-node-token" {
		t.Fatalf("answer = %s", body)
	}
	if importToken != "new-node-token" || statusToken != "new-node-token" {
		t.Errorf("node received import token %q status token %q", importToken, statusToken)
	}

	// The backup sent to the node carries the panel's token and the updated
	// address setting, not the old one.
	path := filepath.Join(t.TempDir(), "uploaded.db")
	if err := os.WriteFile(path, uploaded, 0o600); err != nil {
		t.Fatal(err)
	}
	check, err := gorm.Open(sqlite.Open(path), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if sqlDB, e := check.DB(); e == nil {
			_ = sqlDB.Close()
		}
	}()
	var tok model.Tokens
	if err := check.Where("token = ?", "new-node-token").First(&tok).Error; err != nil {
		t.Errorf("uploaded backup has no node token: %v", err)
	}
	var setting model.Setting
	if err := check.Where("key = ?", "webDomain").First(&setting).Error; err != nil {
		t.Errorf("uploaded backup has no webDomain: %v", err)
	} else if setting.Value != "127.0.0.1" {
		t.Errorf("uploaded webDomain = %q, want 127.0.0.1", setting.Value)
	}

	// The node record now names the new server and token.
	if err := database.GetDB().First(node, node.Id).Error; err != nil {
		t.Fatal(err)
	}
	if node.Address != "127.0.0.1" || node.Port != nodePort || node.Token != "new-node-token" || !node.AllowPrivate {
		t.Errorf("stored node = %+v", node)
	}
}

func TestNodeRestoreEndpointRejectsABadBackupBeforeTouchingTheNode(t *testing.T) {
	panel := httptest.NewServer(loginEngine(t))
	t.Cleanup(panel.Close)
	cookie := login(t, panel, "admin", "admin")
	var calls int
	nodeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{}}`)
	}))
	t.Cleanup(nodeServer.Close)
	u, err := url.Parse(nodeServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	nodePort, _ := strconv.Atoi(u.Port())
	node := &model.Node{Name: "de", Enable: true, Scheme: "http", Address: "127.0.0.1", Port: nodePort,
		BasePath: "/app/", Token: "token", TLSVerification: "verify", AllowPrivate: true}
	if err := database.GetDB().Create(node).Error; err != nil {
		t.Fatal(err)
	}
	status, body := nodeRestoreRequest(t, panel, cookie, map[string]string{
		"node": strconv.FormatUint(uint64(node.Id), 10), "scheme": "http", "address": "127.0.0.1",
		"port": strconv.Itoa(nodePort), "basePath": "/app/", "token": "token", "allowPrivate": "1",
	}, []byte("not a database"))
	if status != http.StatusOK || !strings.Contains(body, `"success":false`) {
		t.Fatalf("answer = %d %s", status, body)
	}
	if calls != 0 {
		t.Errorf("the node was called %d time(s) for an invalid backup", calls)
	}
	if err := database.GetDB().First(node, node.Id).Error; err != nil {
		t.Fatal(err)
	}
	if node.Token != "token" {
		t.Errorf("node changed to %+v", node)
	}
}
