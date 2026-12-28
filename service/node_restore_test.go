package service

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
)

func shortRestoreTiming(t *testing.T) {
	t.Helper()
	previous := nodeRestoreTiming
	nodeRestoreTiming = struct {
		settle time.Duration
		poll   time.Duration
		wait   time.Duration
	}{settle: 10 * time.Millisecond, poll: 10 * time.Millisecond, wait: 2 * time.Second}
	t.Cleanup(func() { nodeRestoreTiming = previous })
}

func TestRestoreBackupSavesConnectionAndFollowsMovedPanel(t *testing.T) {
	shortRestoreTiming(t)
	db := clientTestDB(t)

	var imported []byte
	var importToken string
	var statusToken string
	var statusCalls atomic.Int32
	var pathMoved atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
				imported, _ = io.ReadAll(file)
				file.Close()
			}
			pathMoved.Store(true)
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"clearedTls":["webCertFile"],"panelMoved":true,"panel":{"domain":"","port":`+
				`2095,"path":"/new/","tls":false}}}`)
		case strings.HasPrefix(r.URL.Path, "/new/apiv2/status") && pathMoved.Load():
			statusToken = r.Header.Get("Token")
			statusCalls.Add(1)
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"sys":{"appVersion":"1.7.1"}}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	node := testNodeFor(t, server.URL)
	node.Name = "de"
	node.Token = "new-token"
	node.BasePath = "/app/"
	if err := db.Create(node).Error; err != nil {
		t.Fatal(err)
	}
	// The restored panel listens on the same random test port the node is
	// reached at; the response swaps in that port so following it works.
	port := node.Port
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
				imported, _ = io.ReadAll(file)
				file.Close()
			}
			pathMoved.Store(true)
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, fmt.Sprintf(`{"success":true,"msg":"","obj":{"clearedTls":["webCertFile"],"panelMoved":true,"panel":{"domain":"","port":%d,"path":"/new/","tls":false}}}`, port))
		case strings.HasPrefix(r.URL.Path, "/new/apiv2/status") && pathMoved.Load():
			statusToken = r.Header.Get("Token")
			statusCalls.Add(1)
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"sys":{"appVersion":"1.7.1"}}}`)
		default:
			http.NotFound(w, r)
		}
	})
	backup := append([]byte("SQLite format 3\x00"), []byte("prepared")...)
	result, err := (&NodeService{}).RestoreBackup(node, backup)
	if err != nil {
		t.Fatal(err)
	}
	if importToken != "new-token" || string(imported) != string(backup) {
		t.Errorf("node received token %q backup %q", importToken, imported)
	}
	if !result.Reachable || result.Warning != "" {
		t.Errorf("result = %+v, want reachable", result)
	}
	if !result.PanelMoved || len(result.ClearedTls) != 1 || result.ClearedTls[0] != "webCertFile" {
		t.Errorf("result = %+v", result)
	}
	if statusCalls.Load() == 0 || statusToken != "new-token" {
		t.Errorf("status calls = %d token %q", statusCalls.Load(), statusToken)
	}
	if node.BasePath != "/new/" || node.Scheme != "http" || node.Token != "new-token" {
		t.Errorf("node after restore = %+v", node)
	}
	var stored model.Node
	if err := database.GetDB().First(&stored, node.Id).Error; err != nil {
		t.Fatal(err)
	}
	if stored.BasePath != "/new/" || stored.Token != "new-token" || stored.Scheme != "http" {
		t.Errorf("stored node = %+v", stored)
	}
}

func TestRestoreBackupWarnsWhenTheNodeDoesNotComeBack(t *testing.T) {
	shortRestoreTiming(t)
	db := clientTestDB(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/importdb") {
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"clearedTls":[]}}`)
			return
		}
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	t.Cleanup(server.Close)

	node := testNodeFor(t, server.URL)
	node.Name = "off"
	if err := db.Create(node).Error; err != nil {
		t.Fatal(err)
	}
	result, err := (&NodeService{}).RestoreBackup(node, []byte("backup"))
	if err != nil {
		t.Fatal(err)
	}
	if result.Reachable || result.Warning == "" || !strings.Contains(result.Warning, "did not answer after the restore") {
		t.Errorf("result = %+v, want an unreachable warning", result)
	}
}
