package api

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
)

const apiNodeBackupFixture = "SQLite format 3\x00node-backup-bytes"

func addBackupNode(t *testing.T, rawURL, name string) uint {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	node := &model.Node{
		Name: name, Enable: true, Scheme: u.Scheme, Address: u.Hostname(),
		Port: port, BasePath: "/app/", Token: "node-token",
		TLSVerification: "verify", AllowPrivate: true,
	}
	if err := database.GetDB().Create(node).Error; err != nil {
		t.Fatal(err)
	}
	return node.Id
}

func rawPanelGet(t *testing.T, srv *httptest.Server, path, cookie string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/"+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, body
}

func TestNodeBackupEndpointProxiesOneNodesBackup(t *testing.T) {
	var gotExclude, gotToken string
	nodeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/apiv2/getdb" {
			t.Errorf("node path = %s", r.URL.Path)
		}
		gotToken = r.Header.Get("Token")
		gotExclude = r.URL.Query().Get("exclude")
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, apiNodeBackupFixture)
	}))
	t.Cleanup(nodeServer.Close)

	panel := httptest.NewServer(loginEngine(t))
	t.Cleanup(panel.Close)
	cookie := login(t, panel, "admin", "admin")
	id := addBackupNode(t, nodeServer.URL, "de")

	resp, body := rawPanelGet(t, panel, "nodeBackup?node="+strconv.FormatUint(uint64(id), 10)+"&exclude=stats,changes", cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body = %s", resp.StatusCode, body)
	}
	if resp.Header.Get("Content-Type") != "application/octet-stream" {
		t.Errorf("content type = %q", resp.Header.Get("Content-Type"))
	}
	disp := resp.Header.Get("Content-Disposition")
	if !strings.Contains(disp, `filename="s-ui_de_`) || !strings.HasSuffix(disp, `.db"`) {
		t.Errorf("content disposition = %q", disp)
	}
	if string(body) != apiNodeBackupFixture {
		t.Errorf("body = %q, want the node's backup", body)
	}
	if gotToken != "node-token" || gotExclude != "stats,changes" {
		t.Errorf("node received token %q exclude %q", gotToken, gotExclude)
	}
}

func TestNodeBackupEndpointReportsANodesFailure(t *testing.T) {
	nodeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":false,"msg":"invalid token","obj":null}`)
	}))
	t.Cleanup(nodeServer.Close)

	panel := httptest.NewServer(loginEngine(t))
	t.Cleanup(panel.Close)
	cookie := login(t, panel, "admin", "admin")
	id := addBackupNode(t, nodeServer.URL, "de")

	_, body := rawPanelGet(t, panel, "nodeBackup?node="+strconv.FormatUint(uint64(id), 10), cookie)
	if !strings.Contains(string(body), `"success":false`) || !strings.Contains(string(body), "invalid token") {
		t.Fatalf("answer = %s, want the node's refusal", body)
	}
}

func TestNodeBackupsArchiveCarriesPanelNodeAndFailures(t *testing.T) {
	var goodExclude string
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		goodExclude = r.URL.Query().Get("exclude")
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, apiNodeBackupFixture)
	}))
	t.Cleanup(good.Close)
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":false,"msg":"database is busy","obj":null}`)
	}))
	t.Cleanup(bad.Close)

	panel := httptest.NewServer(loginEngine(t))
	t.Cleanup(panel.Close)
	cookie := login(t, panel, "admin", "admin")
	addBackupNode(t, good.URL, "de")
	addBackupNode(t, bad.URL, "fr")

	resp, body := rawPanelGet(t, panel, "nodeBackups?exclude=stats", cookie)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body = %s", resp.StatusCode, body)
	}
	if resp.Header.Get("Content-Type") != "application/zip" {
		t.Errorf("content type = %q", resp.Header.Get("Content-Type"))
	}
	if resp.Header.Get("X-Node-Backup-Errors") != "1" {
		t.Errorf("error header = %q, want 1", resp.Header.Get("X-Node-Backup-Errors"))
	}
	if goodExclude != "stats" {
		t.Errorf("node exclude = %q, want stats", goodExclude)
	}

	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	entries := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		entries[f.Name] = data
	}
	var mainFound, deFound, errorsFound bool
	for name, data := range entries {
		switch {
		case strings.HasPrefix(name, "s-ui_") && strings.HasSuffix(name, ".db"):
			mainFound = len(data) > len("SQLite format 3\x00") && strings.HasPrefix(string(data), "SQLite format 3\x00")
		case strings.HasPrefix(name, "node-de_") && strings.HasSuffix(name, ".db"):
			deFound = string(data) == apiNodeBackupFixture
			if strings.Contains(name, "fr") {
				t.Errorf("failed node got an archive entry: %s", name)
			}
		case name == "node-errors.txt":
			errorsFound = strings.Contains(string(data), "fr") && strings.Contains(string(data), "database is busy")
		default:
			t.Errorf("unexpected archive entry %s", name)
		}
	}
	if !mainFound || !deFound || !errorsFound {
		t.Errorf("archive entries = %v (main %v, de %v, errors %v)", keysOf(entries), mainFound, deFound, errorsFound)
	}
}

func keysOf[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
