package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/core"
	"github.com/alireza0/s-ui/service"
)

// A node is another panel with the same token API: the panel's own saves and
// loads are forwarded to it, and its inbounds and status are read from it.
func TestNodesForwardToTheNodePanel(t *testing.T) {
	// The panel's save runs against its core, which the app starts at boot.
	coreInstance := core.NewCore()
	service.NewConfigService(coreInstance)
	t.Cleanup(func() {
		_ = coreInstance.Stop()
		service.NewConfigService(nil)
	})

	panel := httptest.NewServer(loginEngine(t))
	t.Cleanup(panel.Close)

	var saved url.Values
	var tokenHeader string
	var statsQuery string
	node := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenHeader = r.Header.Get("Token")
		switch r.URL.Path {
		case "/app/apiv2/status":
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"cpu":3,"mem":{"current":1,"total":4},"net":{"sent":7,"recv":8},"sbd":{"running":true},"sys":{"appVersion":"1.6.12","coreVersion":"1.14.10","hostName":"de"}}}`)
		case "/app/apiv2/inbounds":
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"inbounds":[{"id":7,"tag":"de-443","type":"vless","enable":true,"listen_port":443}]}}`)
		case "/app/apiv2/tls":
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"tls":[{"id":2,"name":"de-cert"}]}}`)
		case "/app/apiv2/clients":
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"clients":[{"id":5,"name":"bob","enable":true,"group":"","inbounds":[7]}]}}`)
		case "/app/apiv2/load":
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"subURI":"https://de.example:2096/sub/"}}`)
		case "/app/apiv2/stats":
			statsQuery = r.URL.RawQuery
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"stats":{"0":[1,2]},"startTime":1,"bucketSpan":60,"numBuckets":1}}`)
		case "/app/apiv2/save":
			_ = r.ParseForm()
			saved = r.PostForm
			_, _ = io.WriteString(w, `{"success":true,"msg":"save","obj":{}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(node.Close)

	u, err := url.Parse(node.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	nodeData, err := json.Marshal(map[string]any{
		"name": "de", "scheme": "http", "address": u.Hostname(), "port": port,
		"basePath": "app", "token": "node-token", "allowPrivate": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	cookie := login(t, panel, "admin", "admin")

	// Test Connection before the node is saved.
	status, body, _ := panelRequest(t, panel, http.MethodPost, "nodeTest", url.Values{"data": {string(nodeData)}}, cookie)
	if status != http.StatusOK {
		t.Fatalf("nodeTest status = %d: %s", status, body)
	}
	var reply struct {
		Success bool
		Msg     string
		Obj     struct {
			OK           bool
			Error        string
			PanelVersion string `json:"panelVersion"`
		}
	}
	if err := json.Unmarshal([]byte(body), &reply); err != nil {
		t.Fatal(err)
	}
	if !reply.Success || !reply.Obj.OK || reply.Obj.PanelVersion != "1.6.12" {
		t.Fatalf("nodeTest = %s", body)
	}
	if tokenHeader != "node-token" {
		t.Errorf("token header = %q, want the node's token", tokenHeader)
	}

	// Save the node: the base path is normalized and it starts enabled.
	_, body, _ = panelRequest(t, panel, http.MethodPost, "save", url.Values{
		"object": {"nodes"}, "action": {"new"}, "data": {string(nodeData)},
	}, cookie)
	if err := json.Unmarshal([]byte(body), &reply); err != nil {
		t.Fatal(err)
	}
	if !reply.Success {
		t.Fatalf("saving the node = %s", body)
	}
	var savedNode struct {
		Obj struct {
			Nodes []struct {
				Id       uint
				BasePath string `json:"basePath"`
				Enable   bool
			}
		}
	}
	if err := json.Unmarshal([]byte(body), &savedNode); err != nil {
		t.Fatal(err)
	}
	if len(savedNode.Obj.Nodes) != 1 || savedNode.Obj.Nodes[0].BasePath != "/app/" || !savedNode.Obj.Nodes[0].Enable {
		t.Fatalf("created node = %s", body)
	}
	nodeId := strconv.FormatUint(uint64(savedNode.Obj.Nodes[0].Id), 10)

	// The node's inbounds are listed with the node on each one.
	_, body, _ = panelRequest(t, panel, http.MethodGet, "nodeInbounds", nil, cookie)
	var nodeInbounds struct {
		Obj struct {
			Inbounds []map[string]any
			Errors   []map[string]any
		}
	}
	if err := json.Unmarshal([]byte(body), &nodeInbounds); err != nil {
		t.Fatal(err)
	}
	if len(nodeInbounds.Obj.Inbounds) != 1 || nodeInbounds.Obj.Inbounds[0]["node_name"] != "de" || len(nodeInbounds.Obj.Errors) != 0 {
		t.Fatalf("nodeInbounds = %s", body)
	}
	if nodeInbounds.Obj.Inbounds[0]["node_id"] == nil {
		t.Errorf("node inbound = %v, want its node id on it", nodeInbounds.Obj.Inbounds[0])
	}

	// The node's clients are listed with the node on each one too, so the
	// Clients page can show and edit them.
	_, body, _ = panelRequest(t, panel, http.MethodGet, "nodeClients", nil, cookie)
	var nodeClients struct {
		Obj struct {
			Clients []map[string]any
			Errors  []map[string]any
		}
	}
	if err := json.Unmarshal([]byte(body), &nodeClients); err != nil {
		t.Fatal(err)
	}
	if len(nodeClients.Obj.Clients) != 1 || nodeClients.Obj.Clients[0]["node_name"] != "de" ||
		nodeClients.Obj.Clients[0]["name"] != "bob" || nodeClients.Obj.Clients[0]["node_id"] == nil {
		t.Fatalf("nodeClients = %s", body)
	}

	// One object of the node, read the way the inbound form reads it.
	for path, want := range map[string]string{
		"inbounds?node=" + nodeId + "&id=7": `"tag":"de-443"`,
		"tls?node=" + nodeId:                `"name":"de-cert"`,
		"clients?node=" + nodeId:            `"name":"bob"`,
	} {
		_, body, _ = panelRequest(t, panel, http.MethodGet, path, nil, cookie)
		if !strings.Contains(body, want) {
			t.Errorf("%s = %s, want %s", path, body, want)
		}
	}

	// A save on the node goes to the node and writes nothing here.
	_, body, _ = panelRequest(t, panel, http.MethodPost, "save", url.Values{
		"object": {"inbounds"}, "action": {"new"}, "data": {`{"tag":"de-443","type":"vless"}`},
		"initUsers": {"5"}, "node": {nodeId},
	}, cookie)
	if !strings.Contains(body, `"success":true`) {
		t.Fatalf("node save = %s", body)
	}
	if saved.Get("object") != "inbounds" || saved.Get("action") != "new" ||
		saved.Get("data") != `{"tag":"de-443","type":"vless"}` || saved.Get("initUsers") != "5" {
		t.Errorf("the node received %v", saved)
	}
	_, body, _ = panelRequest(t, panel, http.MethodGet, "inbounds", nil, cookie)
	var localInbounds struct {
		Obj struct {
			Inbounds []map[string]any
		}
	}
	if err := json.Unmarshal([]byte(body), &localInbounds); err != nil {
		t.Fatal(err)
	}
	if len(localInbounds.Obj.Inbounds) != 0 {
		t.Errorf("this panel's inbounds = %s, want none written locally", body)
	}

	// A client saved on the node goes to the node the same way.
	_, body, _ = panelRequest(t, panel, http.MethodPost, "save", url.Values{
		"object": {"clients"}, "action": {"new"},
		"data": {`{"name":"carol","inbounds":[7]}`}, "node": {nodeId},
	}, cookie)
	if !strings.Contains(body, `"success":true`) {
		t.Fatalf("node client save = %s", body)
	}
	if saved.Get("object") != "clients" || saved.Get("action") != "new" || saved.Get("data") != `{"name":"carol","inbounds":[7]}` {
		t.Errorf("the node received %v", saved)
	}
	_, body, _ = panelRequest(t, panel, http.MethodGet, "clients", nil, cookie)
	var localClients struct {
		Obj struct {
			Clients []map[string]any
		}
	}
	if err := json.Unmarshal([]byte(body), &localClients); err != nil {
		t.Fatal(err)
	}
	if len(localClients.Obj.Clients) != 0 {
		t.Errorf("this panel's clients = %s, want none written locally", body)
	}

	// The node's subscription base and a node client's traffic history come
	// from the node, on the paths its own subscription and chart use.
	_, body, _ = panelRequest(t, panel, http.MethodGet, "nodeSubURI?node="+nodeId, nil, cookie)
	if !strings.Contains(body, `"subURI":"https://de.example:2096/sub/"`) {
		t.Errorf("nodeSubURI = %s", body)
	}
	_, body, _ = panelRequest(t, panel, http.MethodGet, "stats?resource=user&tag=bob&limit=1&node="+nodeId, nil, cookie)
	if !strings.Contains(body, `"stats"`) || !strings.Contains(statsQuery, "tag=bob") || !strings.Contains(statsQuery, "resource=user") {
		t.Errorf("stats on node = %s (node query %q)", body, statsQuery)
	}

	// Status of every enabled node.
	_, body, _ = panelRequest(t, panel, http.MethodGet, "nodeStatus", nil, cookie)
	var envelope struct {
		Success bool
		Obj     map[string]map[string]any
	}
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		t.Fatal(err)
	}
	nodeStatus, ok := envelope.Obj[nodeId]
	if !ok || nodeStatus["ok"] != true || nodeStatus["singboxVersion"] != "1.14.10" {
		t.Errorf("nodeStatus = %s, want the node's status", body)
	}
}
