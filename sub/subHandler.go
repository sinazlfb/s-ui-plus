package sub

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/alireza0/s-ui/logger"
	"github.com/alireza0/s-ui/service"

	"github.com/gin-gonic/gin"
)

type SubHandler struct {
	service.SettingService
	SubService
	JsonService
	ClashService
	customHeaders []customHeader
}

func NewSubHandler(g *gin.RouterGroup, customHeaders ...customHeader) {
	a := &SubHandler{customHeaders: customHeaders}
	a.initRouter(g)
}

func (s *SubHandler) initRouter(g *gin.RouterGroup) {
	g.GET("/:subid", s.subs)
	g.HEAD("/:subid", s.subHeaders)
	g.GET("/:subid/ping", s.subPagePing)
	g.POST("/:subid/pref", s.subPagePref)
}

func (s *SubHandler) subs(c *gin.Context) {
	var headers []string
	var result *string
	var err error
	subId := c.Param("subid")
	format, isFormat := c.GetQuery("format")
	if !isFormat {
		c.Writer.Header().Add("Vary", "User-Agent")
		format = formatForUserAgent(c.Request.UserAgent())
	}
	// A browser opening the link asks for a page: it gets the subscription
	// page when the operator turned that on, while the clients read their
	// format as before. format=html asks for the page from anything.
	showPage, pageErr := s.SettingService.GetSubPage()
	if pageErr != nil {
		logger.Error(pageErr)
	}
	if showPage && ((!isFormat && isBrowser(c.Request)) || (isFormat && format == "html")) {
		s.subPage(c, subId)
		return
	}
	switch {
	case format == "json":
		result, headers, err = s.JsonService.GetJson(subId, format)
	case format == "clash":
		result, headers, err = s.ClashService.GetClash(subId)
	case format == "happ":
		result, headers, err = s.SubService.getSubs(subId, happLinks)
	case !isFormat:
		result, headers, err = s.SubService.GetSubs(subId)
	}
	if err != nil || result == nil {
		logger.Error(err)
		c.String(400, "Error!")
		return
	}

	s.addHeaders(c, headers)

	c.String(200, *result)
}

// subPage answers a browser that opened the subscription link with the
// subscription page: the client's traffic and expiry, the links to every
// format, and the configs it carries.
func (s *SubHandler) subPage(c *gin.Context, subId string) {
	base, err := s.SettingService.GetFinalSubURI(requestHostname(c))
	if err != nil {
		logger.Error(err)
		c.String(400, "Error!")
		return
	}
	// The language chosen last time is used when the link does not ask for
	// one; an explicit ?lang= is remembered for the next visit as well.
	savedLang, _ := loadSubPref(subId)
	explicitLang := ""
	if q := c.Query("lang"); q == "fa" || q == "en" {
		explicitLang = q
	}
	lang := explicitLang
	if lang == "" {
		lang = savedLang
	}
	if lang == "" {
		lang = pageLang(c.Request)
	}
	page, headers, err := s.SubService.GetPage(subId, base, lang)
	if err != nil || page == nil {
		logger.Error(err)
		c.String(400, "Error!")
		return
	}
	if explicitLang != "" && explicitLang != savedLang {
		if saveErr := saveSubPref(subId, explicitLang, ""); saveErr != nil {
			logger.Error("unable to save the subscription page language: ", saveErr)
		}
	}
	s.addHeaders(c, headers)
	// A page is shown, not downloaded: the attachment header of the
	// subscription would make the browser save the file instead.
	c.Writer.Header().Del("Content-Disposition")
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Referrer-Policy", "no-referrer")
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(*page))
}

// subPagePref remembers the theme or language chosen on the subscription page
// for the user's next visit, on this browser or another one.
func (s *SubHandler) subPagePref(c *gin.Context) {
	showPage, err := s.SettingService.GetSubPage()
	if err != nil {
		logger.Error(err)
	}
	if !showPage {
		c.String(http.StatusNotFound, "Error!")
		return
	}
	var body struct {
		Lang  string `json:"lang"`
		Theme string `json:"theme"`
	}
	if err = c.ShouldBindJSON(&body); err != nil {
		c.String(http.StatusBadRequest, "Error!")
		return
	}
	if err = saveSubPref(c.Param("subid"), body.Lang, body.Theme); err != nil {
		logger.Error("unable to save the subscription page preference: ", err)
		c.String(http.StatusInternalServerError, "Error!")
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// pagePingTimeout is how long one server may take to accept the TCP
// connection the subscription page's ping test opens.
const pagePingTimeout = 1500 * time.Millisecond

// subPagePing answers the subscription page's ping test: for every config
// the page lists, whether a TCP connection from this server to the config's
// server succeeds and how long it took. The configs are read in the same
// order the page lists them.
func (s *SubHandler) subPagePing(c *gin.Context) {
	showPage, err := s.SettingService.GetSubPage()
	if err != nil {
		logger.Error(err)
	}
	if !showPage {
		c.String(http.StatusNotFound, "Error!")
		return
	}
	sub, err := resolveSubscription(c.Param("subid"))
	if err != nil {
		logger.Error(err)
		c.String(400, "Error!")
		return
	}
	// The page lists the configs through LinkService, so the ping does too,
	// and both see them in the same order.
	links := sub.links
	uris := s.SubService.LinkService.GetLinks(&links, "all", "")
	results := make([]pagePingResult, 0, len(uris))
	targets := make([][2]string, 0, len(uris))
	for _, uri := range uris {
		uri = strings.TrimSpace(uri)
		if uri == "" {
			continue
		}
		host, port := pagePingEndpoint(uri)
		targets = append(targets, [2]string{host, port})
	}
	results = make([]pagePingResult, len(targets))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 16)
	for i, target := range targets {
		host, port := target[0], target[1]
		if host == "" || port == "" {
			continue
		}
		wg.Add(1)
		go func(i int, host, port string) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			start := time.Now()
			conn, dialErr := net.DialTimeout("tcp", net.JoinHostPort(host, port), pagePingTimeout)
			if dialErr != nil {
				return
			}
			elapsed := time.Since(start)
			_ = conn.Close()
			results[i] = pagePingResult{Ok: true, Ms: elapsed.Milliseconds()}
		}(i, host, port)
	}
	wg.Wait()
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"pings": results})
}

func (s *SubHandler) subHeaders(c *gin.Context) {
	subId := c.Param("subid")
	sub, err := resolveSubscription(subId)
	if err != nil {
		logger.Error(err)
		c.String(400, "Error!")
		return
	}

	headers := s.SubService.getClientHeaders(sub.client)
	s.addHeaders(c, headers)

	c.Status(200)
}

func (s *SubHandler) addHeaders(c *gin.Context, headers []string) {
	// Custom headers from the settings are part of a subscription, so they
	// are written here, next to the built-in ones, and not for the whole
	// engine: there they were also sent with the 403 of the domain check
	// and with the 404/400 for an unknown path or client. They come first
	// so that a built-in header below still wins over one of the same name.
	for _, h := range s.customHeaders {
		c.Writer.Header().Set(h.key, h.value)
	}
	c.Writer.Header().Set("Subscription-Userinfo", headers[0])
	c.Writer.Header().Set("Profile-Update-Interval", headers[1])
	c.Writer.Header().Set("Profile-Title", headers[2])
	c.Writer.Header().Set("Content-Disposition", contentDispositionHeader(headers[2]))
}

func contentDispositionHeader(name string) string {
	filename := strings.TrimSpace(name)
	if filename == "" {
		filename = "subscription"
	}

	return fmt.Sprintf("attachment; filename=\"%s\"; filename*=UTF-8''%s", asciiSafeFilename(filename), rfc5987Encode(filename))
}

func asciiSafeFilename(filename string) string {
	var builder strings.Builder
	for _, r := range filename {
		switch {
		case r == '"' || r == '\\':
			builder.WriteByte('_')
		case r >= 0x20 && r <= 0x7e:
			builder.WriteRune(r)
		}
	}

	fallback := strings.TrimSpace(builder.String())
	if fallback == "" {
		return "subscription"
	}

	return fallback
}

func rfc5987Encode(filename string) string {
	const hex = "0123456789ABCDEF"

	var builder strings.Builder
	for _, b := range []byte(filename) {
		if isRFC5987AttrChar(b) {
			builder.WriteByte(b)
			continue
		}

		builder.WriteByte('%')
		builder.WriteByte(hex[b>>4])
		builder.WriteByte(hex[b&0x0f])
	}

	return builder.String()
}

func isRFC5987AttrChar(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z':
		return true
	case b >= 'A' && b <= 'Z':
		return true
	case b >= '0' && b <= '9':
		return true
	}

	switch b {
	case '!', '#', '$', '&', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	default:
		return false
	}
}
