package backend

import (
	"strings"

	"github.com/twsnmp/twsnmpfk/datastore"
)

// NetJSONGraph represents a standard NetJSON NetworkGraph object.
type NetJSONGraph struct {
	Type     string        `json:"type"`
	Protocol string        `json:"protocol"`
	Version  string        `json:"version,omitempty"`
	Metric   string        `json:"metric,omitempty"`
	Label    string        `json:"label,omitempty"`
	Nodes    []NetJSONNode `json:"nodes"`
	Links    []NetJSONLink `json:"links"`
}

// NetJSONNode represents a node in a NetJSON NetworkGraph.
type NetJSONNode struct {
	ID             string         `json:"id"`
	Label          string         `json:"label,omitempty"`
	LocalAddresses []string       `json:"local_addresses,omitempty"`
	Properties     map[string]any `json:"properties,omitempty"`
}

// NetJSONLink represents a link in a NetJSON NetworkGraph.
type NetJSONLink struct {
	Source     string         `json:"source"`
	Target     string         `json:"target"`
	Cost       float64        `json:"cost,omitempty"`
	Properties map[string]any `json:"properties,omitempty"`
}

// BuildNetJSON converts the current TWSNMP FK topology into a NetJSON NetworkGraph.
func BuildNetJSON(mapName string, includeMetrics bool) *NetJSONGraph {
	if mapName == "" {
		mapName = "TWSNMP FK"
	}

	pollingByID := make(map[string]*datastore.PollingEnt)
	if includeMetrics {
		datastore.ForEachPollings(func(p *datastore.PollingEnt) bool {
			if p != nil {
				pollingByID[p.ID] = p
			}
			return true
		})
	}

	graph := &NetJSONGraph{
		Type:     "NetworkGraph",
		Protocol: "twsnmpfk",
		Version:  "1.0",
		Metric:   "state",
		Label:    mapName,
		Nodes:    []NetJSONNode{},
		Links:    []NetJSONLink{},
	}

	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		if n == nil {
			return true
		}
		props := map[string]any{
			"kind":  "node",
			"ip":    n.IP,
			"mac":   n.MAC,
			"state": n.State,
			"icon":  n.Icon,
			"x":     n.X,
			"y":     n.Y,
		}
		if n.Vendor != "" {
			props["vendor"] = n.Vendor
		}
		if n.Descr != "" {
			props["descr"] = n.Descr
		}
		if n.Loc != "" {
			props["loc"] = n.Loc
		}
		if n.Role != "" {
			props["role"] = n.Role
		}
		if n.SerialNumber != "" {
			props["serial"] = n.SerialNumber
		}
		if n.VLAN > 0 {
			props["vlan"] = n.VLAN
		}
		var addrs []string
		if n.IP != "" {
			addrs = append(addrs, n.IP)
		}
		for _, aip := range n.AltIPs {
			if aip != "" && aip != n.IP {
				addrs = append(addrs, aip)
			}
		}
		graph.Nodes = append(graph.Nodes, NetJSONNode{
			ID:             n.ID,
			Label:          n.Name,
			LocalAddresses: addrs,
			Properties:     props,
		})
		return true
	})

	datastore.ForEachNetworks(func(nw *datastore.NetworkEnt) bool {
		if nw == nil {
			return true
		}
		props := map[string]any{
			"kind":      "network",
			"ip":        nw.IP,
			"unmanaged": nw.Unmanaged,
			"ports":     len(nw.Ports),
			"x":         nw.X,
			"y":         nw.Y,
		}
		if nw.Descr != "" {
			props["descr"] = nw.Descr
		}
		if nw.Role != "" {
			props["role"] = nw.Role
		}
		if nw.IsSTPRoot {
			props["stp_root"] = true
		}
		if nw.SerialNumber != "" {
			props["serial"] = nw.SerialNumber
		}
		var addrs []string
		if nw.IP != "" {
			addrs = append(addrs, nw.IP)
		}
		for _, aip := range nw.AltIPs {
			if aip != "" && aip != nw.IP {
				addrs = append(addrs, aip)
			}
		}
		graph.Nodes = append(graph.Nodes, NetJSONNode{
			ID:             "NET:" + nw.ID,
			Label:          nw.Name,
			LocalAddresses: addrs,
			Properties:     props,
		})
		return true
	})

	datastore.ForEachLines(func(l *datastore.LineEnt) bool {
		if l == nil || l.NodeID1 == "" || l.NodeID2 == "" || datastore.IsRejectedLine(l) {
			return true
		}
		props := map[string]any{
			"id":    l.ID,
			"state": l.State,
			"width": l.Width,
		}
		if l.Auto {
			props["auto"] = true
		}
		if l.Status != "" {
			props["status"] = l.Status
		}
		if l.Score > 0 {
			props["confidence"] = l.Score
		}
		if l.Layer != "" {
			props["layer"] = l.Layer
		}
		if len(l.Evidences) > 0 {
			props["evidences"] = l.Evidences
		}
		if infoStr := datastore.FormatLineDisplayInfo(l); infoStr != "" {
			props["info"] = infoStr
		}
		if l.Port != "" {
			props["port"] = l.Port
		}
		cost := netjsonStateToCost(l.State)
		if includeMetrics {
			metrics := make(map[string]any)
			for _, pid := range []string{l.PollingID1, l.PollingID2, l.PollingID} {
				if pid == "" {
					continue
				}
				if p, ok := pollingByID[pid]; ok && p.Result != nil {
					metrics[pid] = p.Result
				}
			}
			if len(metrics) > 0 {
				props["metrics"] = metrics
			}
		}
		graph.Links = append(graph.Links, NetJSONLink{
			Source:     l.NodeID1,
			Target:     l.NodeID2,
			Cost:       cost,
			Properties: props,
		})
		return true
	})

	return graph
}

func netjsonStateToCost(state string) float64 {
	switch strings.ToLower(state) {
	case "high":
		return 100.0
	case "low":
		return 50.0
	case "warn":
		return 20.0
	case "unknown":
		return 10.0
	default:
		return 1.0
	}
}
