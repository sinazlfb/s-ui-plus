package sub

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/service"

	"gopkg.in/yaml.v3"
)

// aggregateNode is a node holding a user of its own and one shared with the
// panel: its client of the shared user carries a link for an enabled inbound,
// one for a disabled inbound, and the same external link the panel's client
// has.
func aggregateNode(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Token") != "token" {
			t.Errorf("token header = %q", r.Header.Get("Token"))
		}
		switch r.URL.Path {
		case "/app/apiv2/inbounds":
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"inbounds":[
				{"id":1,"tag":"de-443","enable":true},
				{"id":2,"tag":"de-off","enable":false}
			]}}`)
		case "/app/apiv2/clients":
			switch r.URL.Query().Get("id") {
			case "":
				_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"clients":[
					{"id":5,"name":"alice","enable":true},
					{"id":7,"name":"onlynode","enable":true}
				]}}`)
			case "5":
				_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"clients":[{
					"id":5,"enable":true,"name":"alice","inbounds":[1],
					"config":{"vless":{"name":"alice","uuid":"11111111-1111-4111-8111-111111111111"}},
					"links":[
						{"type":"local","remark":"de-443","uri":"vless://11111111-1111-4111-8111-111111111111@de.example:443?type=tcp#de-443"},
						{"type":"local","remark":"de-off","uri":"vless://11111111-1111-4111-8111-111111111111@off.example:444?type=tcp#de-off"},
						{"type":"external","remark":"ext","uri":"https://ext.example/sub"}
					],
					"volume":10,"expiry":0,"up":1,"down":2
				}]}}`)
			case "7":
				_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"clients":[{
					"id":7,"enable":true,"name":"onlynode","inbounds":[1],
					"config":{"vless":{"name":"onlynode","uuid":"22222222-2222-4222-8222-222222222222"}},
					"links":[{"type":"local","remark":"de-443","uri":"vless://22222222-2222-4222-8222-222222222222@de.example:443?type=tcp#de-443"}],
					"volume":50,"expiry":0,"up":0,"down":0,"remark":"Only Node"
				}]}}`)
			default:
				t.Errorf("unexpected client id %q", r.URL.Query().Get("id"))
			}
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func aggregateDB(t *testing.T) *httptest.Server {
	t.Helper()
	if err := database.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	srv := aggregateNode(t)
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	fields, err := json.Marshal(map[string]any{
		"name": "de", "enable": true, "scheme": u.Scheme, "address": u.Hostname(), "port": port,
		"basePath": "/app/", "token": "token", "tlsVerification": "verify", "allowPrivate": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := (&service.NodeService{}).Save(database.GetDB(), "new", fields); err != nil {
		t.Fatal(err)
	}
	return srv
}

// The one sub link of a user is the sum of the panel's configs and every
// node's: the same user's local and node configs come back together, a
// disabled inbound's link is left out, and an external link every server
// stores is served once.
func TestSubsJoinLocalAndNodeConfigs(t *testing.T) {
	aggregateDB(t)
	db := database.GetDB()

	inbound := model.Inbound{
		Type: "vless", Tag: "local-1", Enable: true,
		Addrs:   json.RawMessage(`[]`),
		OutJson: json.RawMessage(`{"type":"vless","tag":"local-1","server":"local.example","server_port":443}`),
	}
	if err := db.Create(&inbound).Error; err != nil {
		t.Fatal(err)
	}
	client := model.Client{
		Name:     "alice",
		Enable:   true,
		Config:   json.RawMessage(`{"vless":{"name":"alice","uuid":"33333333-3333-4333-8333-333333333333"}}`),
		Inbounds: json.RawMessage(`[` + strconv.FormatUint(uint64(inbound.Id), 10) + `]`),
		Links: json.RawMessage(`[
			{"type":"local","remark":"local-1","uri":"vless://33333333-3333-4333-8333-333333333333@local.example:443?type=tcp#local-1"},
			{"type":"external","remark":"ext","uri":"https://ext.example/sub"}
		]`),
		Volume: 100, Up: 3, Down: 4,
	}
	if err := db.Create(&client).Error; err != nil {
		t.Fatal(err)
	}

	result, headers, err := (&SubService{}).GetSubs("alice")
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.DecodeString(*result)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"vless://33333333-3333-4333-8333-333333333333@local.example:443?type=tcp#local-1",
		"https://ext.example/sub",
		"vless://11111111-1111-4111-8111-111111111111@de.example:443?type=tcp#de-443",
	}, "\n")
	if string(decoded) != want {
		t.Fatalf("sub links = %q, want %q", decoded, want)
	}
	// The headers report the panel's and the node's traffic added up, while
	// the limits stay the user's own.
	if !strings.Contains(headers[0], "upload=4; download=6; total=100") {
		t.Errorf("userinfo = %q, want the panel and node traffic added up", headers[0])
	}
	// The subscription page shows the same total.
	page, _, err := (&SubService{}).GetPage("alice", "http://sub.example/", "en")
	if err != nil {
		t.Fatal(err)
	}
	if page == nil || !strings.Contains(*page, `<span class="mono tnum" dir="ltr">10</span> B`) {
		t.Errorf("the page does not show the combined traffic")
	}

	// The JSON profile carries the local inbound and the node's config, and
	// nothing of the node's disabled inbound.
	profileText, _, err := (&JsonService{}).GetJson("alice", "json")
	if err != nil {
		t.Fatal(err)
	}
	var profile struct {
		Outbounds []map[string]interface{}
	}
	if err := json.Unmarshal([]byte(*profileText), &profile); err != nil {
		t.Fatal(err)
	}
	servers := map[string]bool{}
	for _, outbound := range profile.Outbounds {
		if server, ok := outbound["server"].(string); ok {
			servers[server] = true
		}
	}
	if !servers["local.example"] || !servers["de.example"] {
		t.Errorf("json outbound servers = %v, want the local and the node's", servers)
	}
	if servers["off.example"] {
		t.Errorf("json outbounds carry the disabled inbound's server: %v", servers)
	}

	// The clash profile carries both servers' proxies, and no disabled one.
	clashText, _, err := (&ClashService{}).GetClash("alice")
	if err != nil {
		t.Fatal(err)
	}
	var clash struct {
		Proxies []struct {
			Name   string
			Server string
		}
	}
	if err := yaml.Unmarshal([]byte(*clashText), &clash); err != nil {
		t.Fatal(err)
	}
	proxies := map[string]bool{}
	for _, proxy := range clash.Proxies {
		proxies[proxy.Server] = true
	}
	if !proxies["local.example"] || !proxies["de.example"] {
		t.Errorf("clash proxy servers = %v, want the local and the node's", proxies)
	}
	if proxies["off.example"] {
		t.Errorf("clash proxies carry the disabled inbound's server: %v", proxies)
	}
}

// A user that lives only on a node has no client row here: the panel's sub
// link still serves the node's configs, with that node's limits and remark.
func TestSubOfAUserOnlyOnANode(t *testing.T) {
	aggregateDB(t)

	result, headers, err := (&SubService{}).GetSubs("onlynode")
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.DecodeString(*result)
	if err != nil {
		t.Fatal(err)
	}
	want := "vless://22222222-2222-4222-8222-222222222222@de.example:443?type=tcp#de-443"
	if string(decoded) != want {
		t.Fatalf("sub links = %q, want the node's only", decoded)
	}
	if !strings.Contains(headers[0], "upload=0; download=0; total=50") {
		t.Errorf("userinfo = %q, want the node's client limits", headers[0])
	}
	if headers[2] != "Only Node" {
		t.Errorf("profile title = %q, want the node client's remark", headers[2])
	}

	profileText, _, err := (&JsonService{}).GetJson("onlynode", "json")
	if err != nil {
		t.Fatal(err)
	}
	var profile struct {
		Outbounds []map[string]interface{}
	}
	if err := json.Unmarshal([]byte(*profileText), &profile); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, outbound := range profile.Outbounds {
		if outbound["server"] == "de.example" {
			found = true
		}
	}
	if !found {
		t.Errorf("json outbounds = %v, want the node's config", profile.Outbounds)
	}

	// An unknown user is still an error.
	if _, _, err := (&SubService{}).GetSubs("nobody"); err == nil {
		t.Error("an unknown user's subscription was served")
	}
}
