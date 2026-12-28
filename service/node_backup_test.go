package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

var nodeBackupFixture = append([]byte("SQLite format 3\x00"), []byte("node-backup-body")...)

func TestNodeBackupDownloadsTheNodesDatabase(t *testing.T) {
	var gotExclude string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/apiv2/getdb" {
			t.Errorf("path = %s, want /app/apiv2/getdb", r.URL.Path)
		}
		if r.Header.Get("Token") != "token" {
			t.Errorf("token header = %q", r.Header.Get("Token"))
		}
		gotExclude = r.URL.Query().Get("exclude")
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(nodeBackupFixture)
	}))
	t.Cleanup(srv.Close)

	data, err := (&NodeService{}).NodeBackup(testNodeFor(t, srv.URL), "stats,changes")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(nodeBackupFixture) {
		t.Errorf("backup = %q, want the node's bytes", data)
	}
	if gotExclude != "stats,changes" {
		t.Errorf("exclude = %q, want stats,changes", gotExclude)
	}
}

func TestNodeBackupReportsTheNodesRefusal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":false,"msg":"invalid token","obj":null}`)
	}))
	t.Cleanup(srv.Close)

	_, err := (&NodeService{}).NodeBackup(testNodeFor(t, srv.URL), "")
	if err == nil || !strings.Contains(err.Error(), "invalid token") {
		t.Fatalf("error = %v, want the node's message", err)
	}
}

func TestNodeBackupRejectsWhatIsNotADatabase(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, "<html>not a backup</html>")
	}))
	t.Cleanup(srv.Close)

	_, err := (&NodeService{}).NodeBackup(testNodeFor(t, srv.URL), "")
	if err == nil || !strings.Contains(err.Error(), "database backup") {
		t.Fatalf("error = %v, want a database backup error", err)
	}
}

func TestNodeBackupsReadsEachEnabledNodeAndKeepsFailures(t *testing.T) {
	db := clientTestDB(t)
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(nodeBackupFixture)
	}))
	t.Cleanup(good.Close)
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":false,"msg":"database is busy","obj":null}`)
	}))
	t.Cleanup(bad.Close)
	var disabledCalls atomic.Int32
	disabled := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		disabledCalls.Add(1)
		_, _ = w.Write([]byte("should not be called"))
	}))
	t.Cleanup(disabled.Close)

	mk := func(name string, url string, enable bool) {
		node := testNodeFor(t, url)
		node.Name = name
		node.Enable = enable
		if err := db.Create(node).Error; err != nil {
			t.Fatal(err)
		}
	}
	mk("good", good.URL, true)
	mk("bad", bad.URL, true)
	mk("off", disabled.URL, false)

	results, err := (&NodeService{}).NodeBackups("stats")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %d, want the two enabled nodes", len(results))
	}
	if results[0].Name != "good" || string(results[0].Data) != string(nodeBackupFixture) || results[0].Error != "" {
		t.Errorf("good result = %+v", results[0])
	}
	if results[1].Name != "bad" || results[1].Data != nil || !strings.Contains(results[1].Error, "database is busy") {
		t.Errorf("bad result = %+v", results[1])
	}
	if disabledCalls.Load() != 0 {
		t.Errorf("the disabled node was asked %d time(s)", disabledCalls.Load())
	}
}
