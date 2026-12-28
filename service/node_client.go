package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/util"
	"github.com/alireza0/s-ui/util/common"
)

// nodeMsg is what a node's token API answers with: the panel's own Msg.
type nodeMsg struct {
	Success bool            `json:"success"`
	Msg     string          `json:"msg"`
	Obj     json.RawMessage `json:"obj"`
}

// maxNodeResponse bounds what one node may send back. A list of inbounds is
// small; a node that answers with something else must not be able to take the
// panel's memory with it.
const maxNodeResponse = 8 << 20

// maxNodeBackup bounds a database download from a node. A backup is a SQLite
// file, much larger than the lists above, but a node still must not be able to
// take the panel's memory with an unbounded answer.
const maxNodeBackup = 256 << 20

type nodeClient struct {
	node   *model.Node
	client *http.Client
	base   string
}

// newNodeClient prepares the HTTP client one node is reached over: the scheme,
// address, port and base path name its token API, and the TLS settings decide
// what is demanded of the certificate it presents.
func newNodeClient(node *model.Node) (*nodeClient, error) {
	transport, err := nodeTransport(node)
	if err != nil {
		return nil, err
	}
	base := node.Scheme + "://" + net.JoinHostPort(node.Address, strconv.Itoa(node.Port)) + node.BasePath + "apiv2/"
	return &nodeClient{
		node: node,
		client: &http.Client{
			Transport: transport,
			// A redirect is an answer that is not the API: the token header
			// follows it to wherever it names, and a node that answers a wrong
			// base path with a redirect to its login page is a setup error to
			// report, not to follow.
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		base: base,
	}, nil
}

func nodeTransport(node *model.Node) (*http.Transport, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	if !node.AllowPrivate {
		// The address checked is the one the socket is about to connect to,
		// after resolution: a public name that resolves to an inside address
		// is refused just as an inside address written into the node is.
		dialer.Control = func(_, resolved string, _ syscall.RawConn) error {
			addrPort, err := netip.ParseAddrPort(resolved)
			if err != nil {
				return err
			}
			if !util.IsPublicAddr(addrPort.Addr()) {
				return common.NewErrorf("address %s is not public; allow private address to reach it", resolved)
			}
			return nil
		}
	}
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
		MaxIdleConns:          4,
		MaxIdleConnsPerHost:   2,
		IdleConnTimeout:       60 * time.Second,
	}
	if node.Scheme != "https" {
		return transport, nil
	}

	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	switch node.TLSVerification {
	case "", "verify":
	case "skip":
		tlsConfig.InsecureSkipVerify = true
	case "pin":
		pin, err := normalizeCertPin(node.TLSPin)
		if err != nil {
			return nil, err
		}
		tlsConfig.InsecureSkipVerify = true
		tlsConfig.VerifyPeerCertificate = func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			if len(rawCerts) == 0 {
				return common.NewError("the node sent no certificate")
			}
			sum := sha256.Sum256(rawCerts[0])
			if hex.EncodeToString(sum[:]) != pin {
				return common.NewError("the node's certificate does not match its pinned SHA-256")
			}
			return nil
		}
	case "mtls":
		cert, err := tls.X509KeyPair([]byte(node.TLSCert), []byte(node.TLSKey))
		if err != nil {
			return nil, common.NewError("invalid client certificate: ", err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	default:
		return nil, common.NewError("unknown TLS verification: ", node.TLSVerification)
	}
	transport.TLSClientConfig = tlsConfig
	return transport, nil
}

// do sends one request to the node's token API and decodes its answer. The
// answer is the panel's own Msg: a failure is the message the node gave.
func (c *nodeClient) do(ctx context.Context, method string, action string, query url.Values, form url.Values) (*nodeMsg, time.Duration, error) {
	target := c.base + action
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Token", c.node.Token)
	req.Header.Set("Accept", "application/json")
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	start := time.Now()
	resp, err := c.client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return nil, latency, common.NewError("connecting to the node: ", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxNodeResponse+1))
	if err != nil {
		return nil, latency, common.NewError("reading the node's answer: ", err)
	}
	if len(raw) > maxNodeResponse {
		return nil, latency, common.NewError("the node's answer is too large")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, latency, common.NewErrorf("the node answered HTTP %d; check the base path", resp.StatusCode)
	}
	var msg nodeMsg
	if err := json.Unmarshal(raw, &msg); err != nil {
		return nil, latency, common.NewError("the node's answer is not a panel answer; check the base path")
	}
	if !msg.Success {
		if msg.Msg == "" {
			return nil, latency, common.NewError("the node refused the request")
		}
		return nil, latency, common.NewError(msg.Msg)
	}
	return &msg, latency, nil
}

// get reads one object of the node's panel: the same answer its own api/load
// gives for that object.
func (c *nodeClient) get(ctx context.Context, action string, query url.Values) (json.RawMessage, time.Duration, error) {
	msg, latency, err := c.do(ctx, http.MethodGet, action, query, nil)
	if err != nil {
		return nil, latency, err
	}
	return msg.Obj, latency, nil
}

// save posts one change to the node's panel: the same form its own page sends
// to api/save.
func (c *nodeClient) save(ctx context.Context, form url.Values) error {
	_, _, err := c.do(ctx, http.MethodPost, "save", nil, form)
	return err
}

// download reads a raw file from the node's token API: getdb answers with the
// database bytes rather than the panel's JSON envelope. A refusal still comes
// as an envelope, so a JSON answer is read as one.
func (c *nodeClient) download(ctx context.Context, action string, query url.Values) ([]byte, error) {
	target := c.base + action
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Token", c.node.Token)
	req.Header.Set("Accept", "application/octet-stream, application/json")
	httpClient, closeClient := c.longClient(nodeBackupTimeout)
	defer closeClient()
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, common.NewError("connecting to the node: ", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxNodeBackup+1))
	if err != nil {
		return nil, common.NewError("reading the node's answer: ", err)
	}
	if len(raw) > maxNodeBackup {
		return nil, common.NewError("the node's backup is too large")
	}
	isJSON := strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "application/json")
	if resp.StatusCode != http.StatusOK {
		var msg nodeMsg
		if isJSON && json.Unmarshal(raw, &msg) == nil && !msg.Success && msg.Msg != "" {
			return nil, common.NewError(msg.Msg)
		}
		return nil, common.NewErrorf("the node answered HTTP %d; check the base path", resp.StatusCode)
	}
	if isJSON {
		var msg nodeMsg
		if err := json.Unmarshal(raw, &msg); err == nil && !msg.Success {
			if msg.Msg == "" {
				return nil, common.NewError("the node refused the request")
			}
			return nil, common.NewError(msg.Msg)
		}
		return nil, common.NewError("the node did not answer with a backup file")
	}
	return raw, nil
}

// longClient gives one request a header timeout longer than the short list
// requests use: a backup is built and an import runs before the node answers.
func (c *nodeClient) longClient(timeout time.Duration) (*http.Client, func()) {
	transport, ok := c.client.Transport.(*http.Transport)
	if !ok {
		return c.client, func() {}
	}
	clone := transport.Clone()
	clone.ResponseHeaderTimeout = timeout
	return &http.Client{Transport: clone, CheckRedirect: c.client.CheckRedirect}, clone.CloseIdleConnections
}

// restore uploads a prepared database backup to the node's importdb action.
func (c *nodeClient) restore(ctx context.Context, backup []byte) (*nodeMsg, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("db", "node-restore.db")
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(backup); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"importdb", &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Token", c.node.Token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", writer.FormDataContentType())
	httpClient, closeClient := c.longClient(nodeRestoreTimeout)
	defer closeClient()
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, common.NewError("connecting to the node: ", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxNodeResponse+1))
	if err != nil {
		return nil, common.NewError("reading the node's answer: ", err)
	}
	if len(raw) > maxNodeResponse {
		return nil, common.NewError("the node's answer is too large")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, common.NewErrorf("the node answered HTTP %d; check the base path", resp.StatusCode)
	}
	var msg nodeMsg
	if err := json.Unmarshal(raw, &msg); err != nil {
		return nil, common.NewError("the node's answer is not a panel answer; check the base path")
	}
	if !msg.Success {
		if msg.Msg == "" {
			return nil, common.NewError("the node refused the restore")
		}
		return nil, common.NewError(msg.Msg)
	}
	return &msg, nil
}
