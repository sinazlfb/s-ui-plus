package service

import (
	"encoding/json"
	"testing"

	"github.com/alireza0/s-ui/database/model"
)

func nodeJSON(t *testing.T, fields map[string]any) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func validNodeFields() map[string]any {
	return map[string]any{
		"name":            "Germany",
		"scheme":          "https",
		"address":         "203.0.113.10",
		"port":            2095,
		"basePath":        "/app/",
		"token":           "secret-token",
		"tlsVerification": "verify",
	}
}

func TestNodeSaveNewDefaultsEnabledAndNormalizes(t *testing.T) {
	db := clientTestDB(t)
	nodes := NodeService{}
	fields := validNodeFields()
	fields["name"] = " Germany "
	fields["region"] = " de "
	fields["basePath"] = "app"
	fields["address"] = " [2001:db8::1] "
	delete(fields, "scheme")
	if err := nodes.Save(db, "new", nodeJSON(t, fields)); err != nil {
		t.Fatal(err)
	}

	var node model.Node
	if err := db.Where("name = ?", "Germany").First(&node).Error; err != nil {
		t.Fatal(err)
	}
	if !node.Enable {
		t.Error("a new node without enable in the data should be enabled")
	}
	if node.Scheme != "https" {
		t.Errorf("scheme = %q, want https by default", node.Scheme)
	}
	if node.BasePath != "/app/" {
		t.Errorf("base path = %q, want /app/", node.BasePath)
	}
	if node.Address != "2001:db8::1" {
		t.Errorf("address = %q, want the bare IPv6 address", node.Address)
	}
	if node.Region != "DE" {
		t.Errorf("region = %q, want DE", node.Region)
	}

	list, err := nodes.GetAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(*list) != 1 || (*list)[0].Name != "Germany" {
		t.Fatalf("nodes = %v, want the one saved", *list)
	}
}

func TestNodeSaveNewKeepsDisabledNodeDisabled(t *testing.T) {
	db := clientTestDB(t)
	nodes := NodeService{}
	fields := validNodeFields()
	fields["enable"] = false
	if err := nodes.Save(db, "new", nodeJSON(t, fields)); err != nil {
		t.Fatal(err)
	}
	var node model.Node
	if err := db.Where("name = ?", "Germany").First(&node).Error; err != nil {
		t.Fatal(err)
	}
	if node.Enable {
		t.Error("a node saved disabled came back enabled")
	}
}

func TestNodeSaveRefusesDuplicateName(t *testing.T) {
	db := clientTestDB(t)
	nodes := NodeService{}
	if err := nodes.Save(db, "new", nodeJSON(t, validNodeFields())); err != nil {
		t.Fatal(err)
	}
	if err := nodes.Save(db, "new", nodeJSON(t, validNodeFields())); err == nil {
		t.Fatal("a second node of the same name was accepted")
	}
	var node model.Node
	if err := db.Where("name = ?", "Germany").First(&node).Error; err != nil {
		t.Fatal(err)
	}
	fields := validNodeFields()
	fields["id"] = node.Id
	if err := nodes.Save(db, "edit", nodeJSON(t, fields)); err != nil {
		t.Fatalf("editing a node under its own name: %v", err)
	}
}

func TestNodeSaveChecksFields(t *testing.T) {
	db := clientTestDB(t)
	nodes := NodeService{}
	cases := map[string]func(map[string]any){
		"empty name":     func(f map[string]any) { f["name"] = "  " },
		"bad scheme":     func(f map[string]any) { f["scheme"] = "ftp" },
		"empty address":  func(f map[string]any) { f["address"] = "" },
		"address path":   func(f map[string]any) { f["address"] = "host.example/app" },
		"address port":   func(f map[string]any) { f["address"] = "host.example:2095" },
		"zero port":      func(f map[string]any) { f["port"] = 0 },
		"big port":       func(f map[string]any) { f["port"] = 70000 },
		"base path":      func(f map[string]any) { f["basePath"] = "app?x=1" },
		"empty token":    func(f map[string]any) { f["token"] = " " },
		"two-line token": func(f map[string]any) { f["token"] = "a\nb" },
		"short pin":      func(f map[string]any) { f["tlsVerification"] = "pin"; f["tlsPin"] = "abcd" },
		"not hex pin": func(f map[string]any) {
			f["tlsVerification"] = "pin"
			f["tlsPin"] = "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz"
		},
		"mtls without cert": func(f map[string]any) { f["tlsVerification"] = "mtls" },
		"unknown tls":       func(f map[string]any) { f["tlsVerification"] = "maybe" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			fields := validNodeFields()
			fields["name"] = "case " + name
			mutate(fields)
			if err := nodes.Save(db, "new", nodeJSON(t, fields)); err == nil {
				t.Errorf("%s was accepted", name)
			}
		})
	}
}

func TestNodeSaveClearsTLSFieldsForHttp(t *testing.T) {
	db := clientTestDB(t)
	nodes := NodeService{}
	fields := validNodeFields()
	fields["scheme"] = "http"
	fields["tlsVerification"] = "pin"
	fields["tlsPin"] = "not even a pin"
	if err := nodes.Save(db, "new", nodeJSON(t, fields)); err != nil {
		t.Fatal(err)
	}
	var node model.Node
	if err := db.Where("name = ?", "Germany").First(&node).Error; err != nil {
		t.Fatal(err)
	}
	if node.TLSVerification != "verify" || node.TLSPin != "" {
		t.Errorf("tls fields over http = %q/%q, want them cleared", node.TLSVerification, node.TLSPin)
	}
}

func TestNodeSaveStoresNormalizedPin(t *testing.T) {
	db := clientTestDB(t)
	nodes := NodeService{}
	fields := validNodeFields()
	fields["tlsVerification"] = "pin"
	fields["tlsPin"] = "AB:CD:EF:01:23:45:67:89:AB:CD:EF:01:23:45:67:89:AB:CD:EF:01:23:45:67:89:AB:CD:EF:01:23:45:67:89"
	if err := nodes.Save(db, "new", nodeJSON(t, fields)); err != nil {
		t.Fatal(err)
	}
	var node model.Node
	if err := db.Where("name = ?", "Germany").First(&node).Error; err != nil {
		t.Fatal(err)
	}
	want := "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"
	if node.TLSPin != want {
		t.Errorf("pin = %q, want %q", node.TLSPin, want)
	}
}

func TestNodeSaveEditKeepsStoredToken(t *testing.T) {
	db := clientTestDB(t)
	nodes := NodeService{}
	if err := nodes.Save(db, "new", nodeJSON(t, validNodeFields())); err != nil {
		t.Fatal(err)
	}
	var node model.Node
	if err := db.Where("name = ?", "Germany").First(&node).Error; err != nil {
		t.Fatal(err)
	}

	fields := validNodeFields()
	fields["id"] = node.Id
	fields["name"] = "Berlin"
	delete(fields, "token")
	if err := nodes.Save(db, "edit", nodeJSON(t, fields)); err != nil {
		t.Fatal(err)
	}
	var edited model.Node
	if err := db.Where("id = ?", node.Id).First(&edited).Error; err != nil {
		t.Fatal(err)
	}
	if edited.Name != "Berlin" || edited.Token != "secret-token" {
		t.Errorf("edited node = %+v, want the new name and the stored token", edited)
	}

	if err := nodes.Save(db, "edit", nodeJSON(t, map[string]any{
		"id": 9999, "name": "Ghost", "scheme": "https", "address": "203.0.113.10",
		"port": 2095, "basePath": "/app/", "token": "secret",
	})); err == nil {
		t.Error("editing a node that is not there was accepted; it must not insert it")
	}

	del, err := json.Marshal(node.Id)
	if err != nil {
		t.Fatal(err)
	}
	if err := nodes.Save(db, "del", del); err != nil {
		t.Fatal("deleting the node by id failed")
	}
	var count int64
	if err := db.Model(model.Node{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("nodes left after delete = %d, want 0", count)
	}
}

func TestNodeSaveNewIgnoresIncomingId(t *testing.T) {
	db := clientTestDB(t)
	nodes := NodeService{}
	fields := validNodeFields()
	fields["id"] = 42
	if err := nodes.Save(db, "new", nodeJSON(t, fields)); err != nil {
		t.Fatal(err)
	}
	var node model.Node
	if err := db.Where("name = ?", "Germany").First(&node).Error; err != nil {
		t.Fatal(err)
	}
	if node.Id == 42 {
		t.Errorf("node id = %d, want one the panel assigned", node.Id)
	}
}

func TestNodeGet(t *testing.T) {
	db := clientTestDB(t)
	nodes := NodeService{}
	if err := nodes.Save(db, "new", nodeJSON(t, validNodeFields())); err != nil {
		t.Fatal(err)
	}
	var node model.Node
	if err := db.Where("name = ?", "Germany").First(&node).Error; err != nil {
		t.Fatal(err)
	}
	got, err := nodes.Get("1")
	if err != nil || got.Name != "Germany" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	for _, id := range []string{"", "abc", "99"} {
		if _, err := nodes.Get(id); err == nil {
			t.Errorf("Get(%q) was accepted", id)
		}
	}
}

func TestNormalizeBasePath(t *testing.T) {
	cases := map[string]string{
		"":        "/",
		"/":       "/",
		"app":     "/app/",
		"/app":    "/app/",
		"/app/":   "/app/",
		" /app/ ": "/app/",
		"a/b":     "/a/b/",
	}
	for in, want := range cases {
		got, err := NormalizeBasePath(in)
		if err != nil || got != want {
			t.Errorf("NormalizeBasePath(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"app?x=1", "app#frag", "a b", "a\\b"} {
		if _, err := NormalizeBasePath(bad); err == nil {
			t.Errorf("NormalizeBasePath(%q) was accepted", bad)
		}
	}
}
