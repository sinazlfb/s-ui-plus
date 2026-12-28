package service

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeSubNode serves the three reads a node's side of a subscription makes:
// the client list, one client by id, and the inbound list.
func fakeSubNode(t *testing.T) *httptest.Server {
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
			id := r.URL.Query().Get("id")
			if id == "" {
				_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"clients":[
					{"id":5,"name":"alice","enable":true},
					{"id":6,"name":"aliceoff","enable":false}
				]}}`)
				return
			}
			if id != "5" {
				t.Errorf("client id = %q, want 5", id)
			}
			_, _ = io.WriteString(w, `{"success":true,"msg":"","obj":{"clients":[{
				"id":5,"enable":true,"name":"alice","inbounds":[1],
				"links":[
					{"type":"local","remark":"de-443","uri":"vless://uuid@de.example:443?type=tcp#de-443"},
					{"type":"local","remark":"de-off","uri":"vless://uuid@de.example:444?type=tcp#de-off"},
					{"type":"external","remark":"ext","uri":"https://ext.example/sub"}
				],
				"volume":100,"expiry":123,"up":10,"down":20,"remark":"Alice"
			}]}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestClientSubscriptionsJoinsOnlyEnabledClientsAndInbounds(t *testing.T) {
	db := clientTestDB(t)
	nodes := NodeService{}
	up := fakeSubNode(t)
	// Save through the service on the DB the test just opened.
	node := testNodeFor(t, up.URL)
	node.Name = "de"
	fields, _ := json.Marshal(node)
	if err := nodes.Save(db, "new", fields); err != nil {
		t.Fatal(err)
	}
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()
	down := testNodeFor(t, deadURL)
	down.Name = "down"
	fields, _ = json.Marshal(down)
	if err := nodes.Save(db, "new", fields); err != nil {
		t.Fatal(err)
	}

	subs := nodes.ClientSubscriptions("alice")
	if len(subs) != 1 {
		t.Fatalf("subscriptions = %+v, want the reachable node's only", subs)
	}
	if subs[0].Node.Name != "de" || subs[0].Client.Name != "alice" {
		t.Fatalf("subscription = %+v, want alice on de", subs[0])
	}
	if subs[0].Client.Volume != 100 || subs[0].Client.Expiry != 123 || subs[0].Client.Up != 10 || subs[0].Client.Down != 20 {
		t.Errorf("client limits = %+v, want the node's row kept", subs[0].Client)
	}
	var links []NodeClientLink
	if err := json.Unmarshal(subs[0].Client.Links, &links); err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 {
		t.Fatalf("links = %+v, want the enabled inbound's link and the external one", links)
	}
	if links[0].Type != "local" || links[0].Remark != "de-443" || !strings.Contains(links[0].Uri, "de.example:443") {
		t.Errorf("first link = %+v, want de-443", links[0])
	}
	if links[1].Type != "external" || links[1].Uri != "https://ext.example/sub" {
		t.Errorf("second link = %+v, want the external link", links[1])
	}

	// A disabled node client is not a subscription the node serves.
	if got := nodes.ClientSubscriptions("aliceoff"); len(got) != 0 {
		t.Errorf("disabled client = %+v, want none", got)
	}
	if got := nodes.ClientSubscriptions("nobody"); len(got) != 0 {
		t.Errorf("unknown user = %+v, want none", got)
	}
}
