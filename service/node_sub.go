package service

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/util/common"
)

// nodeSubscriptionTimeout bounds how long one node may take to hand over a
// user's links: a subscription request waits on it.
const nodeSubscriptionTimeout = 8 * time.Second

// NodeClientLink is one link a node holds for a user, as the node stores it.
type NodeClientLink struct {
	Type   string `json:"type"`
	Remark string `json:"remark"`
	Uri    string `json:"uri"`
}

// NodeSubscription is what one node holds for a user: the node's client with
// its links narrowed to the inbounds the node has enabled, the way the node's
// own subscription serves them.
type NodeSubscription struct {
	Node   model.Node
	Client model.Client
}

// ClientSubscriptions reads, from every enabled node, the client of the user
// with this name: only enabled clients count, and the links of the node's
// disabled inbounds are dropped. A node that cannot be reached or does not
// have the user is left out, so one unreachable node never empties the
// subscription the others back.
func (s *NodeService) ClientSubscriptions(name string) []NodeSubscription {
	subs := []NodeSubscription{}
	nodes, err := s.enabledNodes()
	if err != nil {
		return subs
	}
	results := make([]*NodeSubscription, len(nodes))
	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sub, err := s.nodeClientSubscription(&nodes[i], name)
			if err != nil || sub == nil {
				return
			}
			results[i] = sub
		}(i)
	}
	wg.Wait()
	for _, r := range results {
		if r != nil {
			subs = append(subs, *r)
		}
	}
	return subs
}

// nodeClientSubscription reads one node's side of a user's subscription. A nil
// subscription without an error means the node does not have the user.
func (s *NodeService) nodeClientSubscription(node *model.Node, name string) (*NodeSubscription, error) {
	client, err := newNodeClient(node)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), nodeSubscriptionTimeout)
	defer cancel()

	// The client list carries the name and enable flag; the client itself
	// carries the links and is read by the id the list gave.
	raw, _, err := client.get(ctx, "clients", nil)
	if err != nil {
		return nil, err
	}
	var list struct {
		Clients []struct {
			Id     uint   `json:"id"`
			Enable bool   `json:"enable"`
			Name   string `json:"name"`
		} `json:"clients"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, common.NewError("the node's answer carries no clients")
	}
	var id uint
	for _, c := range list.Clients {
		if c.Name == name && c.Enable {
			id = c.Id
			break
		}
	}
	if id == 0 {
		return nil, nil
	}

	query := url.Values{}
	query.Set("id", strconv.FormatUint(uint64(id), 10))
	raw, _, err = client.get(ctx, "clients", query)
	if err != nil {
		return nil, err
	}
	var full struct {
		Clients []model.Client `json:"clients"`
	}
	if err := json.Unmarshal(raw, &full); err != nil || len(full.Clients) == 0 {
		return nil, common.NewError("the node's answer carries no client")
	}
	row := full.Clients[0]
	if !row.Enable {
		return nil, nil
	}

	// Disabled inbounds do not listen, so their links must not be served: the
	// node's own subscription drops them the same way.
	if raw, _, err := client.get(ctx, "inbounds", nil); err == nil {
		var inbounds struct {
			Inbounds []struct {
				Enable bool   `json:"enable"`
				Tag    string `json:"tag"`
			} `json:"inbounds"`
		}
		if json.Unmarshal(raw, &inbounds) == nil {
			disabled := map[string]bool{}
			for _, in := range inbounds.Inbounds {
				if !in.Enable {
					disabled[in.Tag] = true
				}
			}
			if len(disabled) > 0 {
				var links []NodeClientLink
				if json.Unmarshal(row.Links, &links) == nil {
					kept := links[:0]
					for _, l := range links {
						if l.Type == "local" && disabled[l.Remark] {
							continue
						}
						kept = append(kept, l)
					}
					if encoded, err := json.Marshal(kept); err == nil {
						row.Links = encoded
					}
				}
			}
		}
	}
	return &NodeSubscription{Node: *node, Client: row}, nil
}
