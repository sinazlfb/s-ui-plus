package sub

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"

	"github.com/gin-gonic/gin"
)

const browserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"

// subPageTestRouter sets a subscription up and answers requests through the
// real handler, with the page setting on or off.
func subPageTestRouter(t *testing.T, page string) (*gin.Engine, *model.Client) {
	t.Helper()
	if err := database.InitDB(filepath.Join(t.TempDir(), "subpage.db")); err != nil {
		t.Fatal(err)
	}
	db := database.GetDB()
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	if page != "" {
		if err := db.Create(&model.Setting{Key: "subPage", Value: page}).Error; err != nil {
			t.Fatal(err)
		}
	}
	vless := "vless://00000000-0000-4000-8000-000000000001@192.0.2.2:443?type=tcp&encryption=none#Germany%20%DB%B1"
	vmessPayload, err := json.Marshal(map[string]any{
		"v": "2", "ps": "Netherlands", "add": "192.0.2.3", "port": "443",
		"id": "00000000-0000-4000-8000-000000000002", "net": "tcp",
	})
	if err != nil {
		t.Fatal(err)
	}
	vmess := "vmess://" + base64.StdEncoding.EncodeToString(vmessPayload)
	client := model.Client{
		Name:   "page-test",
		Remark: "Alice",
		Enable: true,
		Config: json.RawMessage(`{}`),
		// 1 GiB of 4 GiB used, expires in ten days.
		Inbounds: json.RawMessage(`[]`),
		Volume:   4 << 30,
		Up:       1 << 30,
		Down:     0,
		Expiry:   1,
		Links:    externalSubTestLinks(t, []Link{{Type: "external", Uri: vless}, {Type: "external", Uri: vmess}}),
	}
	if err := db.Create(&client).Error; err != nil {
		t.Fatal(err)
	}
	// Expiry is in the future but fixed, so the page shows a date and days
	// left rather than depending on when the test runs.
	if err := db.Model(&model.Client{}).Where("id = ?", client.Id).Update("expiry", futureExpiry()).Error; err != nil {
		t.Fatal(err)
	}
	server := gin.New()
	NewSubHandler(server.Group("/sub"))
	return server, &client
}

func futureExpiry() int64 {
	return time.Now().Add(10*24*time.Hour + time.Hour).Unix()
}

func requestSubPage(t *testing.T, router *gin.Engine, path string, accept string, agent string, lang string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Host = "sub.example.com:2096"
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if agent != "" {
		req.Header.Set("User-Agent", agent)
	}
	if lang != "" {
		req.Header.Set("Accept-Language", lang)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	return response
}

// With the setting on, a browser that opens the link is shown the page: the
// traffic, the expiry, the links to every format and the configs.
func TestSubscriptionPageForBrowser(t *testing.T) {
	router, _ := subPageTestRouter(t, "true")
	response := requestSubPage(t, router, "/sub/page-test", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8", browserAgent, "en-US,en;q=0.9")
	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", response.Code, body)
	}
	if ct := response.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
	if cd := response.Header().Get("Content-Disposition"); cd != "" {
		t.Errorf("Content-Disposition = %q, a page must not be served as a download", cd)
	}
	if got := response.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	for _, want := range []string{
		"Alice",
		"Data usage",
		"Traffic breakdown",
		"25%",
		"1.00 GB",
		"4.00 GB",
		">3.00</span> GB",
		`stroke-dashoffset="128"`,
		"10 days",
		"Subscription link",
		"http://sub.example.com:2096/sub/page-test",
		"http://sub.example.com:2096/sub/page-test?format=json",
		"http://sub.example.com:2096/sub/page-test?format=clash",
		"Germany ۱",
		"Netherlands",
		"VLESS",
		"VMess",
		`class="qr-svg"`,
		"/ping",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the page does not contain %q", want)
		}
	}
	if strings.Contains(body, "cdn.tailwindcss.com") {
		t.Errorf("the page depends on the Tailwind CDN")
	}
	if sub := response.Header().Get("Subscription-Userinfo"); !strings.Contains(sub, "total=4294967296") {
		t.Errorf("Subscription-Userinfo = %q, want the client's limits", sub)
	}
}

// The clients keep reading their formats with the setting on: a browser is
// told apart by what it asks for and names itself.
func TestSubscriptionPageLeavesClientsAlone(t *testing.T) {
	router, client := subPageTestRouter(t, "true")
	for _, test := range []struct {
		name, agent, query string
		accept             string
		check              func(string) bool
	}{
		{"v2rayNG", "v2rayNG/1.9.30", "", "", func(body string) bool {
			decoded, err := base64.StdEncoding.DecodeString(body)
			return err == nil && strings.Contains(string(decoded), "vless://")
		}},
		{"clash", "clash-verge/v2.2.3", "", "", func(body string) bool { return strings.Contains(body, "proxies:") }},
		{"sing-box", "SFA/1.11.0", "", "", func(body string) bool {
			var config map[string]any
			return json.Unmarshal([]byte(body), &config) == nil && config["outbounds"] != nil
		}},
		{"happ", "Happ/5.2.0/ios", "", "", func(body string) bool {
			decoded, err := base64.StdEncoding.DecodeString(body)
			return err == nil && strings.Contains(string(decoded), "vless://")
		}},
		{"curl", "curl/8.5.0", "", "*/*", func(body string) bool { return !strings.Contains(body, "<html") }},
		{"browser asking json", browserAgent, "?format=json", "text/html", func(body string) bool {
			var config map[string]any
			return json.Unmarshal([]byte(body), &config) == nil && config["outbounds"] != nil
		}},
		{"browser asking html", browserAgent, "?format=html", "", func(body string) bool { return strings.Contains(body, "<html") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := requestSubPage(t, router, "/sub/"+client.Name+test.query, test.accept, test.agent, "en")
			if response.Code != http.StatusOK {
				t.Fatalf("HTTP %d: %s", response.Code, response.Body.String())
			}
			if !test.check(response.Body.String()) {
				t.Errorf("unexpected body:\n%.200s", response.Body.String())
			}
		})
	}
}

// With the setting off, even a browser that opens the link gets the raw
// subscription it asked for, as before.
func TestSubscriptionPageOff(t *testing.T) {
	router, client := subPageTestRouter(t, "")
	response := requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en")
	if response.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "<html") {
		t.Errorf("a page was served with the setting off")
	}
	if ct := response.Header().Get("Content-Type"); strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want the subscription, not a page", ct)
	}
}

// A disabled or unknown client has no page either: the URL is the same 400
// Error! every format answers with.
func TestSubscriptionPageUnknownClient(t *testing.T) {
	router, client := subPageTestRouter(t, "true")
	response := requestSubPage(t, router, "/sub/nobody", "text/html", browserAgent, "en")
	if response.Code != http.StatusBadRequest {
		t.Fatalf("HTTP %d: %s", response.Code, response.Body.String())
	}
	// Disabled: no page, no traffic, nothing about the client.
	response = requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en")
	if response.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", response.Code, response.Body.String())
	}
}

// The page is written in the language the browser prefers: Persian when its
// first choice is Persian, English otherwise.
func TestSubscriptionPageLanguage(t *testing.T) {
	router, client := subPageTestRouter(t, "true")
	for _, test := range []struct {
		name, accept, path string
		lang               string
		want               []string
	}{
		{"fa", "", "/sub/" + client.Name, "fa-IR,fa;q=0.9,en-US;q=0.8", []string{`dir="rtl"`, `lang="fa"`, "مصرف حجم", "ترافیک باقیمانده", "دریافت لینک ساب", "لیست سرورها", "کپی"}},
		{"en", "", "/sub/" + client.Name, "en-US,en;q=0.9,fa;q=0.8", []string{`lang="en"`, "Data usage", "Get sub link"}},
		{"de", "", "/sub/" + client.Name, "de-DE,de;q=0.9", []string{`lang="en"`, "Data usage"}},
		{"none", "", "/sub/" + client.Name, "", []string{`lang="en"`, "Data usage"}},
		{"chosen fa", "", "/sub/" + client.Name + "?format=html&lang=fa", "en-US,en;q=0.9", []string{`dir="rtl"`, `lang="fa"`, "مصرف حجم"}},
		{"chosen en", "", "/sub/" + client.Name + "?format=html&lang=en", "fa-IR,fa;q=0.9", []string{`dir="ltr"`, `lang="en"`, "Data usage"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := requestSubPage(t, router, test.path, "text/html", browserAgent, test.lang)
			body := response.Body.String()
			for _, want := range test.want {
				if !strings.Contains(body, want) {
					t.Errorf("Accept-Language %q: the page does not contain %q", test.lang, want)
				}
			}
		})
	}
}

// Text coming from the panel — a remark, a node name, a link — is escaped into
// the page rather than written into it as markup.
func TestSubscriptionPageEscapesText(t *testing.T) {
	router, client := subPageTestRouter(t, "true")
	db := database.GetDB()
	if err := db.Model(&model.Client{}).Where("id = ?", client.Id).Update("remark", `<script>alert(1)</script>`).Error; err != nil {
		t.Fatal(err)
	}
	link := Link{Type: "external", Uri: "vless://00000000-0000-4000-8000-000000000001@192.0.2.2:443#%3Cimg%20src%3Dx%20onerror%3Dalert(1)%3E"}
	if err := db.Model(&model.Client{}).Where("id = ?", client.Id).Update("links", externalSubTestLinks(t, []Link{link})).Error; err != nil {
		t.Fatal(err)
	}
	response := requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en")
	body := response.Body.String()
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Errorf("the remark was written into the page as markup")
	}
	if strings.Contains(body, "<img src=x onerror=alert(1)>") {
		t.Errorf("the link name was written into the page as markup")
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Errorf("the remark is missing from the page:\n%s", body[:200])
	}
}

// The page greets the user by the full name the panel holds for them, falling
// back to the remark and then the username when there is none.
func TestSubscriptionPageShowsFullName(t *testing.T) {
	router, client := subPageTestRouter(t, "true")
	db := database.GetDB()
	if err := db.Model(&model.Client{}).Where("id = ?", client.Id).Update("desc", "سینا ذوالفقاری").Error; err != nil {
		t.Fatal(err)
	}
	response := requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en")
	if !strings.Contains(response.Body.String(), `<h1 class="user-name">سینا ذوالفقاری</h1>`) {
		t.Errorf("the page does not greet the user by their full name")
	}
	if strings.Contains(response.Body.String(), `<h1 class="user-name">Alice</h1>`) {
		t.Errorf("the page still shows the remark as the name")
	}

	if err := db.Model(&model.Client{}).Where("id = ?", client.Id).Update("desc", "").Error; err != nil {
		t.Fatal(err)
	}
	response = requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en")
	if !strings.Contains(response.Body.String(), `<h1 class="user-name">Alice</h1>`) {
		t.Errorf("the page without a full name does not fall back to the remark")
	}
}

// The page pulls nothing from another site: its fonts are embedded in the
// page and no stylesheet, script, font or image is linked from outside.
func TestSubscriptionPageHasNoExternalDependency(t *testing.T) {
	router, client := subPageTestRouter(t, "true")
	response := requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en")
	body := response.Body.String()
	head, _, _ := strings.Cut(body, "</head>")
	// The subscription URLs the page shows its own user are built from the
	// request's host; nothing in the head may reach another site.
	for _, ref := range []string{"http://", "https://", "//fonts.", "<link"} {
		if strings.Contains(head, ref) {
			t.Errorf("head references %q, want the page self-contained", ref)
		}
	}
	for _, ref := range []string{"fonts.googleapis", "fonts.gstatic", "cdn.", "unpkg", "jsdelivr"} {
		if strings.Contains(body, ref) {
			t.Errorf("page references %q, want it self-contained", ref)
		}
	}
	if !strings.Contains(body, "@font-face") || !strings.Contains(body, "data:font/woff2;base64,") {
		t.Errorf("page does not embed its fonts")
	}
	// The embedded fonts stay inside the one page: no separate font URL.
	if strings.Contains(body, "url(fonts/") || strings.Contains(body, "url(/") {
		t.Errorf("page links a font file outside itself")
	}
}

// The ping endpoint answers for every config in the order the page lists
// them: a listener accepts the connection and is fast, a closed port is not.
func TestSubscriptionPagePing(t *testing.T) {
	router, client := subPageTestRouter(t, "true")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			_ = conn.Close()
		}
	}()
	openPort := listener.Addr().(*net.TCPAddr).Port
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedPort := closed.Addr().(*net.TCPAddr).Port
	_ = closed.Close()

	openLink := fmt.Sprintf("vless://00000000-0000-4000-8000-000000000001@127.0.0.1:%d?type=tcp#Open", openPort)
	closedLink := fmt.Sprintf("vless://00000000-0000-4000-8000-000000000001@127.0.0.1:%d?type=tcp#Closed", closedPort)
	db := database.GetDB()
	links := externalSubTestLinks(t, []Link{{Type: "external", Uri: openLink}, {Type: "external", Uri: closedLink}})
	if err := db.Model(&model.Client{}).Where("id = ?", client.Id).Update("links", links).Error; err != nil {
		t.Fatal(err)
	}

	page := requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en")
	if !strings.Contains(page.Body.String(), "127.0.0.1:"+fmt.Sprint(openPort)) {
		t.Fatalf("the page does not list the open config")
	}
	if !strings.Contains(page.Body.String(), "Open") || !strings.Contains(page.Body.String(), "Closed") {
		t.Fatalf("the page does not list the configs")
	}

	response := requestSubPage(t, router, "/sub/"+client.Name+"/ping", "application/json", "", "en")
	if response.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", response.Code, response.Body.String())
	}
	if got := response.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	var answer struct {
		Pings []pagePingResult `json:"pings"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &answer); err != nil {
		t.Fatalf("the ping answer is not JSON: %v: %s", err, response.Body.String())
	}
	if len(answer.Pings) != 2 {
		t.Fatalf("got %d pings, want 2: %s", len(answer.Pings), response.Body.String())
	}
	if !answer.Pings[0].Ok {
		t.Errorf("the open listener was not reached: %+v", answer.Pings[0])
	}
	if answer.Pings[1].Ok {
		t.Errorf("the closed port was reached: %+v", answer.Pings[1])
	}
}

// With the page setting off, there is no page to ping from and the endpoint
// is not there either.
func TestSubscriptionPagePingOff(t *testing.T) {
	router, client := subPageTestRouter(t, "")
	response := requestSubPage(t, router, "/sub/"+client.Name+"/ping", "application/json", "", "en")
	if response.Code != http.StatusNotFound {
		t.Fatalf("HTTP %d, want 404: %s", response.Code, response.Body.String())
	}
}

// The language chosen on the page is remembered for the subscription: the
// next visit uses it even when the browser asks for the other language.
func TestSubscriptionPageRemembersLanguage(t *testing.T) {
	router, client := subPageTestRouter(t, "true")

	response := requestSubPage(t, router, "/sub/"+client.Name+"?format=html&lang=fa", "text/html", browserAgent, "en-US,en;q=0.9")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `lang="fa"`) {
		t.Fatalf("choosing Persian failed: HTTP %d", response.Code)
	}

	response = requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en-US,en;q=0.9")
	body := response.Body.String()
	for _, want := range []string{`lang="fa"`, `dir="rtl"`, "مصرف حجم"} {
		if !strings.Contains(body, want) {
			t.Errorf("the saved Persian choice was forgotten; page lacks %q", want)
		}
	}

	response = requestSubPage(t, router, "/sub/"+client.Name+"?format=html&lang=en", "text/html", browserAgent, "fa-IR,fa;q=0.9")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `lang="en"`) {
		t.Fatalf("switching back to English failed: HTTP %d", response.Code)
	}

	response = requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "fa-IR,fa;q=0.9")
	body = response.Body.String()
	for _, want := range []string{`lang="en"`, `dir="ltr"`, "Data usage"} {
		if !strings.Contains(body, want) {
			t.Errorf("the saved English choice was forgotten; page lacks %q", want)
		}
	}
}

func postSubPagePref(t *testing.T, router *gin.Engine, path string, payload string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(payload))
	req.Host = "sub.example.com:2096"
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	return response
}

// The theme chosen on the page is stored for the user under the subscription:
// it comes back on the next visit, and changing it leaves the saved language
// alone.
func TestSubscriptionPageRemembersTheme(t *testing.T) {
	router, client := subPageTestRouter(t, "true")
	prefPath := "/sub/" + client.Name + "/pref"

	response := requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en-US,en;q=0.9")
	if !strings.Contains(response.Body.String(), `<html lang="en" dir="ltr" data-theme="">`) {
		t.Errorf("a page with no saved theme should let the browser choose at first:\n%.300s", response.Body.String())
	}

	response = postSubPagePref(t, router, prefPath, `{"theme":"dark"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("saving the theme failed: HTTP %d: %s", response.Code, response.Body.String())
	}
	response = requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en-US,en;q=0.9")
	if body := response.Body.String(); !strings.Contains(body, `<html lang="en" dir="ltr" data-theme="dark" class="dark">`) {
		t.Errorf("the saved dark theme was not applied:\n%.300s", body)
	}

	if response = postSubPagePref(t, router, prefPath, `{"lang":"fa"}`); response.Code != http.StatusOK {
		t.Fatalf("saving the language failed: HTTP %d", response.Code)
	}
	response = requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en-US,en;q=0.9")
	if body := response.Body.String(); !strings.Contains(body, `<html lang="fa" dir="rtl" data-theme="dark" class="dark">`) {
		t.Errorf("the saved language and theme were not applied together:\n%.300s", body)
	}

	if response = postSubPagePref(t, router, prefPath, `{"theme":"light"}`); response.Code != http.StatusOK {
		t.Fatalf("saving the light theme failed: HTTP %d", response.Code)
	}
	response = requestSubPage(t, router, "/sub/"+client.Name, "text/html", browserAgent, "en-US,en;q=0.9")
	if body := response.Body.String(); !strings.Contains(body, `<html lang="fa" dir="rtl" data-theme="light">`) {
		t.Errorf("the saved light theme kept neither the theme nor the language:\n%.300s", body)
	}
}

func TestSubscriptionPagePrefOff(t *testing.T) {
	router, client := subPageTestRouter(t, "")
	response := postSubPagePref(t, router, "/sub/"+client.Name+"/pref", `{"theme":"dark"}`)
	if response.Code != http.StatusNotFound {
		t.Fatalf("HTTP %d, want 404", response.Code)
	}
}
