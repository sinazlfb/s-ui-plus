package service

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/util/common"

	"gorm.io/gorm"
)

// A node answers a request of its own accord; these are how long the panel
// waits before it gives up on it.
const (
	nodeStatusTimeout  = 8 * time.Second
	nodeListTimeout    = 15 * time.Second
	nodeSaveTimeout    = 60 * time.Second
	nodeBackupTimeout  = 2 * time.Minute
	nodeRestoreTimeout = 2 * time.Minute
)

// nodeRestoreTiming controls how a restore follows the node's restart. Tests
// shorten it.
var nodeRestoreTiming = struct {
	settle time.Duration
	poll   time.Duration
	wait   time.Duration
}{
	settle: 4 * time.Second,
	poll:   time.Second,
	wait:   60 * time.Second,
}

type NodeService struct{}

// GetAll returns the nodes the panel holds, as the Nodes page lists them.
func (s *NodeService) GetAll() (*[]model.Node, error) {
	nodes := []model.Node{}
	if err := database.GetDB().Model(model.Node{}).Order("id").Find(&nodes).Error; err != nil {
		return nil, err
	}
	return &nodes, nil
}

// Get returns one node by id.
func (s *NodeService) Get(id string) (*model.Node, error) {
	nodeId, err := strconv.ParseUint(strings.TrimSpace(id), 10, 64)
	if err != nil || nodeId == 0 {
		return nil, common.NewError("invalid node id")
	}
	var node model.Node
	if err := database.GetDB().Model(model.Node{}).Where("id = ?", nodeId).First(&node).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.NewError("node not found")
		}
		return nil, err
	}
	return &node, nil
}

func (s *NodeService) enabledNodes() ([]model.Node, error) {
	nodes := []model.Node{}
	if err := database.GetDB().Model(model.Node{}).Where("enable = ?", true).Order("id").Find(&nodes).Error; err != nil {
		return nil, err
	}
	return nodes, nil
}

// Save applies one node's change. A new node whose enable is left out is
// enabled: json.Unmarshal cannot tell an absent bool from false, so it is
// read off the raw object.
func (s *NodeService) Save(tx *gorm.DB, act string, data json.RawMessage) error {
	switch act {
	case "new", "edit":
		var node model.Node
		if err := json.Unmarshal(data, &node); err != nil {
			return err
		}
		if act == "new" {
			// "new" always adds a row: Save would write to the row of a
			// non-zero id that came in with the data.
			node.Id = 0
			var raw map[string]json.RawMessage
			if json.Unmarshal(data, &raw) == nil {
				if _, ok := raw["enable"]; !ok {
					node.Enable = true
				}
			}
		}
		if act == "edit" {
			// The row has to be there: tx.Save would insert a deleted node
			// again. The stored token is kept when the edit does not carry
			// one, so a form that never showed it cannot clear it.
			var existing model.Node
			err := tx.Model(model.Node{}).Select("id", "token").Where("id = ?", node.Id).First(&existing).Error
			if err != nil {
				return err
			}
			var raw map[string]json.RawMessage
			if json.Unmarshal(data, &raw) == nil {
				if _, ok := raw["token"]; !ok {
					node.Token = existing.Token
				}
			}
		}
		if err := normalizeNode(&node); err != nil {
			return err
		}
		if err := s.checkName(tx, node.Id, node.Name); err != nil {
			return err
		}
		return tx.Save(&node).Error
	case "del":
		var id uint
		if err := json.Unmarshal(data, &id); err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(model.Node{}).Error
	default:
		return common.NewErrorf("unknown action: %s", act)
	}
}

// checkName refuses a name another node already carries: the name is what the
// Inbounds page labels the node's inbounds with and what the node selector
// offers, so two of them would be two answers to one question.
func (s *NodeService) checkName(tx *gorm.DB, id uint, name string) error {
	query := tx.Model(model.Node{}).Where("name = ?", name)
	if id != 0 {
		query = query.Where("id != ?", id)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return common.NewErrorf("node name %q is already in use", name)
	}
	return nil
}

// normalizeNode cleans the fields of a node and refuses the ones a connection
// could not be made with: an address that is not a host, a base path that is
// not a path, a pin or certificate that cannot be read.
func normalizeNode(node *model.Node) error {
	node.Name = strings.TrimSpace(node.Name)
	if node.Name == "" {
		return common.NewError("node name must not be empty")
	}
	node.Remark = strings.TrimSpace(node.Remark)
	node.Region = strings.ToUpper(strings.TrimSpace(node.Region))
	node.Desc = strings.TrimSpace(node.Desc)

	node.Scheme = strings.ToLower(strings.TrimSpace(node.Scheme))
	if node.Scheme == "" {
		node.Scheme = "https"
	}
	if node.Scheme != "http" && node.Scheme != "https" {
		return common.NewError("node scheme must be http or https")
	}

	node.Address = strings.TrimSpace(node.Address)
	if strings.HasPrefix(node.Address, "[") && strings.HasSuffix(node.Address, "]") {
		node.Address = node.Address[1 : len(node.Address)-1]
	}
	if node.Address == "" || strings.ContainsAny(node.Address, "/\\ \t?#@") {
		return common.NewError("node address must be a host name or an IP address")
	}
	// A colon is an IPv6 address, or a port written into the address field:
	// only the former is an address.
	if strings.Contains(node.Address, ":") {
		if _, err := netip.ParseAddr(node.Address); err != nil {
			return common.NewError("node address must be a host name or an IP address, without a port")
		}
	}

	if node.Port < 1 || node.Port > 65535 {
		return common.NewError("node port must be between 1 and 65535")
	}

	basePath, err := NormalizeBasePath(node.BasePath)
	if err != nil {
		return err
	}
	node.BasePath = basePath

	node.Token = strings.TrimSpace(node.Token)
	if node.Token == "" {
		return common.NewError("node API token must not be empty")
	}
	if strings.ContainsAny(node.Token, "\r\n") {
		return common.NewError("node API token must be a single line")
	}

	if node.Scheme == "http" {
		// Nothing is verified over plain HTTP; the TLS fields go with HTTPS.
		node.TLSVerification, node.TLSPin, node.TLSCert, node.TLSKey = "verify", "", "", ""
		return nil
	}
	node.TLSVerification = strings.ToLower(strings.TrimSpace(node.TLSVerification))
	if node.TLSVerification == "" {
		node.TLSVerification = "verify"
	}
	switch node.TLSVerification {
	case "verify", "skip":
		node.TLSPin, node.TLSCert, node.TLSKey = "", "", ""
	case "pin":
		pin, err := normalizeCertPin(node.TLSPin)
		if err != nil {
			return err
		}
		node.TLSPin, node.TLSCert, node.TLSKey = pin, "", ""
	case "mtls":
		if strings.TrimSpace(node.TLSCert) == "" || strings.TrimSpace(node.TLSKey) == "" {
			return common.NewError("mutual TLS needs a client certificate and key")
		}
		if _, err := tls.X509KeyPair([]byte(node.TLSCert), []byte(node.TLSKey)); err != nil {
			return common.NewError("invalid client certificate: ", err)
		}
		node.TLSPin = ""
	default:
		return common.NewError("unknown TLS verification: ", node.TLSVerification)
	}
	return nil
}

// NormalizeBasePath turns the panel path the operator typed into the one the
// token API sits under: a leading and a trailing slash, so "app", "/app" and
// "/app/" all name the panel at /app/.
func NormalizeBasePath(basePath string) (string, error) {
	basePath = strings.TrimSpace(basePath)
	if strings.ContainsAny(basePath, "?#\\ \t\r\n") {
		return "", common.NewError("node base path must be a path")
	}
	basePath = strings.Trim(basePath, "/")
	if basePath == "" {
		return "/", nil
	}
	return "/" + basePath + "/", nil
}

// normalizeCertPin reads a SHA-256 fingerprint the way it is printed in most
// tools — hex, in any case, with or without colons — and returns it as the
// lowercase hex the comparison uses.
func normalizeCertPin(pin string) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case ':', '-', ' ', '\t':
			return -1
		}
		return r
	}, strings.ToLower(strings.TrimSpace(pin)))
	if len(cleaned) != 64 {
		return "", common.NewError("the certificate pin must be a SHA-256 fingerprint (64 hex digits)")
	}
	if _, err := hex.DecodeString(cleaned); err != nil {
		return "", common.NewError("the certificate pin must be a SHA-256 fingerprint (hex digits)")
	}
	return cleaned, nil
}

// NodeStatus is what the Nodes page shows of one node: whether it answered,
// how long it took, and the figures that answer carried.
type NodeStatus struct {
	OK             bool    `json:"ok"`
	Error          string  `json:"error,omitempty"`
	Latency        uint16  `json:"latency"`
	CPU            float64 `json:"cpu"`
	MemCurrent     uint64  `json:"memCurrent"`
	MemTotal       uint64  `json:"memTotal"`
	NetSent        uint64  `json:"netSent"`
	NetRecv        uint64  `json:"netRecv"`
	SingboxRunning bool    `json:"singboxRunning"`
	SingboxUptime  uint32  `json:"singboxUptime"`
	SingboxVersion string  `json:"singboxVersion"`
	PanelVersion   string  `json:"panelVersion"`
	HostName       string  `json:"hostName"`
}

// statusOf asks one node how it is: the same api/status the node's own home
// page polls, over the token API.
func (s *NodeService) statusOf(node *model.Node) *NodeStatus {
	client, err := newNodeClient(node)
	if err != nil {
		return &NodeStatus{Error: err.Error()}
	}
	ctx, cancel := context.WithTimeout(context.Background(), nodeStatusTimeout)
	defer cancel()
	raw, latency, err := client.get(ctx, "status", url.Values{"r": {"cpu,mem,net,sys,sbd"}})
	if err != nil {
		return &NodeStatus{Error: err.Error()}
	}
	status := &NodeStatus{OK: true}
	if ms := latency.Milliseconds(); ms > 0 {
		if ms > 65535 {
			ms = 65535
		}
		status.Latency = uint16(ms)
	}
	var payload struct {
		CPU float64 `json:"cpu"`
		Mem struct {
			Current uint64 `json:"current"`
			Total   uint64 `json:"total"`
		} `json:"mem"`
		Net struct {
			Sent uint64 `json:"sent"`
			Recv uint64 `json:"recv"`
		} `json:"net"`
		Sbd struct {
			Running bool `json:"running"`
			Stats   struct {
				Uptime uint32 `json:"uptime"`
			} `json:"stats"`
		} `json:"sbd"`
		Sys struct {
			AppVersion  string `json:"appVersion"`
			CoreVersion string `json:"coreVersion"`
			HostName    string `json:"hostName"`
		} `json:"sys"`
	}
	if len(raw) > 0 && json.Unmarshal(raw, &payload) == nil {
		status.CPU = payload.CPU
		status.MemCurrent = payload.Mem.Current
		status.MemTotal = payload.Mem.Total
		status.NetSent = payload.Net.Sent
		status.NetRecv = payload.Net.Recv
		status.SingboxRunning = payload.Sbd.Running
		status.SingboxUptime = payload.Sbd.Stats.Uptime
		status.SingboxVersion = payload.Sys.CoreVersion
		status.PanelVersion = payload.Sys.AppVersion
		status.HostName = payload.Sys.HostName
	}
	return status
}

// Statuses asks every enabled node how it is, all at once, so one that is
// slow or down does not hold up the rest of the page.
func (s *NodeService) Statuses() (map[uint]*NodeStatus, error) {
	nodes, err := s.enabledNodes()
	if err != nil {
		return nil, err
	}
	statuses := make(map[uint]*NodeStatus, len(nodes))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go func(node *model.Node) {
			defer wg.Done()
			status := s.statusOf(node)
			mu.Lock()
			statuses[node.Id] = status
			mu.Unlock()
		}(&nodes[i])
	}
	wg.Wait()
	return statuses, nil
}

// TestNode checks a node the dialog is still editing: the form's values are
// normalized the way saving them would, and the node is asked for its status.
func (s *NodeService) TestNode(node *model.Node) *NodeStatus {
	if err := normalizeNode(node); err != nil {
		return &NodeStatus{Error: err.Error()}
	}
	return s.statusOf(node)
}

// NodeInboundError names a node whose inbounds could not be read.
type NodeInboundError struct {
	NodeId uint   `json:"nodeId"`
	Name   string `json:"name"`
	Error  string `json:"error"`
}

// ListNodeInbounds reads the inbounds of every enabled node, each marked with
// the node it belongs to. A node that cannot be reached is named in the errors
// instead of failing the whole list.
func (s *NodeService) ListNodeInbounds() ([]map[string]interface{}, []NodeInboundError) {
	inbounds := []map[string]interface{}{}
	errs := []NodeInboundError{}
	nodes, err := s.enabledNodes()
	if err != nil {
		return inbounds, append(errs, NodeInboundError{Error: err.Error()})
	}
	type nodeResult struct {
		node     model.Node
		inbounds []map[string]interface{}
		err      error
	}
	results := make([]nodeResult, len(nodes))
	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			node := nodes[i]
			items, err := s.nodeInbounds(&node)
			results[i] = nodeResult{node: node, inbounds: items, err: err}
		}(i)
	}
	wg.Wait()
	for _, r := range results {
		if r.err != nil {
			errs = append(errs, NodeInboundError{NodeId: r.node.Id, Name: r.node.Name, Error: r.err.Error()})
			continue
		}
		inbounds = append(inbounds, r.inbounds...)
	}
	return inbounds, errs
}

// nodeInbounds reads one node's inbounds, with the node they belong to on
// each one.
func (s *NodeService) nodeInbounds(node *model.Node) ([]map[string]interface{}, error) {
	client, err := newNodeClient(node)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), nodeListTimeout)
	defer cancel()
	raw, _, err := client.get(ctx, "inbounds", nil)
	if err != nil {
		return nil, err
	}
	var answer struct {
		Inbounds []map[string]interface{} `json:"inbounds"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		return nil, common.NewError("the node's answer carries no inbounds")
	}
	if answer.Inbounds == nil {
		answer.Inbounds = []map[string]interface{}{}
	}
	for _, inbound := range answer.Inbounds {
		inbound["node_id"] = node.Id
		inbound["node_name"] = node.Name
	}
	return answer.Inbounds, nil
}

// ListNodeClients reads the clients of every enabled node, each marked with
// the node it belongs to. A node that cannot be reached is named in the errors
// instead of failing the whole list.
func (s *NodeService) ListNodeClients() ([]map[string]interface{}, []NodeInboundError) {
	clients := []map[string]interface{}{}
	errs := []NodeInboundError{}
	nodes, err := s.enabledNodes()
	if err != nil {
		return clients, append(errs, NodeInboundError{Error: err.Error()})
	}
	type nodeResult struct {
		node    model.Node
		clients []map[string]interface{}
		err     error
	}
	results := make([]nodeResult, len(nodes))
	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			node := nodes[i]
			items, err := s.nodeClients(&node)
			results[i] = nodeResult{node: node, clients: items, err: err}
		}(i)
	}
	wg.Wait()
	for _, r := range results {
		if r.err != nil {
			errs = append(errs, NodeInboundError{NodeId: r.node.Id, Name: r.node.Name, Error: r.err.Error()})
			continue
		}
		clients = append(clients, r.clients...)
	}
	return clients, errs
}

// nodeClients reads one node's clients, with the node they belong to on each
// one.
func (s *NodeService) nodeClients(node *model.Node) ([]map[string]interface{}, error) {
	client, err := newNodeClient(node)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), nodeListTimeout)
	defer cancel()
	raw, _, err := client.get(ctx, "clients", nil)
	if err != nil {
		return nil, err
	}
	var answer struct {
		Clients []map[string]interface{} `json:"clients"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		return nil, common.NewError("the node's answer carries no clients")
	}
	if answer.Clients == nil {
		answer.Clients = []map[string]interface{}{}
	}
	for _, item := range answer.Clients {
		item["node_id"] = node.Id
		item["node_name"] = node.Name
	}
	return answer.Clients, nil
}

// NodeSubURI reads the subscription base a node hands out, so the links and QR
// codes for a node's clients point at the node's own subscription server
// rather than this panel's.
func (s *NodeService) NodeSubURI(node *model.Node) (string, error) {
	client, err := newNodeClient(node)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), nodeListTimeout)
	defer cancel()
	raw, _, err := client.get(ctx, "load", nil)
	if err != nil {
		return "", err
	}
	var answer struct {
		SubURI string `json:"subURI"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil || answer.SubURI == "" {
		return "", common.NewError("the node's answer carries no subscription URI")
	}
	return answer.SubURI, nil
}

// NodeStats reads one node's traffic history for one resource, the same
// api/stats the node's own chart asks for.
func (s *NodeService) NodeStats(node *model.Node, query url.Values) (json.RawMessage, error) {
	client, err := newNodeClient(node)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), nodeListTimeout)
	defer cancel()
	raw, _, err := client.get(ctx, "stats", query)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// NodeList reads one object of a node's panel, the obj[object] that the node's
// own api/<object> answers with: the inbounds a node holds, its tls templates,
// its clients.
func (s *NodeService) NodeList(node *model.Node, object string, id string) (json.RawMessage, error) {
	client, err := newNodeClient(node)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), nodeListTimeout)
	defer cancel()
	query := url.Values{}
	if id != "" {
		query.Set("id", id)
	}
	raw, _, err := client.get(ctx, object, query)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, common.NewError("the node's answer is not a panel answer")
	}
	value, ok := fields[object]
	if !ok {
		return nil, common.NewError("the node's answer carries no ", object)
	}
	return value, nil
}

// SaveOnNode posts one save to a node's panel: the same form its own page
// sends to api/save. Nothing is stored here — the change is the node's.
func (s *NodeService) SaveOnNode(node *model.Node, object string, action string, data string, initUsers string, configBase string) error {
	client, err := newNodeClient(node)
	if err != nil {
		return err
	}
	form := url.Values{
		"object": {object},
		"action": {action},
		"data":   {data},
	}
	if initUsers != "" {
		form.Set("initUsers", initUsers)
	}
	if configBase != "" {
		form.Set("configBase", configBase)
	}
	ctx, cancel := context.WithTimeout(context.Background(), nodeSaveTimeout)
	defer cancel()
	return client.save(ctx, form)
}

// NodeBackupResult is one node's database backup, or the reason it could not
// be read.
type NodeBackupResult struct {
	NodeId uint
	Name   string
	Data   []byte
	Error  string
}

// NodeBackup downloads one node's database backup through its token API. The
// exclude list is the same one the panel's own backup takes; the node's TLS
// settings and token are the ones stored for it.
func (s *NodeService) NodeBackup(node *model.Node, exclude string) ([]byte, error) {
	client, err := newNodeClient(node)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	if trimmed := strings.TrimSpace(exclude); trimmed != "" {
		query.Set("exclude", trimmed)
	}
	ctx, cancel := context.WithTimeout(context.Background(), nodeBackupTimeout)
	defer cancel()
	data, err := client.download(ctx, "getdb", query)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(data, []byte("SQLite format 3\x00")) {
		return nil, common.NewError("the node did not answer with a database backup")
	}
	return data, nil
}

// NodeBackups downloads the backup of every enabled node. A node that cannot
// be reached is reported in its own entry instead of failing the rest.
func (s *NodeService) NodeBackups(exclude string) ([]NodeBackupResult, error) {
	nodes, err := s.enabledNodes()
	if err != nil {
		return nil, err
	}
	results := make([]NodeBackupResult, len(nodes))
	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			node := nodes[i]
			result := NodeBackupResult{NodeId: node.Id, Name: node.Name}
			data, err := s.NodeBackup(&node, exclude)
			if err != nil {
				result.Error = err.Error()
			} else {
				result.Data = data
			}
			results[i] = result
		}(i)
	}
	wg.Wait()
	return results, nil
}

// NormalizeNode trims and validates a node's connection fields the way saving
// it does, without storing anything.
func (s *NodeService) NormalizeNode(node *model.Node) error {
	return normalizeNode(node)
}

// NodeRestoreResult is what a restore did to the node and its record here.
type NodeRestoreResult struct {
	Node       *model.Node `json:"node"`
	ClearedTls []string    `json:"clearedTls"`
	PanelMoved bool        `json:"panelMoved"`
	Reachable  bool        `json:"reachable"`
	Warning    string      `json:"warning,omitempty"`
}

// RestoreBackup sends a prepared backup to the node's importdb action, saves
// the connection fields the restore was made with (and any panel move the
// node reports), and waits for the node to answer again. The node keeps its
// previous database beside the restored one; the panel's record is updated
// only once the node has accepted the import.
func (s *NodeService) RestoreBackup(node *model.Node, backup []byte) (*NodeRestoreResult, error) {
	client, err := newNodeClient(node)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), nodeRestoreTimeout)
	msg, err := client.restore(ctx, backup)
	cancel()
	if err != nil {
		return nil, err
	}

	var info struct {
		ClearedTls []string `json:"clearedTls"`
		PanelMoved bool     `json:"panelMoved"`
		Panel      *struct {
			Domain string `json:"domain"`
			Port   int    `json:"port"`
			Path   string `json:"path"`
			TLS    bool   `json:"tls"`
		} `json:"panel"`
	}
	if len(msg.Obj) > 0 && string(msg.Obj) != "null" {
		_ = json.Unmarshal(msg.Obj, &info)
	}
	result := &NodeRestoreResult{
		Node:       node,
		ClearedTls: info.ClearedTls,
		PanelMoved: info.PanelMoved,
	}
	if result.ClearedTls == nil {
		result.ClearedTls = []string{}
	}
	if info.Panel != nil && info.PanelMoved {
		if info.Panel.Port >= 1 && info.Panel.Port <= 65535 {
			node.Port = info.Panel.Port
		}
		if basePath, err := NormalizeBasePath(info.Panel.Path); err == nil {
			node.BasePath = basePath
		}
		if info.Panel.TLS {
			node.Scheme = "https"
		} else {
			node.Scheme = "http"
		}
	}
	if err := normalizeNode(node); err != nil {
		return nil, err
	}
	if err := database.GetDB().Save(node).Error; err != nil {
		return nil, common.NewErrorf("saving node: %v", err)
	}
	MarkUpdated()

	if err := s.waitForNodeReady(node); err != nil {
		result.Warning = err.Error()
		result.Reachable = false
	} else {
		result.Reachable = true
	}
	return result, nil
}

// waitForNodeReady gives the node time to receive the SIGHUP an import sends
// and then asks its token API until it answers, so a node that came back on a
// moved port or path is followed.
func (s *NodeService) waitForNodeReady(node *model.Node) error {
	client, err := newNodeClient(node)
	if err != nil {
		return err
	}
	if nodeRestoreTiming.settle > 0 {
		time.Sleep(nodeRestoreTiming.settle)
	}
	deadline := time.Now().Add(nodeRestoreTiming.wait)
	var lastErr error
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_, _, err = client.get(ctx, "status", url.Values{"r": {"sys"}})
		cancel()
		if err == nil {
			return nil
		}
		lastErr = err
		if !time.Now().Before(deadline) {
			if lastErr != nil {
				return common.NewError("the node did not answer after the restore: ", lastErr)
			}
			return common.NewError("the node did not answer after the restore")
		}
		time.Sleep(nodeRestoreTiming.poll)
	}
}
