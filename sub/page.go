package sub

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/alireza0/s-ui/logger"
	"github.com/alireza0/s-ui/util"

	"github.com/gin-gonic/gin"
)

// pageLabels are the words the subscription page is written in: Persian for
// a browser that asks for it, English for any other.
type pageLabels struct {
	Brand          string
	BrandSub       string
	ThemeToggle    string
	LangName       string
	LangToggle     string
	Sections       string
	Overview       string
	ServiceStatus  string
	Active         string
	Disabled       string
	NoGroup        string
	DataUsage      string
	TimeLeft       string
	Unlimited      string
	Of             string
	NoExpiry       string
	Days           string
	Expired        string
	TrafficTitle   string
	Download       string
	Upload         string
	StartDate      string
	ExpiryDate     string
	Remaining      string
	ServersStatus  string
	ServerWord     string
	Online         string
	Offline        string
	GetLink        string
	ServerList     string
	CopyAll        string
	Copy           string
	Close          string
	CopyAndClose   string
	SubLinkTitle   string
	QRCode         string
	Direct         string
	Singbox        string
	Clash          string
	LinkCopied     string
	ConfigCopied   string
	AllCopied      string
	PingTitle      string
	PingInfo       string
	Retest         string
	Testing        string
	PingDone       string
	PingFailed     string
	Untested       string
	Unreachable    string
	NoNodes        string
	ServerListHint string
}

func pageLabelsFor(lang string) pageLabels {
	if lang == "fa" {
		return pageLabels{
			Brand:          "وضعیت اشتراک S-UI",
			BrandSub:       "Sing-box Client Portal",
			ThemeToggle:    "تغییر تم",
			LangName:       "فارسی",
			LangToggle:     "تغییر زبان به انگلیسی",
			Sections:       "بخش‌های وضعیت اشتراک",
			Overview:       "نمای کلی",
			ServiceStatus:  "وضعیت سرویس",
			Active:         "فعال",
			Disabled:       "غیرفعال",
			NoGroup:        "بدون گروه",
			DataUsage:      "مصرف حجم",
			TimeLeft:       "اعتبار زمانی",
			Unlimited:      "نامحدود",
			Of:             "از",
			NoExpiry:       "بدون انقضا",
			Days:           "روز",
			Expired:        "منقضی",
			TrafficTitle:   "تفکیک ترافیک مصرفی",
			Download:       "دانلود:",
			Upload:         "آپلود:",
			StartDate:      "تاریخ شروع",
			ExpiryDate:     "تاریخ انقضا",
			Remaining:      "ترافیک باقیمانده",
			ServersStatus:  "وضعیت سرورها",
			ServerWord:     "سرور",
			Online:         "آنلاین",
			Offline:        "آفلاین",
			GetLink:        "دریافت لینک ساب",
			ServerList:     "لیست سرورها",
			CopyAll:        "کپی یکجای تمام کانفیگ‌ها",
			Copy:           "کپی",
			Close:          "بستن",
			CopyAndClose:   "کپی لینک و بستن",
			SubLinkTitle:   "دریافت لینک ساب",
			QRCode:         "کد QR اشتراک",
			Direct:         "لینک اصلی",
			Singbox:        "سینگ‌باکس",
			Clash:          "کلش",
			LinkCopied:     "لینک سابسکریپشن کپی شد",
			ConfigCopied:   "کانفیگ کپی شد",
			AllCopied:      "تمام کانفیگ‌ها کپی شد",
			PingTitle:      "وضعیت و پینگ سرورها",
			PingInfo:       "پینگ‌ها (ms) از سرور پنل تا هر سرور اندازه‌گیری می‌شوند و زمان برقراری اتصال TCP را نشان می‌دهند. همه سرورها همزمان تست می‌شوند.",
			Retest:         "تست مجدد پینگ",
			Testing:        "در حال تست پینگ...",
			PingDone:       "تست پینگ انجام شد",
			PingFailed:     "تست پینگ ناموفق بود",
			Untested:       "بدون تست",
			Unreachable:    "خطا",
			NoNodes:        "کانفیگی وجود ندارد",
			ServerListHint: "برای کپی کانفیگ روی دکمه کپی بزنید",
		}
	}
	return pageLabels{
		Brand:          "S-UI Subscription Status",
		BrandSub:       "Sing-box Client Portal",
		ThemeToggle:    "Toggle theme",
		LangName:       "English",
		LangToggle:     "Switch language to Persian",
		Sections:       "Subscription sections",
		Overview:       "Overview",
		ServiceStatus:  "Service status",
		Active:         "Active",
		Disabled:       "Disabled",
		NoGroup:        "No group",
		DataUsage:      "Data usage",
		TimeLeft:       "Time left",
		Unlimited:      "Unlimited",
		Of:             "of",
		NoExpiry:       "No expiry",
		Days:           "days",
		Expired:        "Expired",
		TrafficTitle:   "Traffic breakdown",
		Download:       "Download:",
		Upload:         "Upload:",
		StartDate:      "Start date",
		ExpiryDate:     "Expiry date",
		Remaining:      "Remaining traffic",
		ServersStatus:  "Server status",
		ServerWord:     "servers",
		Online:         "Online",
		Offline:        "Offline",
		GetLink:        "Get sub link",
		ServerList:     "Server list",
		CopyAll:        "Copy all configs",
		Copy:           "Copy",
		Close:          "Close",
		CopyAndClose:   "Copy link and close",
		SubLinkTitle:   "Subscription link",
		QRCode:         "Subscription QR code",
		Direct:         "Direct",
		Singbox:        "sing-box",
		Clash:          "Clash",
		LinkCopied:     "Subscription link copied",
		ConfigCopied:   "Config copied",
		AllCopied:      "All configs copied",
		PingTitle:      "Server status and ping",
		PingInfo:       "Pings (ms) are measured from the panel server to each server over TCP connect. All servers are tested at the same time.",
		Retest:         "Test pings again",
		Testing:        "Testing pings...",
		PingDone:       "Ping test finished",
		PingFailed:     "Ping test failed",
		Untested:       "Not tested",
		Unreachable:    "Error",
		NoNodes:        "No configs",
		ServerListHint: "Press copy to copy a config",
	}
}

// pageNode is one config the page lists: the name clients show, the protocol
// its link names, the link itself, and where its server listens for the ping
// the page measures.
type pageNode struct {
	Name     string
	Protocol string
	Uri      string
	Badge    string
	Summary  string
	Host     string
	Port     string
}

// pageLink is one of the subscription URLs the page offers: the plain link,
// or the same one in the format a sing-box or Clash client reads.
type pageLink struct {
	Label     string
	Url       string
	QRViewBox int
	QRPath    string
}

// pageAmount is a traffic figure with its unit, shown next to each other.
type pageAmount struct {
	Value string
	Unit  string
}

type pageData struct {
	Lang       string
	Dir        string
	Theme      string
	Brand      string
	Labels     pageLabels
	LangOther  string
	FontCSS    template.CSS
	Name       string
	Group      string
	Enabled    bool
	Unlimited  bool
	Used       pageAmount
	Total      pageAmount
	Left       pageAmount
	Down       pageAmount
	Up         pageAmount
	DownPct    int
	UpPct      int
	HasBar     bool
	VolumeBig  string
	VolumeTiny string
	VolumeArc  int
	HasExpiry  bool
	Expired    bool
	ExpiryTS   int64
	CreatedTS  int64
	CreatedStr string
	ExpiryStr  string
	TimeBig    string
	TimeArc    int
	Links      []pageLink
	Nodes      []pageNode
	NodeCount  int
	CountLabel string
	CopyAll    bool
}

func pageAmountOf(bytes int64, lang string) pageAmount {
	unitsFa := []string{"بایت", "کیلوبایت", "مگابایت", "گیگابایت", "ترابایت"}
	unitsEn := []string{"B", "KB", "MB", "GB", "TB"}
	units := unitsEn
	if lang == "fa" {
		units = unitsFa
	}
	value := float64(bytes)
	unit := 0
	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}
	if unit == 0 {
		return pageAmount{Value: fmt.Sprintf("%d", bytes), Unit: units[unit]}
	}
	return pageAmount{Value: fmt.Sprintf("%.2f", value), Unit: units[unit]}
}

func pageProtocolName(protocol string) string {
	switch protocol {
	case "vless":
		return "VLESS"
	case "vmess":
		return "VMess"
	case "trojan":
		return "Trojan"
	case "shadowsocks", "ss":
		return "Shadowsocks"
	case "hysteria":
		return "Hysteria"
	case "hysteria2", "hy2":
		return "Hysteria2"
	case "tuic":
		return "TUIC"
	case "snell":
		return "Snell"
	case "socks", "socks5":
		return "SOCKS"
	case "http":
		return "HTTP"
	case "wireguard", "wg":
		return "WireGuard"
	case "anytls":
		return "AnyTLS"
	case "ssh":
		return "SSH"
	case "openvpn":
		return "OpenVPN"
	case "":
		return "Link"
	}
	return strings.ToUpper(protocol)
}

func pageProtocolBadge(protocol string) string {
	switch protocol {
	case "vless":
		return "VL"
	case "vmess":
		return "VM"
	case "trojan":
		return "TR"
	case "shadowsocks", "ss":
		return "SS"
	case "hysteria":
		return "HY"
	case "hysteria2", "hy2":
		return "H2"
	case "tuic":
		return "TU"
	case "snell":
		return "SN"
	case "socks", "socks5":
		return "SO"
	case "http":
		return "HT"
	case "wireguard", "wg":
		return "WG"
	case "anytls":
		return "AT"
	case "ssh":
		return "SH"
	case "openvpn":
		return "OV"
	}
	badge := strings.ToUpper(protocol)
	if len(badge) > 2 {
		badge = badge[:2]
	}
	if badge == "" {
		badge = "S-UI"
	}
	return badge
}

func pageTransportName(network string) string {
	switch strings.ToLower(network) {
	case "", "tcp":
		return "TCP"
	case "ws", "websocket":
		return "WS"
	case "grpc":
		return "gRPC"
	case "httpupgrade":
		return "HTTPUpgrade"
	case "xhttp", "splithttp":
		return "XHTTP"
	case "h2", "http":
		return "HTTP/2"
	case "kcp", "mkcp":
		return "KCP"
	case "quic":
		return "QUIC"
	case "udp":
		return "UDP"
	}
	return strings.ToUpper(network)
}

func pageSummary(protocol, security, network, port string) string {
	parts := []string{pageProtocolName(protocol)}
	switch strings.ToLower(security) {
	case "reality":
		parts = append(parts, "Reality")
	case "tls":
		parts = append(parts, "TLS")
	case "":
		switch protocol {
		case "hysteria", "hysteria2", "hy2", "tuic", "wireguard", "wg":
			parts = append(parts, "UDP")
		default:
			parts = append(parts, pageTransportName(network))
		}
	default:
		parts = append(parts, strings.ToUpper(security))
	}
	if port != "" {
		parts = append(parts, port)
	}
	return strings.Join(parts, " • ")
}

// pageNodeOf reads the name, protocol, endpoint and display summary a link
// carries: the fragment, or the ps of a vmess link. A link carrying no name
// is shown by its host.
func pageNodeOf(uri string) pageNode {
	protocol := ""
	if scheme, _, ok := strings.Cut(uri, "://"); ok {
		protocol = strings.ToLower(scheme)
	}
	node := pageNode{Protocol: protocol}
	name := ""
	security := ""
	network := ""
	port := ""
	if protocol == "vmess" {
		if payload, err := util.B64StrToByte(strings.TrimPrefix(uri, "vmess://")); err == nil {
			var vmessJson map[string]interface{}
			if json.Unmarshal(payload, &vmessJson) == nil {
				name, _ = vmessJson["ps"].(string)
				node.Host, _ = vmessJson["add"].(string)
				port, _ = vmessJson["port"].(string)
				network, _ = vmessJson["net"].(string)
				if tls, _ := vmessJson["tls"].(string); tls != "" {
					security = tls
				}
			}
		}
	} else if u, err := url.Parse(uri); err == nil {
		name = u.Fragment
		if name == "" {
			name = u.Hostname()
		}
		node.Host = u.Hostname()
		port = u.Port()
		query := u.Query()
		security = query.Get("security")
		if security == "" {
			security = query.Get("tls")
		}
		network = query.Get("type")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = protocol
	}
	node.Name = name
	node.Uri = uri
	node.Port = port
	node.Badge = pageProtocolBadge(protocol)
	node.Summary = pageSummary(protocol, security, network, port)
	return node
}

// pagePingEndpoint is the address and port of the server a link points at.
func pagePingEndpoint(uri string) (string, string) {
	node := pageNodeOf(strings.TrimSpace(uri))
	return node.Host, node.Port
}

// pageCountLabel says how many configs there are in the page's language.
func pageCountLabel(count int, lang string, labels pageLabels) string {
	if lang == "fa" {
		return fmt.Sprintf("%d %s", count, labels.ServerWord)
	}
	if count == 1 {
		return "1 server"
	}
	return fmt.Sprintf("%d %s", count, labels.ServerWord)
}

// pagePingResult is what the ping endpoint answers for one config: whether a
// TCP connection to its server succeeded and, if so, how long it took.
type pagePingResult struct {
	Ok bool  `json:"ok"`
	Ms int64 `json:"ms"`
}

// GetPage builds the page a browser is shown when it opens a subscription
// link: the client's traffic and expiry, the links to its formats, and every
// config it carries. subBase is the subscription URL as the panel shows it —
// up to the path a client name is appended to.
func (s *SubService) GetPage(subId string, subBase string, lang string) (*string, []string, error) {
	sub, err := resolveSubscription(subId)
	if err != nil {
		return nil, nil, err
	}
	client := sub.client
	// The page shows the client's traffic itself, so the configs are listed
	// without the remark the subShowInfo setting appends for clients.
	links := sub.links
	uris := s.LinkService.GetLinks(&links, "all", "")
	nodes := make([]pageNode, 0, len(uris))
	for _, uri := range uris {
		uri = strings.TrimSpace(uri)
		if uri == "" {
			continue
		}
		nodes = append(nodes, pageNodeOf(uri))
	}

	labels := pageLabelsFor(lang)
	// The page greets the user by their full name where the panel has one;
	// without it the remark, then the username, name them as before.
	title := client.Desc
	if title == "" {
		title = client.Remark
	}
	if title == "" {
		title = client.Name
	}
	_, savedTheme := loadSubPref(subId)
	data := pageData{
		Lang:      lang,
		Dir:       "ltr",
		Theme:     savedTheme,
		Brand:     labels.Brand,
		Labels:    labels,
		LangOther: "fa",
		FontCSS:   pageFonts(),
		Name:      title,
		Group:     client.Group,
		Enabled:   client.Enable,
		Nodes:     nodes,
		NodeCount: len(nodes),
	}
	if lang == "fa" {
		data.Dir = "rtl"
		data.LangOther = "en"
	}
	if client.Group == "" {
		data.Group = labels.NoGroup
	}

	used := client.Up + client.Down
	data.Used = pageAmountOf(used, lang)
	data.Down = pageAmountOf(client.Down, lang)
	data.Up = pageAmountOf(client.Up, lang)
	data.HasBar = used > 0
	if used > 0 {
		data.DownPct = int(client.Down * 100 / used)
		if data.DownPct < 0 {
			data.DownPct = 0
		}
		if data.DownPct > 100 {
			data.DownPct = 100
		}
		data.UpPct = 100 - data.DownPct
	}

	percent := 100
	if client.Volume > 0 {
		data.Unlimited = false
		data.Total = pageAmountOf(client.Volume, lang)
		left := client.Volume - used
		if left < 0 {
			left = 0
		}
		data.Left = pageAmountOf(left, lang)
		percent = int(used * 100 / client.Volume)
		if percent < 0 {
			percent = 0
		}
		if percent > 100 {
			percent = 100
		}
		data.VolumeBig = fmt.Sprintf("%d%%", percent)
		data.VolumeTiny = fmt.Sprintf("%s %s %s %s %s", data.Used.Value, data.Used.Unit, labels.Of, data.Total.Value, data.Total.Unit)
	} else {
		data.Unlimited = true
		percent = 100
		data.VolumeBig = labels.Unlimited
		data.VolumeTiny = fmt.Sprintf("%s %s %s ∞", data.Used.Value, data.Used.Unit, labels.Of)
	}
	data.VolumeArc = 170 - 170*percent/100

	if client.CreatedAt > 0 {
		data.CreatedTS = client.CreatedAt
		created := time.Unix(client.CreatedAt, 0)
		if loc, locErr := s.SettingService.GetTimeLocation(); locErr == nil {
			created = created.In(loc)
		}
		data.CreatedStr = created.Format("2006-01-02")
	}
	timePercent := 100
	if client.Expiry > 0 {
		data.HasExpiry = true
		data.ExpiryTS = client.Expiry
		expiryTime := time.Unix(client.Expiry, 0)
		if loc, locErr := s.SettingService.GetTimeLocation(); locErr == nil {
			expiryTime = expiryTime.In(loc)
		}
		data.ExpiryStr = expiryTime.Format("2006-01-02")
		now := time.Now().Unix()
		days := (client.Expiry - now) / 86400
		if client.Expiry <= now {
			data.Expired = true
			data.TimeBig = labels.Expired
			timePercent = 100
		} else {
			if days < 0 {
				days = 0
			}
			data.TimeBig = fmt.Sprintf("%d %s", days, labels.Days)
			if client.CreatedAt > 0 && client.Expiry > client.CreatedAt {
				elapsed := now - client.CreatedAt
				total := client.Expiry - client.CreatedAt
				timePercent = int(elapsed * 100 / total)
				if timePercent < 0 {
					timePercent = 0
				}
				if timePercent > 100 {
					timePercent = 100
				}
			} else {
				timePercent = 0
			}
		}
	} else {
		data.TimeBig = labels.Unlimited
		timePercent = 100
	}
	data.TimeArc = 170 - 170*timePercent/100

	escapedName := url.PathEscape(client.Name)
	plainUrl := subBase + escapedName
	rawLinks := []struct {
		label string
		url   string
	}{
		{labels.Direct, plainUrl},
		{labels.Singbox, plainUrl + "?format=json"},
		{labels.Clash, plainUrl + "?format=clash"},
	}
	data.Links = make([]pageLink, 0, len(rawLinks))
	for _, raw := range rawLinks {
		link := pageLink{Label: raw.label, Url: raw.url}
		if qr, qrErr := qrSVGPath(raw.url); qrErr == nil {
			link.QRViewBox = qr.ViewBox
			link.QRPath = qr.Path
		} else {
			link.QRViewBox = 25
		}
		data.Links = append(data.Links, link)
	}
	data.CountLabel = pageCountLabel(len(nodes), lang, labels)
	data.CopyAll = len(nodes) > 0

	var out strings.Builder
	if err := subPageTemplate.Execute(&out, data); err != nil {
		logger.Error("unable to render the subscription page: ", err)
		return nil, nil, err
	}
	page := out.String()
	return &page, s.getClientHeaders(client), nil
}

// pageLang picks the language of the page: an explicit choice in the query
// wins, then what the browser prefers, Persian for a browser whose first
// choice is Persian and English for any other.
func pageLang(r *http.Request) string {
	if lang := r.URL.Query().Get("lang"); lang == "fa" || lang == "en" {
		return lang
	}
	for _, part := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		tag, _, _ := strings.Cut(strings.TrimSpace(part), ";")
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" {
			continue
		}
		if strings.HasPrefix(tag, "fa") {
			return "fa"
		}
		return "en"
	}
	return "en"
}

// isBrowser tells a browser opening the subscription link from a client
// reading it: only a browser asks for a page (Accept names text/html) and
// names itself Mozilla.
func isBrowser(r *http.Request) bool {
	if !strings.Contains(r.Header.Get("Accept"), "text/html") {
		return false
	}
	return strings.Contains(r.Header.Get("User-Agent"), "Mozilla/")
}

// requestHostname is the host the panel was reached at, for building the
// subscription URLs the page links to.
func requestHostname(c *gin.Context) string {
	host := c.Request.Host
	if strings.Contains(host, ":") {
		host, _, _ = net.SplitHostPort(c.Request.Host)
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
	}
	return host
}

var subPageTemplate = template.Must(template.New("subPage").Parse(subPageHTML))

const subPageHTML = `<!DOCTYPE html>
<html lang="{{.Lang}}" dir="{{.Dir}}" data-theme="{{.Theme}}"{{if eq .Theme "dark"}} class="dark"{{end}}>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="robots" content="noindex, nofollow">
<meta name="referrer" content="no-referrer">
<title>{{.Brand}}</title>
<script>
(function () {
  try {
    var root = document.documentElement;
    var server = root.getAttribute('data-theme');
    var theme = (server === 'dark' || server === 'light') ? server : localStorage.getItem('sui-theme');
    if (theme !== 'dark' && theme !== 'light') {
      theme = (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) ? 'dark' : 'light';
    }
    if (theme === 'dark') root.classList.add('dark');
    else root.classList.remove('dark');
  } catch (e) {}
})();
</script>
<style>
{{.FontCSS}}
:root {
  color-scheme: light;
  --primary: #2563EB;
  --on-primary: #FFFFFF;
  --primary-container: #EFF6FF;
  --on-primary-container: #1D4ED8;
  --background: #F8FAFC;
  --surface: #FFFFFF;
  --surface-low: #F8FAFC;
  --surface-container: #F1F5F9;
  --surface-high: #E2E8F0;
  --on-surface: #0F172A;
  --on-surface-variant: #475569;
  --outline: #94A3B8;
  --outline-variant: #E2E8F0;
  --success: #059669;
  --success-container: #ECFDF5;
  --on-success-container: #065F46;
  --warning: #D97706;
  --warning-container: #FFFBEB;
  --on-warning-container: #92400E;
  --error: #DC2626;
  --on-error: #FFFFFF;
  --error-container: #FEF2F2;
  --on-error-container: #991B1B;
  --surface-glass: rgba(255, 255, 255, 0.85);
  --backdrop: rgba(15, 23, 42, 0.45);
  --shadow: 0 12px 32px rgba(15, 23, 42, 0.14);
}
html.dark {
  color-scheme: dark;
  --primary: #60A5FA;
  --on-primary: #0B0F19;
  --primary-container: #1E3A8A;
  --on-primary-container: #DBEAFE;
  --background: #0B0F19;
  --surface: #1E293B;
  --surface-low: #0F172A;
  --surface-container: #1E293B;
  --surface-high: #273549;
  --on-surface: #F8FAFC;
  --on-surface-variant: #94A3B8;
  --outline: #64748B;
  --outline-variant: #334155;
  --success: #34D399;
  --success-container: #064E3B;
  --on-success-container: #A7F3D0;
  --warning: #FBBF24;
  --warning-container: #451A03;
  --on-warning-container: #FDE68A;
  --error: #F87171;
  --on-error: #450A0A;
  --error-container: #450A0A;
  --on-error-container: #FECACA;
  --surface-glass: rgba(30, 41, 59, 0.85);
  --backdrop: rgba(0, 0, 0, 0.55);
  --shadow: 0 12px 32px rgba(0, 0, 0, 0.45);
}
*, *::before, *::after { box-sizing: border-box; }
html { -webkit-text-size-adjust: 100%; }
body {
  margin: 0;
  min-height: 100vh;
  background: var(--background);
  color: var(--on-surface);
  font-family: "Vazirmatn", system-ui, -apple-system, "Segoe UI", Tahoma, sans-serif;
  font-size: 14px;
  line-height: 1.6;
  -webkit-font-smoothing: antialiased;
  -webkit-tap-highlight-color: transparent;
}
button { font: inherit; color: inherit; cursor: pointer; }
button:disabled { cursor: default; opacity: 0.55; }
a { color: inherit; text-decoration: none; }
[hidden] { display: none !important; }
h1, h2, h3, p { margin: 0; }
svg.icon { width: 18px; height: 18px; flex: none; }
.mono { font-family: "Source Code Pro", ui-monospace, SFMono-Regular, Menlo, monospace; }
.tnum { font-variant-numeric: tabular-nums; }
.muted { color: var(--on-surface-variant); }
.app-header {
  position: sticky;
  top: 0;
  z-index: 30;
  background: var(--surface-glass);
  -webkit-backdrop-filter: blur(16px);
  backdrop-filter: blur(16px);
  border-bottom: 1px solid var(--outline-variant);
}
.header-inner {
  max-width: 540px;
  margin: 0 auto;
  padding: 12px 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.brand { display: flex; align-items: center; gap: 10px; min-width: 0; }
.brand-mark {
  width: 36px;
  height: 36px;
  border-radius: 14px;
  background: var(--primary-container);
  color: var(--primary);
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.brand-mark svg { width: 17px; height: 17px; }
.brand-text { display: flex; flex-direction: column; min-width: 0; }
.brand-title { font-size: 15px; font-weight: 600; line-height: 1.4; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.brand-sub { font-size: 11px; color: var(--on-surface-variant); line-height: 1.4; }
.header-actions { display: flex; align-items: center; gap: 8px; flex: none; }
.icon-btn {
  width: 36px;
  height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  border: 1px solid var(--outline-variant);
  background: var(--surface);
  color: var(--on-surface-variant);
  transition: background 150ms ease, color 150ms ease, transform 150ms ease;
}
.icon-btn:hover { color: var(--on-surface); background: var(--surface-container); }
.icon-btn:active { transform: scale(0.95); }
.icon-btn .sun { display: none; }
html.dark .icon-btn .sun { display: block; }
html.dark .icon-btn .moon { display: none; }
.lang-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 36px;
  padding: 0 11px;
  border-radius: 999px;
  border: 1px solid var(--outline-variant);
  background: var(--surface);
  color: var(--on-surface-variant);
  font-size: 12px;
  font-weight: 500;
}
.lang-badge:hover { color: var(--on-surface); }
main {
  max-width: 540px;
  margin: 0 auto;
  padding: 16px 16px 48px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.seg {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  padding: 4px;
  border-radius: 20px;
  background: var(--surface-container);
  border: 1px solid var(--outline-variant);
  gap: 2px;
}
.seg-3 { grid-template-columns: repeat(3, minmax(0, 1fr)); border-radius: 16px; padding: 3px; }
.seg-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 10px 12px;
  border-radius: 16px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--on-surface-variant);
  font-size: 14px;
  font-weight: 500;
  transition: background 150ms ease, color 150ms ease;
}
.seg-btn:hover { color: var(--on-surface); }
.seg-btn.active {
  background: var(--surface);
  color: var(--primary);
  border-color: var(--outline-variant);
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.08);
}
.seg-3 .seg-btn { padding: 7px 8px; border-radius: 12px; font-size: 12px; }
.tab-section { display: flex; flex-direction: column; gap: 14px; }
.card {
  border-radius: 20px;
  background: var(--surface);
  border: 1px solid var(--outline-variant);
  padding: 16px;
}
.card-flush {
  padding: 4px 16px;
  display: flex;
  flex-direction: column;
}
.user-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.user-main { display: flex; align-items: center; gap: 12px; min-width: 0; }
.avatar {
  width: 48px;
  height: 48px;
  border-radius: 999px;
  background: var(--primary-container);
  color: var(--primary);
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.avatar svg { width: 24px; height: 24px; }
.user-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.user-name { font-size: 15px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.user-group { display: flex; align-items: center; gap: 4px; color: var(--on-surface-variant); font-size: 13px; }
.user-group svg { width: 14px; height: 14px; }
.pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
}
.pill-success { background: var(--success-container); color: var(--on-success-container); }
.pill-primary { background: var(--primary-container); color: var(--on-primary-container); }
.pill-muted { background: var(--surface-high); color: var(--on-surface-variant); }
.dot { width: 6px; height: 6px; border-radius: 999px; background: currentColor; flex: none; }
.pill-success .dot { background: var(--success); }
.gauges { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.gauge-card { display: flex; flex-direction: column; align-items: center; gap: 8px; }
.gauge-head { width: 100%; display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.gauge-label { font-size: 12px; font-weight: 500; color: var(--on-surface-variant); }
.gauge-icon { color: var(--primary); }
.gauge-box {
  position: relative;
  width: 100%;
  max-width: 148px;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 4px;
}
.gauge-box svg { width: 100%; height: auto; overflow: visible; }
.gauge-track { stroke: var(--surface-high); }
.gauge-arc { stroke: var(--primary); transition: stroke-dashoffset 400ms ease; }
.gauge-expired .gauge-arc { stroke: var(--error); }
.gauge-center {
  margin-top: -32px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}
.gauge-big { font-size: 15px; font-weight: 600; color: var(--primary); line-height: 1.5; }
.gauge-expired .gauge-big { color: var(--error); }
.gauge-small { font-size: 11px; color: var(--on-surface-variant); margin-top: 2px; overflow-wrap: anywhere; }
.card-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.card-title { display: flex; align-items: center; gap: 8px; font-size: 15px; font-weight: 600; }
.card-title svg { color: var(--primary); }
.traffic-total { font-size: 13px; white-space: nowrap; }
.bar {
  width: 100%;
  height: 10px;
  margin-top: 12px;
  border-radius: 999px;
  background: var(--surface-high);
  overflow: hidden;
  display: flex;
}
.bar-down { height: 100%; background: var(--primary); transition: width 300ms ease; }
.bar-up { height: 100%; background: var(--success); transition: width 300ms ease; }
.legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: 14px;
  padding-top: 2px;
}
.legend-item { display: flex; align-items: center; gap: 8px; font-size: 13px; }
.legend-dot { width: 10px; height: 10px; border-radius: 999px; flex: none; }
.legend-dot.down { background: var(--primary); }
.legend-dot.up { background: var(--success); }
.kv-list { display: flex; flex-direction: column; }
.kv {
  padding: 12px 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  border-top: 1px solid var(--outline-variant);
}
.kv:first-child { border-top: none; }
.kv-label { font-size: 14px; color: var(--on-surface-variant); }
.kv-value { font-size: 14px; font-weight: 500; display: inline-flex; align-items: center; gap: 6px; flex-wrap: wrap; justify-content: flex-end; }
.actions { display: flex; flex-direction: column; gap: 10px; }
.actions-row { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 12px 16px;
  border-radius: 16px;
  border: 1px solid transparent;
  font-size: 14px;
  font-weight: 500;
  transition: transform 150ms ease, opacity 150ms ease, border-color 150ms ease;
  text-align: center;
}
.btn:active { transform: scale(0.98); }
.btn-primary { background: var(--primary); color: var(--on-primary); }
.btn-primary:hover { opacity: 0.95; }
.btn-outline { background: var(--surface); border-color: var(--outline-variant); color: var(--on-surface); }
.btn-outline:hover { border-color: var(--primary); }
.btn-soft { background: var(--primary-container); color: var(--on-primary-container); }
.btn-soft:hover { opacity: 0.92; }
.btn-block { width: 100%; }
.ping-card { display: flex; flex-direction: column; gap: 14px; }
.ping-list { display: flex; flex-direction: column; gap: 10px; }
.ping-row {
  border-radius: 16px;
  background: var(--surface-low);
  border: 1px solid var(--outline-variant);
  padding: 14px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.row-main { display: flex; align-items: center; gap: 12px; min-width: 0; }
.proto-tile {
  width: 36px;
  height: 36px;
  border-radius: 12px;
  border: 1px solid var(--outline-variant);
  background: var(--surface);
  color: var(--primary);
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
  font-family: "Source Code Pro", ui-monospace, monospace;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.02em;
}
.row-text { display: flex; flex-direction: column; min-width: 0; }
.row-name { font-size: 14px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.row-sub { font-size: 12px; color: var(--on-surface-variant); overflow-wrap: anywhere; direction: ltr; text-align: start; }
.row-side { display: flex; align-items: center; gap: 10px; flex: none; }
.ping-state { display: inline-flex; align-items: center; gap: 4px; font-size: 12px; font-weight: 500; color: var(--on-surface-variant); }
.ping-state.ok { color: var(--success); }
.ping-state.ok .dot { background: var(--success); }
.ping-state.err { color: var(--error); }
.ping-state.err .dot { background: var(--error); }
.ping-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 64px;
  padding: 4px 10px;
  border-radius: 10px;
  background: var(--surface-high);
  color: var(--on-surface-variant);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  direction: ltr;
}
.ping-badge.ok { background: var(--success-container); color: var(--on-success-container); }
.ping-badge.warn { background: var(--warning-container); color: var(--on-warning-container); }
.ping-badge.err { background: var(--error-container); color: var(--on-error-container); }
.info-box {
  border-radius: 20px;
  background: var(--primary-container);
  border: 1px solid var(--outline-variant);
  padding: 14px;
  display: flex;
  align-items: flex-start;
  gap: 10px;
  color: var(--on-surface-variant);
  font-size: 13px;
  line-height: 1.8;
}
.info-box svg { color: var(--primary); margin-top: 3px; }
.empty { text-align: center; color: var(--on-surface-variant); font-size: 13px; padding: 20px 0; }
.spin { animation: spin 0.9s linear infinite; }
@keyframes spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }
.overlay {
  position: fixed;
  inset: 0;
  z-index: 50;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  background: var(--backdrop);
  -webkit-backdrop-filter: blur(3px);
  backdrop-filter: blur(3px);
  padding: 0;
}
.sheet {
  width: 100%;
  max-width: 448px;
  max-height: 85vh;
  overflow-y: auto;
  border-radius: 20px 20px 0 0;
  background: var(--surface);
  border: 1px solid var(--outline-variant);
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  animation: sheetUp 220ms cubic-bezier(0.2, 0.8, 0.2, 1);
  box-shadow: var(--shadow);
}
@keyframes sheetUp { from { opacity: 0; transform: translateY(18px); } to { opacity: 1; transform: translateY(0); } }
@media (min-width: 640px) {
  .overlay { align-items: center; padding: 16px; }
  .sheet { border-radius: 20px; }
}
.grabber { width: 40px; height: 4px; border-radius: 999px; background: var(--outline-variant); margin: -4px auto 0; }
@media (min-width: 640px) { .grabber { display: none; } }
.sheet-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.sheet-title { font-size: 15px; font-weight: 600; }
.sheet-close {
  width: 32px;
  height: 32px;
  border-radius: 999px;
  border: none;
  background: transparent;
  color: var(--on-surface-variant);
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.sheet-close:hover { background: var(--surface-container); }
.qr-frame {
  border-radius: 20px;
  background: var(--surface-low);
  border: 1px solid var(--outline-variant);
  padding: 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}
.qr-box {
  padding: 12px;
  border-radius: 16px;
  background: #fff;
  border: 1px solid var(--outline-variant);
}
.qr-svg { width: 144px; height: 144px; display: block; }
.url-row {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 16px;
  background: var(--surface);
  border: 1px solid var(--outline-variant);
}
.url-text {
  flex: 1;
  min-width: 0;
  font-size: 12px;
  color: var(--on-surface-variant);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  direction: ltr;
  text-align: left;
}
.copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border-radius: 12px;
  border: none;
  background: var(--primary-container);
  color: var(--on-primary-container);
  font-size: 12px;
  font-weight: 500;
  flex: none;
}
.copy-btn:hover { opacity: 0.9; }
.server-list { display: flex; flex-direction: column; gap: 8px; }
.server-row {
  border-radius: 16px;
  background: var(--surface-low);
  border: 1px solid var(--outline-variant);
  padding: 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.server-row-text { display: flex; flex-direction: column; min-width: 0; }
.server-name { font-size: 14px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.server-sub { font-size: 11px; color: var(--on-surface-variant); direction: ltr; text-align: start; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.copy-outline {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 6px 10px;
  border-radius: 12px;
  border: 1px solid var(--outline-variant);
  background: var(--surface);
  color: var(--on-surface);
  font-size: 12px;
  font-weight: 500;
  flex: none;
}
.copy-outline:hover { border-color: var(--primary); }
.toast {
  position: fixed;
  bottom: 20px;
  left: 50%;
  transform: translate(-50%, 8px);
  z-index: 60;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 16px;
  border-radius: 16px;
  background: var(--on-surface);
  color: var(--surface);
  border: 1px solid var(--outline-variant);
  box-shadow: var(--shadow);
  font-size: 14px;
  font-weight: 500;
  opacity: 0;
  pointer-events: none;
  transition: opacity 200ms ease, transform 200ms ease;
  max-width: calc(100vw - 32px);
}
.toast.show { opacity: 1; transform: translate(-50%, 0); }
.toast svg { color: var(--success); }
html.dark .toast { background: var(--surface-high); color: var(--on-surface); }
</style>
</head>
<body>
<header class="app-header">
  <div class="header-inner">
    <div class="brand">
      <div class="brand-mark" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="4" width="16" height="6" rx="2"></rect><rect x="4" y="14" width="16" height="6" rx="2"></rect><path d="M8 7h.01M8 17h.01M12 7h4M12 17h4"></path></svg>
      </div>
      <div class="brand-text">
        <span class="brand-title">{{.Brand}}</span>
        <span class="brand-sub mono" dir="ltr">{{.Labels.BrandSub}}</span>
      </div>
    </div>
    <div class="header-actions">
      <button id="theme-toggle" type="button" class="icon-btn" aria-label="{{.Labels.ThemeToggle}}">
        <svg class="icon moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"></path></svg>
        <svg class="icon sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"></circle><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"></path></svg>
      </button>
      <a class="lang-badge" href="?format=html&amp;lang={{.LangOther}}" aria-label="{{.Labels.LangToggle}}" rel="nofollow">
        <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"></circle><path d="M3 12h18M12 3a15 15 0 0 1 4 9 15 15 0 0 1-4 9 15 15 0 0 1-4-9 15 15 0 0 1 4-9z"></path></svg>
        <span>{{.Labels.LangName}}</span>
      </a>
    </div>
  </div>
</header>

<main>
  <nav class="seg" aria-label="{{.Labels.Sections}}">
    <button id="seg-overview" type="button" class="seg-btn active" aria-pressed="true">
      <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9h-9z"></path><path d="M14 3.5A9 9 0 0 1 20.5 10H14z"></path></svg>
      <span>{{.Labels.Overview}}</span>
    </button>
    <button id="seg-status" type="button" class="seg-btn" aria-pressed="false">
      <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="4" y="4" width="16" height="6" rx="2"></rect><rect x="4" y="14" width="16" height="6" rx="2"></rect><path d="M8 7h.01M8 17h.01M12 7h4M12 17h4"></path></svg>
      <span>{{.Labels.ServiceStatus}}</span>
    </button>
  </nav>

  <section id="tab-overview" class="tab-section" aria-label="{{.Labels.Overview}}">
    <article class="card user-card">
      <div class="user-main">
        <div class="avatar" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="4"></circle><path d="M4 20c1.6-3.4 4.7-5 8-5s6.4 1.6 8 5"></path></svg>
        </div>
        <div class="user-text">
          <h1 class="user-name">{{.Name}}</h1>
          <div class="user-group">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3l9 5-9 5-9-5 9-5z"></path><path d="M3 13l9 5 9-5"></path></svg>
            <span>{{.Group}}</span>
          </div>
        </div>
      </div>
      {{if .Enabled}}<span class="pill pill-success"><span class="dot"></span><span>{{.Labels.Active}}</span></span>{{else}}<span class="pill pill-muted"><span class="dot"></span><span>{{.Labels.Disabled}}</span></span>{{end}}
    </article>

    <div class="gauges">
      <article class="card gauge-card">
        <div class="gauge-head">
          <span class="gauge-label">{{.Labels.DataUsage}}</span>
          <svg class="icon gauge-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 15a8 8 0 1 1 16 0"></path><path d="M12 15l4-5"></path></svg>
        </div>
        <div class="gauge-box">
          <svg viewBox="0 0 140 82" aria-hidden="true">
            <path class="gauge-track" d="M 16 72 A 54 54 0 0 1 124 72" fill="none" stroke-width="10" stroke-linecap="round"></path>
            <path class="gauge-arc" d="M 16 72 A 54 54 0 0 1 124 72" fill="none" stroke-width="10" stroke-linecap="round" stroke-dasharray="170" stroke-dashoffset="{{.VolumeArc}}"></path>
          </svg>
          <div class="gauge-center">
            <span class="gauge-big">{{.VolumeBig}}</span>
            <span class="gauge-small tnum">{{.VolumeTiny}}</span>
          </div>
        </div>
      </article>

      <article class="card gauge-card{{if .Expired}} gauge-expired{{end}}">
        <div class="gauge-head">
          <span class="gauge-label">{{.Labels.TimeLeft}}</span>
          <svg class="icon gauge-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"></circle><path d="M12 7v5l3 2"></path></svg>
        </div>
        <div class="gauge-box">
          <svg viewBox="0 0 140 82" aria-hidden="true">
            <path class="gauge-track" d="M 16 72 A 54 54 0 0 1 124 72" fill="none" stroke-width="10" stroke-linecap="round"></path>
            <path class="gauge-arc" d="M 16 72 A 54 54 0 0 1 124 72" fill="none" stroke-width="10" stroke-linecap="round" stroke-dasharray="170" stroke-dashoffset="{{.TimeArc}}"></path>
          </svg>
          <div class="gauge-center">
            <span class="gauge-big">{{.TimeBig}}</span>
            <span class="gauge-small">{{if .HasExpiry}}<span data-ts="{{.ExpiryTS}}">{{.ExpiryStr}}</span>{{else}}{{.Labels.NoExpiry}}{{end}}</span>
          </div>
        </div>
      </article>
    </div>

    <article class="card">
      <div class="card-head">
        <h2 class="card-title">
          <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M7 4v12M7 4l-3 3M7 4l3 3M17 20V8M17 20l-3-3M17 20l3-3"></path></svg>
          <span>{{.Labels.TrafficTitle}}</span>
        </h2>
        <span class="muted traffic-total"><span class="mono tnum" dir="ltr">{{.Used.Value}}</span> {{.Used.Unit}}</span>
      </div>
      <div class="bar" role="img" aria-label="{{.Labels.Download}} {{.Down.Value}} {{.Down.Unit}} / {{.Labels.Upload}} {{.Up.Value}} {{.Up.Unit}}">
        <div class="bar-down" style="width: {{.DownPct}}%"></div>
        <div class="bar-up" style="width: {{.UpPct}}%"></div>
      </div>
      <div class="legend">
        <div class="legend-item">
          <span class="legend-dot down"></span>
          <span class="muted">{{.Labels.Download}}</span>
          <span class="tnum"><span class="mono" dir="ltr">{{.Down.Value}}</span> {{.Down.Unit}}</span>
        </div>
        <div class="legend-item">
          <span class="legend-dot up"></span>
          <span class="muted">{{.Labels.Upload}}</span>
          <span class="tnum"><span class="mono" dir="ltr">{{.Up.Value}}</span> {{.Up.Unit}}</span>
        </div>
      </div>
    </article>

    <article class="card card-flush">
      <div class="kv-list">
        <div class="kv">
          <span class="kv-label">{{.Labels.StartDate}}</span>
          <span class="kv-value">{{if .CreatedTS}}<span data-ts="{{.CreatedTS}}">{{.CreatedStr}}</span>{{else}}—{{end}}</span>
        </div>
        <div class="kv">
          <span class="kv-label">{{.Labels.ExpiryDate}}</span>
          <span class="kv-value">{{if .HasExpiry}}<span data-ts="{{.ExpiryTS}}">{{.ExpiryStr}}</span>{{else}}{{.Labels.NoExpiry}}{{end}}</span>
        </div>
        <div class="kv">
          <span class="kv-label">{{.Labels.Remaining}}</span>
          <span class="kv-value">{{if .Unlimited}}<span class="pill pill-muted">{{.Labels.Unlimited}}</span>{{else}}<span class="tnum"><span class="mono" dir="ltr">{{.Left.Value}}</span> {{.Left.Unit}}</span>{{end}}</span>
        </div>
        <div class="kv">
          <span class="kv-label">{{.Labels.ServersStatus}}</span>
          <span class="kv-value">
            <span class="pill pill-primary tnum">{{.CountLabel}}</span>
            {{if .Enabled}}<span class="pill pill-success"><span class="dot"></span><span>{{.Labels.Online}}</span></span>{{else}}<span class="pill pill-muted"><span class="dot"></span><span>{{.Labels.Offline}}</span></span>{{end}}
          </span>
        </div>
      </div>
    </article>

    <div class="actions">
      <div class="actions-row">
        <button id="open-sub-link" type="button" class="btn btn-primary">
          <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="4" y="4" width="6" height="6" rx="1"></rect><rect x="14" y="4" width="6" height="6" rx="1"></rect><rect x="4" y="14" width="6" height="6" rx="1"></rect><path d="M14 14h2v2h-2zM18 18h2v2h-2zM18 14h2M14 20h2"></path></svg>
          <span>{{.Labels.GetLink}}</span>
        </button>
        <button id="open-server-list" type="button" class="btn btn-outline">
          <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="4" y="4" width="16" height="6" rx="2"></rect><rect x="4" y="14" width="16" height="6" rx="2"></rect><path d="M8 7h.01M8 17h.01M12 7h4M12 17h4"></path></svg>
          <span>{{.Labels.ServerList}} ({{.NodeCount}})</span>
        </button>
      </div>
      <button id="copy-all" type="button" class="btn btn-outline btn-block"{{if not .CopyAll}} disabled{{end}}>
        <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="11" height="11" rx="2"></rect><path d="M5 15V6a2 2 0 0 1 2-2h9"></path></svg>
        <span>{{.Labels.CopyAll}}</span>
      </button>
    </div>
  </section>

  <section id="tab-status" class="tab-section" hidden aria-label="{{.Labels.PingTitle}}">
    <article class="card ping-card">
      <div class="card-head">
        <h2 class="card-title">
          <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 18a8 8 0 0 1 16 0"></path><path d="M12 18l4-6"></path><circle cx="12" cy="18" r="1"></circle></svg>
          <span>{{.Labels.PingTitle}}</span>
        </h2>
        <span id="ping-summary" class="pill pill-primary tnum">{{.CountLabel}}</span>
      </div>
      <div id="ping-list" class="ping-list">
        {{range .Nodes}}
        <div class="ping-row" data-uri="{{.Uri}}" data-host="{{.Host}}" data-port="{{.Port}}">
          <div class="row-main">
            <div class="proto-tile" aria-hidden="true">{{.Badge}}</div>
            <div class="row-text">
              <span class="row-name">{{.Name}}</span>
              <span class="row-sub mono">{{.Summary}}</span>
            </div>
          </div>
          <div class="row-side">
            <span class="ping-state muted"><span class="dot"></span><span>{{$.Labels.Untested}}</span></span>
            <span class="ping-badge">—</span>
          </div>
        </div>
        {{else}}
        <div class="empty">{{.Labels.NoNodes}}</div>
        {{end}}
      </div>
      <button id="retest-ping" type="button" class="btn btn-soft btn-block"{{if not .Nodes}} disabled{{end}}>
        <svg id="retest-icon" class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 11a8 8 0 0 0-14.9-3M4 4v4h4M4 13a8 8 0 0 0 14.9 3M20 20v-4h-4"></path></svg>
        <span id="retest-label">{{.Labels.Retest}}</span>
      </button>
    </article>
    <aside class="info-box" aria-label="{{.Labels.PingTitle}}">
      <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"></circle><path d="M12 11v5M12 8h.01"></path></svg>
      <p>{{.Labels.PingInfo}}</p>
    </aside>
  </section>
</main>

<div id="modal-sub-link" class="overlay" hidden role="dialog" aria-modal="true" aria-labelledby="sub-link-title">
  <div class="sheet">
    <div class="grabber"></div>
    <div class="sheet-head">
      <h3 id="sub-link-title" class="sheet-title">{{.Labels.SubLinkTitle}}</h3>
      <button type="button" class="sheet-close" data-close aria-label="{{.Labels.Close}}">
        <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18"></path></svg>
      </button>
    </div>
    <div class="seg seg-3" role="tablist" aria-label="{{.Labels.SubLinkTitle}}">
      {{range $i, $l := .Links}}
      <button type="button" class="seg-btn{{if eq $i 0}} active{{end}}" data-link-tab="{{$i}}" data-url="{{$l.Url}}" role="tab" aria-selected="{{if eq $i 0}}true{{else}}false{{end}}">{{$l.Label}}</button>
      {{end}}
    </div>
    <div class="qr-frame">
      <div class="qr-box">
        {{range $i, $l := .Links}}
        <svg class="qr-svg" data-qr="{{$i}}" viewBox="0 0 {{$l.QRViewBox}} {{$l.QRViewBox}}" fill="none" role="img" aria-label="{{$.Labels.QRCode}}"{{if ne $i 0}} hidden{{end}}>
          <rect width="100%" height="100%" fill="#ffffff"></rect>
          <path d="{{$l.QRPath}}" fill="#0b0f19"></path>
        </svg>
        {{end}}
      </div>
      <div class="url-row">
        <code id="sub-url-text" class="url-text mono">{{(index .Links 0).Url}}</code>
        <button id="copy-sub-url" type="button" class="copy-btn">
          <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="11" height="11" rx="2"></rect><path d="M5 15V6a2 2 0 0 1 2-2h9"></path></svg>
          <span>{{.Labels.Copy}}</span>
        </button>
      </div>
    </div>
    <button id="copy-sub-close" type="button" class="btn btn-primary btn-block">{{.Labels.CopyAndClose}}</button>
  </div>
</div>

<div id="modal-server-list" class="overlay" hidden role="dialog" aria-modal="true" aria-labelledby="server-list-title">
  <div class="sheet">
    <div class="grabber"></div>
    <div class="sheet-head">
      <h3 id="server-list-title" class="sheet-title">{{.Labels.ServerList}} ({{.NodeCount}})</h3>
      <button type="button" class="sheet-close" data-close aria-label="{{.Labels.Close}}">
        <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18"></path></svg>
      </button>
    </div>
    <div class="server-list">
      {{range .Nodes}}
      <div class="server-row">
        <div class="server-row-text">
          <span class="server-name">{{.Name}}</span>
          <span class="server-sub mono">{{.Summary}}</span>
        </div>
        <button type="button" class="copy-outline" data-copy="{{.Uri}}">
          <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="11" height="11" rx="2"></rect><path d="M5 15V6a2 2 0 0 1 2-2h9"></path></svg>
          <span>{{$.Labels.Copy}}</span>
        </button>
      </div>
      {{else}}
      <div class="empty">{{.Labels.NoNodes}}</div>
      {{end}}
    </div>
  </div>
</div>

<div id="toast" class="toast" role="status" aria-live="polite">
  <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"></circle><path d="M8 12.5l2.6 2.6L16 9.5"></path></svg>
  <span id="toast-text"></span>
</div>

<script>
(function () {
  var labels = {
    online: {{.Labels.Online}},
    offline: {{.Labels.Offline}},
    unreachable: {{.Labels.Unreachable}},
    from: {{.Labels.Of}},
    active: {{.Labels.Active}},
    testing: {{.Labels.Testing}},
    retest: {{.Labels.Retest}},
    pingDone: {{.Labels.PingDone}},
    pingFailed: {{.Labels.PingFailed}},
    linkCopied: {{.Labels.LinkCopied}},
    configCopied: {{.Labels.ConfigCopied}},
    allCopied: {{.Labels.AllCopied}}
  };
  var lang = document.documentElement.lang;

  // The page keeps the user's theme for them: beside the browser's own copy
  // it is saved on the server, under the subscription the link carries.
  function savePref(payload) {
    try {
      var url = location.pathname.replace(/\/+$/, '') + '/pref';
      fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
        credentials: 'same-origin',
        keepalive: true
      }).catch(function () {});
    } catch (e) {}
  }

  // A theme chosen before the page kept it for the user is sent once.
  try {
    var serverTheme = document.documentElement.getAttribute('data-theme');
    var localTheme = localStorage.getItem('sui-theme');
    if (!serverTheme && (localTheme === 'dark' || localTheme === 'light')) {
      savePref({ theme: localTheme });
    }
  } catch (e) {}

  // Theme toggle, kept in the same place the panel keeps it and saved for the user.
  var themeBtn = document.getElementById('theme-toggle');
  if (themeBtn) {
    themeBtn.addEventListener('click', function () {
      var dark = document.documentElement.classList.toggle('dark');
      var theme = dark ? 'dark' : 'light';
      document.documentElement.setAttribute('data-theme', theme);
      try { localStorage.setItem('sui-theme', theme); } catch (e) {}
      savePref({ theme: theme });
    });
  }

  // Dates in the reader's calendar: Persian for the Persian page.
  var dateEls = document.querySelectorAll('[data-ts]');
  for (var d = 0; d < dateEls.length; d++) {
    var ts = Number(dateEls[d].getAttribute('data-ts'));
    if (!ts) continue;
    try {
      dateEls[d].textContent = new Intl.DateTimeFormat(lang === 'fa' ? 'fa-IR' : 'en-US', {
        calendar: lang === 'fa' ? 'persian' : 'gregory',
        day: 'numeric',
        month: 'long',
        year: 'numeric'
      }).format(new Date(ts * 1000));
    } catch (e) {}
  }

  function fallbackCopy(text, done) {
    var area = document.createElement('textarea');
    area.value = text;
    area.setAttribute('readonly', '');
    area.style.position = 'fixed';
    area.style.opacity = '0';
    document.body.appendChild(area);
    area.select();
    try { document.execCommand('copy'); done(); } catch (e) {}
    document.body.removeChild(area);
  }
  function copy(text, done) {
    if (navigator.clipboard && window.isSecureContext) {
      navigator.clipboard.writeText(text).then(done, function () { fallbackCopy(text, done); });
      return;
    }
    fallbackCopy(text, done);
  }

  var toast = document.getElementById('toast');
  var toastText = document.getElementById('toast-text');
  var toastTimer = null;
  function showToast(msg) {
    if (!toast || !toastText) return;
    toastText.textContent = msg;
    toast.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(function () { toast.classList.remove('show'); }, 2400);
  }

  // Tabs: overview and server status.
  var tabOverview = document.getElementById('tab-overview');
  var tabStatus = document.getElementById('tab-status');
  var segOverview = document.getElementById('seg-overview');
  var segStatus = document.getElementById('seg-status');
  var pingStarted = false;
  function showTab(which) {
    var overview = which === 'overview';
    tabOverview.hidden = !overview;
    tabStatus.hidden = overview;
    segOverview.classList.toggle('active', overview);
    segStatus.classList.toggle('active', !overview);
    segOverview.setAttribute('aria-pressed', overview ? 'true' : 'false');
    segStatus.setAttribute('aria-pressed', overview ? 'false' : 'true');
    if (!overview && !pingStarted) {
      pingStarted = true;
      runPing();
    }
  }
  segOverview.addEventListener('click', function () { showTab('overview'); });
  segStatus.addEventListener('click', function () { showTab('status'); });

  // Bottom-sheet dialogs.
  var overlays = document.querySelectorAll('.overlay');
  function closeSheets() {
    for (var i = 0; i < overlays.length; i++) overlays[i].hidden = true;
  }
  function openSheet(id) {
    closeSheets();
    var el = document.getElementById(id);
    if (el) el.hidden = false;
  }
  for (var o = 0; o < overlays.length; o++) {
    (function (overlay) {
      overlay.addEventListener('click', function (e) {
        if (e.target === overlay) closeSheets();
      });
      var closers = overlay.querySelectorAll('[data-close]');
      for (var c = 0; c < closers.length; c++) {
        closers[c].addEventListener('click', closeSheets);
      }
    })(overlays[o]);
  }
  document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape') closeSheets();
  });
  document.getElementById('open-sub-link').addEventListener('click', function () { openSheet('modal-sub-link'); });
  document.getElementById('open-server-list').addEventListener('click', function () { openSheet('modal-server-list'); });

  // Subscription link formats shown in the link sheet.
  var linkTabs = document.querySelectorAll('[data-link-tab]');
  var urlCodes = [];
  for (var u = 0; u < linkTabs.length; u++) {
    urlCodes.push(linkTabs[u].getAttribute('data-url') || '');
  }
  var currentLink = 0;
  function selectLink(index) {
    currentLink = index;
    var codeEl = document.getElementById('sub-url-text');
    for (var i = 0; i < linkTabs.length; i++) {
      var on = i === index;
      linkTabs[i].classList.toggle('active', on);
      linkTabs[i].setAttribute('aria-selected', on ? 'true' : 'false');
    }
    var qrs = document.querySelectorAll('#modal-sub-link [data-qr]');
    for (var q = 0; q < qrs.length; q++) {
      qrs[q].hidden = Number(qrs[q].getAttribute('data-qr')) !== index;
    }
    if (codeEl) codeEl.textContent = urlCodes[index] || '';
  }
  for (var t = 0; t < linkTabs.length; t++) {
    (function (idx) {
      linkTabs[idx].addEventListener('click', function () { selectLink(idx); });
    })(t);
  }
  var copyUrlBtn = document.getElementById('copy-sub-url');
  copyUrlBtn.addEventListener('click', function () {
    copy(urlCodes[currentLink] || '', function () { showToast(labels.linkCopied); });
  });
  document.getElementById('copy-sub-close').addEventListener('click', function () {
    copy(urlCodes[currentLink] || '', function () {
      showToast(labels.linkCopied);
      closeSheets();
    });
  });

  // Copy one config or all of them.
  var copyButtons = document.querySelectorAll('[data-copy]');
  for (var b = 0; b < copyButtons.length; b++) {
    (function (button) {
      button.addEventListener('click', function () {
        copy(button.getAttribute('data-copy') || '', function () { showToast(labels.configCopied); });
      });
    })(copyButtons[b]);
  }
  var copyAllBtn = document.getElementById('copy-all');
  copyAllBtn.addEventListener('click', function () {
    var parts = [];
    var rows = document.querySelectorAll('#ping-list [data-uri]');
    for (var r = 0; r < rows.length; r++) parts.push(rows[r].getAttribute('data-uri') || '');
    if (!parts.length) return;
    copy(parts.join('\n'), function () { showToast(labels.allCopied); });
  });

  // Ping test: the panel measures a TCP connect to each server.
  var pingRows = document.querySelectorAll('#ping-list .ping-row');
  var retestBtn = document.getElementById('retest-ping');
  var retestIcon = document.getElementById('retest-icon');
  var retestLabel = document.getElementById('retest-label');
  var pingSummary = document.getElementById('ping-summary');
  var pingBusy = false;
  function pingUrl() {
    return location.pathname.replace(/\/+$/, '') + '/ping';
  }
  function setState(row, ok, text) {
    var state = row.querySelector('.ping-state');
    if (!state) return;
    state.classList.remove('muted', 'ok', 'err');
    state.classList.add(ok ? 'ok' : 'err');
    var span = state.querySelector('span:last-child');
    if (span) span.textContent = text;
  }
  function setBadge(row, ms, ok) {
    var badge = row.querySelector('.ping-badge');
    if (!badge) return;
    badge.classList.remove('ok', 'warn', 'err');
    if (!ok) {
      badge.textContent = '—';
      badge.classList.add('err');
      return;
    }
    badge.textContent = ms + ' ms';
    if (ms < 150) badge.classList.add('ok');
    else if (ms <= 250) badge.classList.add('warn');
    else badge.classList.add('err');
  }
  function runPing() {
    if (pingBusy || !pingRows.length) return;
    pingBusy = true;
    retestBtn.disabled = true;
    retestIcon.classList.add('spin');
    retestLabel.textContent = labels.testing;
    for (var i = 0; i < pingRows.length; i++) {
      var badge = pingRows[i].querySelector('.ping-badge');
      if (badge) { badge.classList.remove('ok', 'warn', 'err'); badge.textContent = '...'; }
    }
    fetch(pingUrl(), { headers: { 'Accept': 'application/json' }, cache: 'no-store', credentials: 'same-origin' })
      .then(function (res) {
        if (!res.ok) throw new Error('HTTP ' + res.status);
        return res.json();
      })
      .then(function (data) {
        var pings = (data && data.pings) || [];
        var okCount = 0;
        for (var i = 0; i < pingRows.length; i++) {
          var p = pings[i];
          if (p && p.ok) {
            okCount++;
            setState(pingRows[i], true, labels.online);
            setBadge(pingRows[i], p.ms, true);
          } else {
            setState(pingRows[i], false, labels.unreachable);
            setBadge(pingRows[i], 0, false);
          }
        }
        if (pingSummary) pingSummary.textContent = okCount + ' ' + labels.from + ' ' + pingRows.length + ' ' + labels.active;
        showToast(labels.pingDone);
      })
      .catch(function () {
        for (var i = 0; i < pingRows.length; i++) {
          setState(pingRows[i], false, labels.unreachable);
          setBadge(pingRows[i], 0, false);
        }
        showToast(labels.pingFailed);
      })
      .then(function () {
        pingBusy = false;
        retestBtn.disabled = false;
        retestIcon.classList.remove('spin');
        retestLabel.textContent = labels.retest;
      });
  }
  retestBtn.addEventListener('click', runPing);
  // A status tab opened directly by a browser with ?tab=status is not used;
  // the button is the only way in, so the test runs when it is pressed.
})();
</script>
</body>
</html>
`
