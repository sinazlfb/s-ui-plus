package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/database/model"
)

// testNodeFor builds the node record that reaches an httptest server: its
// address is loopback, so private addresses have to be allowed.
func testNodeFor(t *testing.T, rawURL string) *model.Node {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return &model.Node{
		Name:            "node",
		Enable:          true,
		Scheme:          u.Scheme,
		Address:         u.Hostname(),
		Port:            port,
		BasePath:        "/app/",
		Token:           "token",
		TLSVerification: "verify",
		AllowPrivate:    true,
	}
}

func statusHandler(t *testing.T, body string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/apiv2/status" {
			t.Errorf("status path = %s, want /app/apiv2/status", r.URL.Path)
		}
		if r.Header.Get("Token") != "token" {
			t.Errorf("token header = %q", r.Header.Get("Token"))
		}
		if r.URL.Query().Get("r") != "cpu,mem,net,sys,sbd" {
			t.Errorf("r = %q", r.URL.Query().Get("r"))
		}
		_, _ = io.WriteString(w, body)
	}
}

func TestNodeStatusReportsFigures(t *testing.T) {
	srv := httptest.NewServer(statusHandler(t,
		`{"success":true,"msg":"","obj":{"cpu":12.5,"mem":{"current":100,"total":400},"net":{"sent":30,"recv":40},"sbd":{"running":true,"stats":{"uptime":2592000}},"sys":{"appVersion":"1.6.12","coreVersion":"1.14.10","hostName":"de"}}}`))
	t.Cleanup(srv.Close)

	status := (&NodeService{}).statusOf(testNodeFor(t, srv.URL))
	if !status.OK {
		t.Fatalf("status = %+v, want ok", status)
	}
	if status.CPU != 12.5 || status.MemCurrent != 100 || status.MemTotal != 400 {
		t.Errorf("cpu/mem = %v %v/%v", status.CPU, status.MemCurrent, status.MemTotal)
	}
	if status.NetSent != 30 || status.NetRecv != 40 {
		t.Errorf("net = %v/%v", status.NetSent, status.NetRecv)
	}
	if !status.SingboxRunning || status.PanelVersion != "1.6.12" || status.SingboxVersion != "1.14.10" || status.HostName != "de" {
		t.Errorf("versions = %+v", status)
	}
	if status.SingboxUptime != 2592000 {
		t.Errorf("singbox uptime = %d, want 2592000", status.SingboxUptime)
	}
}

func TestNodeStatusReportsRefusal(t *testing.T) {
	srv := httptest.NewServer(statusHandler(t, `{"success":false,"msg":"invalid token","obj":null}`))
	t.Cleanup(srv.Close)

	status := (&NodeService{}).statusOf(testNodeFor(t, srv.URL))
	if status.OK || !strings.Contains(status.Error, "invalid token") {
		t.Errorf("status = %+v, want the node's refusal", status)
	}
}

func TestNodeStatusReportsAnswersThatAreNotPanelAnswers(t *testing.T) {
	html := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "<html>login</html>")
	}))
	t.Cleanup(html.Close)
	status := (&NodeService{}).statusOf(testNodeFor(t, html.URL))
	if status.OK || !strings.Contains(status.Error, "not a panel answer") {
		t.Errorf("html answer = %+v, want a base path error", status)
	}

	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/app/login", http.StatusTemporaryRedirect)
	}))
	t.Cleanup(redirect.Close)
	status = (&NodeService{}).statusOf(testNodeFor(t, redirect.URL))
	if status.OK || !strings.Contains(status.Error, "HTTP 307") {
		t.Errorf("redirect answer = %+v, want the HTTP status named", status)
	}
}

func TestNodeNeedsAllowPrivateForLoopback(t *testing.T) {
	srv := httptest.NewServer(statusHandler(t, `{"success":true,"msg":"","obj":{}}`))
	t.Cleanup(srv.Close)

	node := testNodeFor(t, srv.URL)
	node.AllowPrivate = false
	status := (&NodeService{}).statusOf(node)
	if status.OK || !strings.Contains(status.Error, "not public") {
		t.Errorf("status = %+v, want the private address refused", status)
	}

	node.AllowPrivate = true
	if status := (&NodeService{}).statusOf(node); !status.OK {
		t.Errorf("status with private addresses allowed = %+v", status)
	}
}

func TestNodeTLSVerificationModes(t *testing.T) {
	srv := httptest.NewTLSServer(statusHandler(t, `{"success":true,"msg":"","obj":{}}`))
	t.Cleanup(srv.Close)

	base := testNodeFor(t, srv.URL)
	if base.Scheme != "https" {
		t.Fatalf("scheme = %q, want https", base.Scheme)
	}

	verify := *base
	verify.TLSVerification = "verify"
	if status := (&NodeService{}).statusOf(&verify); status.OK {
		t.Error("a self-signed certificate passed the default CA check")
	}

	skip := *base
	skip.TLSVerification = "skip"
	if status := (&NodeService{}).statusOf(&skip); !status.OK {
		t.Errorf("skip status = %+v, want ok", status)
	}

	sum := sha256.Sum256(srv.Certificate().Raw)
	pinned := *base
	pinned.TLSVerification = "pin"
	pinned.TLSPin = hex.EncodeToString(sum[:])
	if status := (&NodeService{}).statusOf(&pinned); !status.OK {
		t.Errorf("pinned status = %+v, want ok", status)
	}

	wrongPin := pinned
	wrongPin.TLSPin = strings.Repeat("00", 32)
	if status := (&NodeService{}).statusOf(&wrongPin); status.OK || !strings.Contains(status.Error, "pinned SHA-256") {
		t.Errorf("wrong pin status = %+v, want the mismatch named", status)
	}
}

func TestSaveOnNodePostsThePanelForm(t *testing.T) {
	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/apiv2/save" || r.Method != http.MethodPost {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Token") != "token" {
			t.Errorf("token header = %q", r.Header.Get("Token"))
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		got = r.PostForm
		_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{}}`)
	}))
	t.Cleanup(srv.Close)

	node := testNodeFor(t, srv.URL)
	err := (&NodeService{}).SaveOnNode(node, "inbounds", "new", `{"tag":"de-443","type":"vless"}`, "1,2", "")
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"object":    "inbounds",
		"action":    "new",
		"data":      `{"tag":"de-443","type":"vless"}`,
		"initUsers": "1,2",
	} {
		if got.Get(key) != want {
			t.Errorf("form %s = %q, want %q", key, got.Get(key), want)
		}
	}

	refused := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"success":false,"msg":"save: tag is already in use","obj":null}`)
	}))
	t.Cleanup(refused.Close)
	err = (&NodeService{}).SaveOnNode(testNodeFor(t, refused.URL), "inbounds", "new", `{}`, "", "")
	if err == nil || !strings.Contains(err.Error(), "tag is already in use") {
		t.Errorf("refused save = %v, want the node's message", err)
	}
}

func TestNodeListReturnsTheNodesObject(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/apiv2/tls" || r.URL.Query().Get("id") != "" {
			t.Errorf("request = %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"tls":[{"id":1,"name":"cert"}]}}`)
	}))
	t.Cleanup(srv.Close)

	raw, err := (&NodeService{}).NodeList(testNodeFor(t, srv.URL), "tls", "")
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `[{"id":1,"name":"cert"}]` {
		t.Errorf("tls = %s, want the node's tls list", raw)
	}

	withId := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("id") != "7" {
			t.Errorf("id query = %q, want 7", r.URL.Query().Get("id"))
		}
		_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"inbounds":[{"id":7,"tag":"de"}]}}`)
	}))
	t.Cleanup(withId.Close)
	raw, err = (&NodeService{}).NodeList(testNodeFor(t, withId.URL), "inbounds", "7")
	if err != nil || string(raw) != `[{"id":7,"tag":"de"}]` {
		t.Errorf("inbound = %s, %v; want the node's inbound", raw, err)
	}
}

func TestListNodeInboundsMarksNodeAndKeepsGoing(t *testing.T) {
	db := clientTestDB(t)
	inboundsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/apiv2/inbounds" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Token") != "token" {
			t.Errorf("token header = %q", r.Header.Get("Token"))
		}
		_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"inbounds":[{"id":1,"tag":"de-443","type":"vless","enable":true}]}}`)
	}))
	t.Cleanup(inboundsSrv.Close)

	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()

	nodes := NodeService{}
	first := testNodeFor(t, inboundsSrv.URL)
	first.Name = "de"
	fields, _ := json.Marshal(first)
	if err := nodes.Save(db, "new", fields); err != nil {
		t.Fatal(err)
	}
	// Saved with the normalized fields over http: the node row keeps the port.
	var saved model.Node
	if err := db.Where("name = ?", "de").First(&saved).Error; err != nil {
		t.Fatal(err)
	}
	second := testNodeFor(t, deadURL)
	second.Name = "down"
	fields, _ = json.Marshal(second)
	if err := nodes.Save(db, "new", fields); err != nil {
		t.Fatal(err)
	}

	inbounds, errs := nodes.ListNodeInbounds()
	if len(inbounds) != 1 {
		t.Fatalf("inbounds = %v, want the one from the reachable node", inbounds)
	}
	if inbounds[0]["node_id"] != saved.Id || inbounds[0]["node_name"] != "de" {
		t.Errorf("inbound = %v, want it marked with its node", inbounds[0])
	}
	if len(errs) != 1 || errs[0].Name != "down" || errs[0].Error == "" {
		t.Errorf("errors = %+v, want the unreachable node named", errs)
	}
}

func TestListNodeClientsMarksNodeAndKeepsGoing(t *testing.T) {
	db := clientTestDB(t)
	clientsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/apiv2/clients" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Token") != "token" {
			t.Errorf("token header = %q", r.Header.Get("Token"))
		}
		_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"clients":[{"id":5,"name":"bob","enable":true,"inbounds":[7]}]}}`)
	}))
	t.Cleanup(clientsSrv.Close)

	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()

	nodes := NodeService{}
	first := testNodeFor(t, clientsSrv.URL)
	first.Name = "de"
	fields, _ := json.Marshal(first)
	if err := nodes.Save(db, "new", fields); err != nil {
		t.Fatal(err)
	}
	var saved model.Node
	if err := db.Where("name = ?", "de").First(&saved).Error; err != nil {
		t.Fatal(err)
	}
	second := testNodeFor(t, deadURL)
	second.Name = "down"
	fields, _ = json.Marshal(second)
	if err := nodes.Save(db, "new", fields); err != nil {
		t.Fatal(err)
	}

	clients, errs := nodes.ListNodeClients()
	if len(clients) != 1 {
		t.Fatalf("clients = %v, want the one from the reachable node", clients)
	}
	if clients[0]["node_id"] != saved.Id || clients[0]["node_name"] != "de" {
		t.Errorf("client = %v, want it marked with its node", clients[0])
	}
	if len(errs) != 1 || errs[0].Name != "down" || errs[0].Error == "" {
		t.Errorf("errors = %+v, want the unreachable node named", errs)
	}
}

func TestNodeSubURIReadsTheNodesSubBase(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/apiv2/load" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"subURI":"https://node.example:2096/sub/","clients":[]}}`)
	}))
	t.Cleanup(srv.Close)

	subURI, err := (&NodeService{}).NodeSubURI(testNodeFor(t, srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	if subURI != "https://node.example:2096/sub/" {
		t.Errorf("subURI = %q, want the node's subscription base", subURI)
	}

	bare := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{}}`)
	}))
	t.Cleanup(bare.Close)
	if _, err := (&NodeService{}).NodeSubURI(testNodeFor(t, bare.URL)); err == nil {
		t.Error("an answer without a subscription URI was accepted")
	}
}

func TestNodeStatsForwardsTheQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/apiv2/stats" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("resource") != "user" || r.URL.Query().Get("tag") != "bob" || r.URL.Query().Get("limit") != "1" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"stats":{"0":[10,20]},"startTime":1,"bucketSpan":60,"numBuckets":1}}`)
	}))
	t.Cleanup(srv.Close)

	raw, err := (&NodeService{}).NodeStats(testNodeFor(t, srv.URL), url.Values{"resource": {"user"}, "tag": {"bob"}, "limit": {"1"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"stats"`) {
		t.Errorf("stats = %s, want the node's history", raw)
	}
}

func TestStatusesPollsEveryEnabledNode(t *testing.T) {
	db := clientTestDB(t)
	srv := httptest.NewServer(statusHandler(t, `{"success":true,"msg":"","obj":{"cpu":1}}`))
	t.Cleanup(srv.Close)

	nodes := NodeService{}
	enabled := testNodeFor(t, srv.URL)
	enabled.Name = "on"
	fields, _ := json.Marshal(enabled)
	if err := nodes.Save(db, "new", fields); err != nil {
		t.Fatal(err)
	}
	disabled := testNodeFor(t, srv.URL)
	disabled.Name = "off"
	disabled.Enable = false
	fields, _ = json.Marshal(disabled)
	if err := nodes.Save(db, "new", fields); err != nil {
		t.Fatal(err)
	}

	statuses, err := nodes.Statuses()
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != 1 {
		t.Fatalf("statuses = %v, want the enabled node only", statuses)
	}
	for _, status := range statuses {
		if !status.OK || status.CPU != 1 {
			t.Errorf("status = %+v, want the enabled node's answer", status)
		}
	}
}
