package backend

import (
	"encoding/binary"
	"fmt"
	"net"
	"sort"
	"strings"
	"unicode"

	"github.com/twsnmp/twsnmpfk/datastore"
)

// NwdiagOptions configures how the nwdiag subnet model is constructed.
type NwdiagOptions struct {
	PrefixLen          int  `json:"PrefixLen"`          // 24 (default) or 16
	GroupByVLAN        bool `json:"GroupByVLAN"`        // Separate subnets by VLAN when VLAN > 0
	IncludeARP         bool `json:"IncludeARP"`         // Include unmanaged ARP hosts
	IncludeLineBridges bool `json:"IncludeLineBridges"` // Infer bridges from L2/L3 lines
	CollapseLeafRanges bool `json:"CollapseLeafRanges"` // Group excess leaf/client/ARP hosts into ranges
	CollapseThreshold  int  `json:"CollapseThreshold"`  // Min leaf hosts in a subnet before collapsing (default 5)
	ShortIP            bool `json:"ShortIP"`            // Prefer short host suffix (.11) in display labels
}

// NwdiagNode holds metadata for a unique device in the diagram.
type NwdiagNode struct {
	ID        string   `json:"ID"`
	PlantID   string   `json:"PlantID"`
	Name      string   `json:"Name"`
	Kind      string   `json:"Kind"` // "node" | "network" | "arp"
	Role      string   `json:"Role"`
	State     string   `json:"State"`
	PrimaryIP string   `json:"PrimaryIP"`
	MAC       string   `json:"MAC"`
	Vendor    string   `json:"Vendor"`
	VLAN      int      `json:"VLAN"`
	Descr     string   `json:"Descr"`
	SubnetIDs []string `json:"SubnetIDs"`
	IsBridge  bool     `json:"IsBridge"`
}

// NwdiagMember represents a node's attachment to a specific subnet bus.
type NwdiagMember struct {
	NodeID   string `json:"NodeID"`
	PlantID  string `json:"PlantID"`
	Name     string `json:"Name"`
	IP       string `json:"IP"`
	ShortIP  string `json:"ShortIP"`
	Inferred bool   `json:"Inferred"`
	IsBridge bool   `json:"IsBridge"`
	Role     string `json:"Role"`
	State    string `json:"State"`
	Kind     string `json:"Kind"`
}

// NwdiagCollapsedGroup represents a summarized range of leaf/client/ARP hosts.
type NwdiagCollapsedGroup struct {
	ID           string   `json:"ID"`
	PlantID      string   `json:"PlantID"`
	Label        string   `json:"Label"`
	AddressRange string   `json:"AddressRange"`
	Count        int      `json:"Count"`
	IPs          []string `json:"IPs"`
	Kind         string   `json:"Kind"` // "client" | "arp" | "leaf"
}

// NwdiagSubnet represents a horizontal subnet bus in nwdiag.
type NwdiagSubnet struct {
	ID          string                 `json:"ID"`
	PlantID     string                 `json:"PlantID"`
	Name        string                 `json:"Name"`
	CIDR        string                 `json:"CIDR"`
	VLAN        int                    `json:"VLAN"`
	Color       string                 `json:"Color"`
	BorderColor string                 `json:"BorderColor"`
	Hidden      bool                   `json:"Hidden"`
	Members     []NwdiagMember         `json:"Members"`
	Collapsed   []NwdiagCollapsedGroup `json:"Collapsed"`
}

// NwdiagModel is the complete diagram payload returned to the frontend and used for PlantUML export.
type NwdiagModel struct {
	Title        string                `json:"Title"`
	Subnets      []NwdiagSubnet        `json:"Subnets"`
	Nodes        map[string]NwdiagNode `json:"Nodes"`
	PlantUML     string                `json:"PlantUML"`
	TotalNodes   int                   `json:"TotalNodes"`
	TotalSubnets int                   `json:"TotalSubnets"`
	TotalBridges int                   `json:"TotalBridges"`
}

type nwdiagColorPair struct {
	fill   string
	border string
}

var nwdiagPalette = []nwdiagColorPair{
	{fill: "#dbeafe", border: "#2563eb"}, // Blue (DMZ / Edge)
	{fill: "#ccfbf1", border: "#0d9488"}, // Teal (Server / App)
	{fill: "#e2e8f0", border: "#475569"}, // Slate (Office / Access)
	{fill: "#fef3c7", border: "#d97706"}, // Amber (Mgmt / IoT)
	{fill: "#ede9fe", border: "#7c3aed"}, // Violet (Storage / DMZ2)
	{fill: "#fce7f3", border: "#db2777"}, // Pink (Guest / Voice)
	{fill: "#dcfce7", border: "#16a34a"}, // Green (Lab / Dev)
	{fill: "#ffedd5", border: "#ea580c"}, // Orange (WAN / Transit)
}

// DefaultNwdiagOptions returns sensible default options for BuildNwdiagModel.
func DefaultNwdiagOptions() NwdiagOptions {
	return NwdiagOptions{
		PrefixLen:          24,
		GroupByVLAN:        false,
		IncludeARP:         false,
		IncludeLineBridges: true,
		CollapseLeafRanges: true,
		CollapseThreshold:  5,
		ShortIP:            true,
	}
}

func normalizeNwdiagOptions(opts NwdiagOptions) NwdiagOptions {
	if opts.PrefixLen != 16 && opts.PrefixLen != 24 {
		opts.PrefixLen = 24
	}
	if opts.CollapseThreshold <= 0 {
		opts.CollapseThreshold = 5
	}
	return opts
}

func ipv4ToSubnetCIDR(ipStr string, prefixLen int) (string, net.IP, bool) {
	ip := net.ParseIP(strings.TrimSpace(ipStr))
	if ip == nil {
		return "", nil, false
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return "", nil, false
	}
	mask := net.CIDRMask(prefixLen, 32)
	masked := ip4.Mask(mask)
	return fmt.Sprintf("%s/%d", masked.String(), prefixLen), ip4, true
}

func formatShortIP(ip4 net.IP, prefixLen int) string {
	if ip4 == nil {
		return ""
	}
	if prefixLen == 16 {
		return fmt.Sprintf(".%d.%d", ip4[2], ip4[3])
	}
	return fmt.Sprintf(".%d", ip4[3])
}

func ipv4Uint32(ipStr string) uint32 {
	ip := net.ParseIP(strings.TrimSpace(ipStr))
	if ip == nil {
		return 0
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return 0
	}
	return binary.BigEndian.Uint32(ip4)
}

func sanitizePlantID(raw, fallback string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = fallback
	}
	var b strings.Builder
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		} else if r == '-' || r == '.' || r == '/' || unicode.IsSpace(r) {
			b.WriteRune('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	// Collapse consecutive underscores
	for strings.Contains(out, "__") {
		out = strings.ReplaceAll(out, "__", "_")
	}
	if out == "" {
		out = fallback
	}
	if out[0] >= '0' && out[0] <= '9' {
		out = "n_" + out
	}
	return out
}

func escapePlantString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "'")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", "")
	return s
}

func isInfraRole(role, kind string) bool {
	if kind == "network" {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "gateway", "router", "switch", "firewall", "l3_switch":
		return true
	}
	return false
}

func isLeafCollapsibleRole(role, kind string) bool {
	if kind == "arp" {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "client", "iot":
		return true
	}
	return false
}

type nwdiagRawAttach struct {
	nodeID   string
	ip       string
	shortIP  string
	inferred bool
}

type nwdiagSubnetAcc struct {
	id          string
	cidr        string
	vlan        int
	vlanCounts  map[int]int
	attachments map[string]nwdiagRawAttach // keyed by nodeID
}

// BuildNwdiagModel constructs a subnet-based nwdiag model from the current datastore.
func BuildNwdiagModel(opts NwdiagOptions) *NwdiagModel {
	opts = normalizeNwdiagOptions(opts)

	title := datastore.MapConf.MapName
	if strings.TrimSpace(title) == "" {
		title = "TWSNMP FK"
	}

	model := &NwdiagModel{
		Title:   title,
		Subnets: []NwdiagSubnet{},
		Nodes:   map[string]NwdiagNode{},
	}

	usedPlantNodeIDs := map[string]int{}
	allocPlantNodeID := func(name, fallback string) string {
		base := sanitizePlantID(name, fallback)
		if count, exists := usedPlantNodeIDs[base]; !exists {
			usedPlantNodeIDs[base] = 1
			return base
		} else {
			usedPlantNodeIDs[base] = count + 1
			return fmt.Sprintf("%s_%d", base, count+1)
		}
	}

	subnetMap := map[string]*nwdiagSubnetAcc{}
	getOrCreateSubnet := func(cidr string, vlan int) *nwdiagSubnetAcc {
		key := cidr
		if opts.GroupByVLAN && vlan > 0 {
			key = fmt.Sprintf("VLAN%d_%s", vlan, cidr)
		}
		if s, ok := subnetMap[key]; ok {
			if vlan > 0 {
				s.vlanCounts[vlan]++
			}
			return s
		}
		s := &nwdiagSubnetAcc{
			id:          key,
			cidr:        cidr,
			vlan:        0,
			vlanCounts:  map[int]int{},
			attachments: map[string]nwdiagRawAttach{},
		}
		if opts.GroupByVLAN && vlan > 0 {
			s.vlan = vlan
		}
		if vlan > 0 {
			s.vlanCounts[vlan]++
		}
		subnetMap[key] = s
		return s
	}

	knownIPs := map[string]bool{}
	ipToNodeID := map[string]string{}
	aliasToNodeID := map[string]string{} // maps "NET:<id>" -> canonical nodeID when merged
	nodeSubnets := map[string]map[string]bool{} // nodeID -> set of subnetIDs

	registerAttachment := func(nodeID, ipStr string, vlan int) {
		cidr, ip4, ok := ipv4ToSubnetCIDR(ipStr, opts.PrefixLen)
		if !ok {
			return
		}
		knownIPs[ip4.String()] = true
		if _, exists := ipToNodeID[ip4.String()]; !exists {
			ipToNodeID[ip4.String()] = nodeID
		}
		sub := getOrCreateSubnet(cidr, vlan)
		if _, exists := sub.attachments[nodeID]; !exists {
			sub.attachments[nodeID] = nwdiagRawAttach{
				nodeID:  nodeID,
				ip:      ip4.String(),
				shortIP: formatShortIP(ip4, opts.PrefixLen),
			}
		}
		if nodeSubnets[nodeID] == nil {
			nodeSubnets[nodeID] = map[string]bool{}
		}
		nodeSubnets[nodeID][sub.id] = true
	}

	// Collect Nodes deterministically (sorted by ID)
	var rawNodes []*datastore.NodeEnt
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		if n != nil {
			rawNodes = append(rawNodes, n)
		}
		return true
	})
	sort.Slice(rawNodes, func(i, j int) bool {
		if rawNodes[i].IP != rawNodes[j].IP {
			return ipv4Uint32(rawNodes[i].IP) < ipv4Uint32(rawNodes[j].IP)
		}
		return rawNodes[i].ID < rawNodes[j].ID
	})

	for _, n := range rawNodes {
		var ips []string
		if strings.TrimSpace(n.IP) != "" {
			ips = append(ips, strings.TrimSpace(n.IP))
		}
		for _, aip := range n.AltIPs {
			aip = strings.TrimSpace(aip)
			if aip != "" && aip != n.IP {
				ips = append(ips, aip)
			}
		}
		if len(ips) == 0 {
			continue
		}
		hasValidV4 := false
		for _, ip := range ips {
			if _, _, ok := ipv4ToSubnetCIDR(ip, opts.PrefixLen); ok {
				hasValidV4 = true
				break
			}
		}
		if !hasValidV4 {
			continue
		}
		displayName := strings.TrimSpace(n.Name)
		if displayName == "" {
			displayName = ips[0]
		}
		pid := allocPlantNodeID(displayName, "node")
		model.Nodes[n.ID] = NwdiagNode{
			ID:        n.ID,
			PlantID:   pid,
			Name:      displayName,
			Kind:      "node",
			Role:      n.Role,
			State:     n.State,
			PrimaryIP: ips[0],
			MAC:       n.MAC,
			Vendor:    n.Vendor,
			VLAN:      n.VLAN,
			Descr:     n.Descr,
		}
		for _, ip := range ips {
			registerAttachment(n.ID, ip, n.VLAN)
		}
	}

	// Collect Networks (switches / managed devices)
	var rawNets []*datastore.NetworkEnt
	datastore.ForEachNetworks(func(nw *datastore.NetworkEnt) bool {
		if nw != nil {
			rawNets = append(rawNets, nw)
		}
		return true
	})
	sort.Slice(rawNets, func(i, j int) bool {
		if rawNets[i].IP != rawNets[j].IP {
			return ipv4Uint32(rawNets[i].IP) < ipv4Uint32(rawNets[j].IP)
		}
		return rawNets[i].ID < rawNets[j].ID
	})

	for _, nw := range rawNets {
		var ips []string
		if strings.TrimSpace(nw.IP) != "" {
			ips = append(ips, strings.TrimSpace(nw.IP))
		}
		for _, aip := range nw.AltIPs {
			aip = strings.TrimSpace(aip)
			if aip != "" && aip != nw.IP {
				ips = append(ips, aip)
			}
		}
		if len(ips) == 0 {
			continue
		}
		hasValidV4 := false
		for _, ip := range ips {
			if _, _, ok := ipv4ToSubnetCIDR(ip, opts.PrefixLen); ok {
				hasValidV4 = true
				break
			}
		}
		if !hasValidV4 {
			continue
		}
		netNodeID := "NET:" + nw.ID

		// Check if this NetworkEnt represents the same physical device as an existing NodeEnt (shared IPv4)
		mergedNodeID := ""
		for _, ip := range ips {
			if _, ip4, ok := ipv4ToSubnetCIDR(ip, opts.PrefixLen); ok {
				if existingID, exists := ipToNodeID[ip4.String()]; exists {
					mergedNodeID = existingID
					break
				}
			}
		}
		if mergedNodeID != "" {
			aliasToNodeID[netNodeID] = mergedNodeID
			existing := model.Nodes[mergedNodeID]
			if existing.Role == "" {
				if nw.Role != "" {
					existing.Role = nw.Role
				} else {
					existing.Role = "switch"
				}
			}
			if existing.VLAN == 0 && nw.VLAN > 0 {
				existing.VLAN = nw.VLAN
			}
			if existing.Descr == "" && nw.Descr != "" {
				existing.Descr = nw.Descr
			}
			model.Nodes[mergedNodeID] = existing
			for _, ip := range ips {
				registerAttachment(mergedNodeID, ip, existing.VLAN)
			}
			continue
		}

		displayName := strings.TrimSpace(nw.Name)
		if displayName == "" {
			displayName = ips[0]
		}
		role := nw.Role
		if role == "" {
			role = "switch"
		}
		state := "normal"
		if nw.Error != "" {
			state = "high"
		}
		pid := allocPlantNodeID(displayName, "net")
		model.Nodes[netNodeID] = NwdiagNode{
			ID:        netNodeID,
			PlantID:   pid,
			Name:      displayName,
			Kind:      "network",
			Role:      role,
			State:     state,
			PrimaryIP: ips[0],
			VLAN:      nw.VLAN,
			Descr:     nw.Descr,
		}
		for _, ip := range ips {
			registerAttachment(netNodeID, ip, nw.VLAN)
		}
	}

	// Optionally include unmanaged ARP hosts
	if opts.IncludeARP {
		var rawArps []*datastore.ArpEnt
		datastore.ForEachArp(func(e *datastore.ArpEnt) bool {
			if e != nil && strings.TrimSpace(e.IP) != "" {
				rawArps = append(rawArps, e)
			}
			return true
		})
		sort.Slice(rawArps, func(i, j int) bool {
			return ipv4Uint32(rawArps[i].IP) < ipv4Uint32(rawArps[j].IP)
		})
		for _, e := range rawArps {
			ipStr := strings.TrimSpace(e.IP)
			_, ip4, ok := ipv4ToSubnetCIDR(ipStr, opts.PrefixLen)
			if !ok {
				continue
			}
			if knownIPs[ip4.String()] {
				continue
			}
			arpID := "ARP:" + ip4.String()
			name := ip4.String()
			if e.Vendor != "" && e.Vendor != "Unknown" {
				name = fmt.Sprintf("%s (%s)", formatShortIP(ip4, opts.PrefixLen), e.Vendor)
			}
			pid := allocPlantNodeID("arp_"+ip4.String(), "arp")
			model.Nodes[arpID] = NwdiagNode{
				ID:        arpID,
				PlantID:   pid,
				Name:      name,
				Kind:      "arp",
				Role:      "client",
				State:     "unknown",
				PrimaryIP: ip4.String(),
				MAC:       e.MAC,
				Vendor:    e.Vendor,
			}
			registerAttachment(arpID, ip4.String(), 0)
		}
	}

	// Optionally infer cross-subnet bridges from L2/L3 lines
	if opts.IncludeLineBridges {
		var rawLines []*datastore.LineEnt
		datastore.ForEachLines(func(l *datastore.LineEnt) bool {
			if l != nil && !datastore.IsRejectedLine(l) {
				rawLines = append(rawLines, l)
			}
			return true
		})
		sort.Slice(rawLines, func(i, j int) bool {
			return rawLines[i].ID < rawLines[j].ID
		})
		for _, l := range rawLines {
			id1 := l.NodeID1
			if canonical, ok := aliasToNodeID[id1]; ok {
				id1 = canonical
			}
			id2 := l.NodeID2
			if canonical, ok := aliasToNodeID[id2]; ok {
				id2 = canonical
			}
			if id1 == id2 {
				continue
			}
			n1, ok1 := model.Nodes[id1]
			n2, ok2 := model.Nodes[id2]
			if !ok1 || !ok2 {
				continue
			}
			subs1 := nodeSubnets[n1.ID]
			subs2 := nodeSubnets[n2.ID]
			if len(subs1) == 0 || len(subs2) == 0 {
				continue
			}
			// Check if they already share a subnet
			shared := false
			for s := range subs1 {
				if subs2[s] {
					shared = true
					break
				}
			}
			if shared {
				continue
			}
			// Promote infra node (gateway/router/switch/network) to bridge across to the peer's subnet
			var bridgeNodeID string
			var targetSubs map[string]bool
			infra1 := isInfraRole(n1.Role, n1.Kind)
			infra2 := isInfraRole(n2.Role, n2.Kind)
			if infra1 && !infra2 {
				bridgeNodeID = n1.ID
				targetSubs = subs2
			} else if infra2 && !infra1 {
				bridgeNodeID = n2.ID
				targetSubs = subs1
			} else if infra1 && infra2 {
				// Pick the higher-priority infra role (gateway > router > switch)
				if rolePriority(n1.Role) >= rolePriority(n2.Role) {
					bridgeNodeID = n1.ID
					targetSubs = subs2
				} else {
					bridgeNodeID = n2.ID
					targetSubs = subs1
				}
			} else {
				continue
			}
			for targetSubID := range targetSubs {
				sub := subnetMap[targetSubID]
				if sub == nil {
					continue
				}
				if _, exists := sub.attachments[bridgeNodeID]; !exists {
					sub.attachments[bridgeNodeID] = nwdiagRawAttach{
						nodeID:   bridgeNodeID,
						ip:       "",
						shortIP:  "link",
						inferred: true,
					}
					nodeSubnets[bridgeNodeID][targetSubID] = true
				}
			}
		}
	}

	// Update node bridge flags and subnet lists
	bridgeCount := 0
	for id, n := range model.Nodes {
		subs := make([]string, 0, len(nodeSubnets[id]))
		for sid := range nodeSubnets[id] {
			subs = append(subs, sid)
		}
		sort.Strings(subs)
		n.SubnetIDs = subs
		n.IsBridge = len(subs) > 1
		if n.IsBridge {
			bridgeCount++
		}
		model.Nodes[id] = n
	}

	// Order subnets via BFS from the highest-priority subnet (gateway/router/most bridges)
	orderedSubnets := orderNwdiagSubnets(subnetMap, model.Nodes, nodeSubnets)

	usedPlantSubnetIDs := map[string]int{}
	allocPlantSubnetID := func(name, fallback string) string {
		base := sanitizePlantID(name, fallback)
		if count, exists := usedPlantSubnetIDs[base]; !exists {
			usedPlantSubnetIDs[base] = 1
			return base
		} else {
			usedPlantSubnetIDs[base] = count + 1
			return fmt.Sprintf("%s_%d", base, count+1)
		}
	}

	for idx, acc := range orderedSubnets {
		// Determine dominant VLAN if not already set
		vlan := acc.vlan
		if vlan == 0 && len(acc.vlanCounts) > 0 {
			bestVLAN, bestCnt := 0, 0
			for v, c := range acc.vlanCounts {
				if c > bestCnt || (c == bestCnt && v < bestVLAN) {
					bestVLAN, bestCnt = v, c
				}
			}
			vlan = bestVLAN
		}

		subName := buildDefaultSubnetName(acc.cidr, vlan)
		plantSubID := allocPlantSubnetID(subName, fmt.Sprintf("net_%d", idx+1))
		palette := nwdiagPalette[idx%len(nwdiagPalette)]

		// Separate regular members vs collapsible leaf/client/ARP hosts
		var regularMembers []NwdiagMember
		var collapsibleMembers []NwdiagMember

		for _, att := range acc.attachments {
			node := model.Nodes[att.nodeID]
			m := NwdiagMember{
				NodeID:   node.ID,
				PlantID:  node.PlantID,
				Name:     node.Name,
				IP:       att.ip,
				ShortIP:  att.shortIP,
				Inferred: att.inferred,
				IsBridge: node.IsBridge,
				Role:     node.Role,
				State:    node.State,
				Kind:     node.Kind,
			}
			if opts.CollapseLeafRanges && !node.IsBridge && isLeafCollapsibleRole(node.Role, node.Kind) && att.ip != "" {
				collapsibleMembers = append(collapsibleMembers, m)
			} else {
				regularMembers = append(regularMembers, m)
			}
		}

		var collapsed []NwdiagCollapsedGroup
		if opts.CollapseLeafRanges && len(collapsibleMembers) >= opts.CollapseThreshold {
			collapsed = buildCollapsedGroups(collapsibleMembers, plantSubID, opts.PrefixLen)
		} else {
			regularMembers = append(regularMembers, collapsibleMembers...)
		}

		// Sort members: bridges first (leftmost), then by IPv4 address ascending
		sort.Slice(regularMembers, func(i, j int) bool {
			if regularMembers[i].IsBridge != regularMembers[j].IsBridge {
				return regularMembers[i].IsBridge
			}
			ipI := ipv4Uint32(regularMembers[i].IP)
			ipJ := ipv4Uint32(regularMembers[j].IP)
			if ipI != ipJ {
				return ipI < ipJ
			}
			return regularMembers[i].Name < regularMembers[j].Name
		})

		model.Subnets = append(model.Subnets, NwdiagSubnet{
			ID:          acc.id,
			PlantID:     plantSubID,
			Name:        subName,
			CIDR:        acc.cidr,
			VLAN:        vlan,
			Color:       palette.fill,
			BorderColor: palette.border,
			Members:     regularMembers,
			Collapsed:   collapsed,
		})
	}

	model.TotalNodes = len(model.Nodes)
	model.TotalSubnets = len(model.Subnets)
	model.TotalBridges = bridgeCount
	model.PlantUML = RenderNwdiagPlantUML(model)
	return model
}

func rolePriority(role string) int {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "gateway", "firewall":
		return 4
	case "router":
		return 3
	case "switch", "l3_switch":
		return 2
	case "server":
		return 1
	default:
		return 0
	}
}

func buildDefaultSubnetName(cidr string, vlan int) string {
	if vlan > 0 {
		return fmt.Sprintf("VLAN%d", vlan)
	}
	base := strings.Split(cidr, "/")[0]
	return "Subnet_" + strings.ReplaceAll(base, ".", "_")
}

func orderNwdiagSubnets(
	subnetMap map[string]*nwdiagSubnetAcc,
	nodes map[string]NwdiagNode,
	nodeSubnets map[string]map[string]bool,
) []*nwdiagSubnetAcc {
	if len(subnetMap) == 0 {
		return nil
	}

	// Build subnet adjacency via bridging nodes
	adj := map[string]map[string]int{}
	score := map[string]int{}
	for sid, acc := range subnetMap {
		adj[sid] = map[string]int{}
		sc := 0
		for nid := range acc.attachments {
			n := nodes[nid]
			sc += rolePriority(n.Role) * 10
			if n.IsBridge {
				sc += 5
			}
		}
		score[sid] = sc
	}
	for _, subs := range nodeSubnets {
		if len(subs) < 2 {
			continue
		}
		list := make([]string, 0, len(subs))
		for s := range subs {
			list = append(list, s)
		}
		for i := 0; i < len(list); i++ {
			for j := i + 1; j < len(list); j++ {
				adj[list[i]][list[j]]++
				adj[list[j]][list[i]]++
			}
		}
	}

	allIDs := make([]string, 0, len(subnetMap))
	for sid := range subnetMap {
		allIDs = append(allIDs, sid)
	}
	sort.Slice(allIDs, func(i, j int) bool {
		if score[allIDs[i]] != score[allIDs[j]] {
			return score[allIDs[i]] > score[allIDs[j]]
		}
		return allIDs[i] < allIDs[j]
	})

	visited := map[string]bool{}
	result := make([]*nwdiagSubnetAcc, 0, len(allIDs))

	for _, start := range allIDs {
		if visited[start] {
			continue
		}
		queue := []string{start}
		visited[start] = true
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			result = append(result, subnetMap[cur])

			neighbors := make([]string, 0, len(adj[cur]))
			for nb := range adj[cur] {
				if !visited[nb] {
					neighbors = append(neighbors, nb)
				}
			}
			sort.Slice(neighbors, func(i, j int) bool {
				if adj[cur][neighbors[i]] != adj[cur][neighbors[j]] {
					return adj[cur][neighbors[i]] > adj[cur][neighbors[j]]
				}
				if score[neighbors[i]] != score[neighbors[j]] {
					return score[neighbors[i]] > score[neighbors[j]]
				}
				return neighbors[i] < neighbors[j]
			})
			for _, nb := range neighbors {
				visited[nb] = true
				queue = append(queue, nb)
			}
		}
	}
	return result
}

func buildCollapsedGroups(members []NwdiagMember, subnetPlantID string, prefixLen int) []NwdiagCollapsedGroup {
	if len(members) == 0 {
		return nil
	}
	sort.Slice(members, func(i, j int) bool {
		return ipv4Uint32(members[i].IP) < ipv4Uint32(members[j].IP)
	})

	// Partition by kind ("arp" vs "client")
	byKind := map[string][]NwdiagMember{}
	for _, m := range members {
		k := "client"
		if m.Kind == "arp" {
			k = "arp"
		}
		byKind[k] = append(byKind[k], m)
	}

	kinds := make([]string, 0, len(byKind))
	for k := range byKind {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)

	var groups []NwdiagCollapsedGroup
	for idx, k := range kinds {
		list := byKind[k]
		if len(list) == 0 {
			continue
		}
		firstIP := net.ParseIP(list[0].IP).To4()
		lastIP := net.ParseIP(list[len(list)-1].IP).To4()
		rangeStr := ""
		if firstIP != nil && lastIP != nil {
			if prefixLen == 24 {
				if firstIP[3] == lastIP[3] {
					rangeStr = fmt.Sprintf(".%d", firstIP[3])
				} else {
					rangeStr = fmt.Sprintf(".%d-%d", firstIP[3], lastIP[3])
				}
			} else {
				rangeStr = fmt.Sprintf("%s-%s", formatShortIP(firstIP, prefixLen), formatShortIP(lastIP, prefixLen))
			}
		}
		prefixLabel := "clients"
		if k == "arp" {
			prefixLabel = "arp_hosts"
		}
		ips := make([]string, 0, len(list))
		for _, m := range list {
			ips = append(ips, m.IP)
		}
		gid := fmt.Sprintf("%s_%s_%d", subnetPlantID, prefixLabel, idx+1)
		groups = append(groups, NwdiagCollapsedGroup{
			ID:           gid,
			PlantID:      sanitizePlantID(gid, "group"),
			Label:        fmt.Sprintf("%s (%s) [%d]", prefixLabel, rangeStr, len(list)),
			AddressRange: rangeStr,
			Count:        len(list),
			IPs:          ips,
			Kind:         k,
		})
	}
	return groups
}

// RenderNwdiagPlantUML converts an NwdiagModel into valid PlantUML nwdiag syntax.
func RenderNwdiagPlantUML(model *NwdiagModel) string {
	if model == nil {
		return "@startuml\nnwdiag {\n}\n@enduml\n"
	}
	var b strings.Builder
	b.WriteString("@startuml\n")
	if strings.TrimSpace(model.Title) != "" {
		b.WriteString(fmt.Sprintf("title %s\n", escapePlantString(model.Title)))
	}
	b.WriteString("nwdiag {\n")

	usedNetIDs := map[string]int{}
	for idx, sub := range model.Subnets {
		if sub.Hidden {
			continue
		}
		netID := sanitizePlantID(sub.Name, fmt.Sprintf("subnet_%d", idx+1))
		if c, ok := usedNetIDs[netID]; ok {
			usedNetIDs[netID] = c + 1
			netID = fmt.Sprintf("%s_%d", netID, c+1)
		} else {
			usedNetIDs[netID] = 1
		}

		b.WriteString(fmt.Sprintf("  network %s {\n", netID))
		if sub.CIDR != "" {
			b.WriteString(fmt.Sprintf("    address = \"%s\"\n", escapePlantString(sub.CIDR)))
		}
		if sub.Color != "" {
			b.WriteString(fmt.Sprintf("    color = \"%s\"\n", escapePlantString(sub.Color)))
		}
		for _, m := range sub.Members {
			pid := m.PlantID
			if pid == "" {
				pid = sanitizePlantID(m.Name, "node")
			}
			var attrs []string
			if m.IP != "" {
				attrs = append(attrs, fmt.Sprintf("address = \"%s\"", escapePlantString(m.IP)))
			}
			if m.Name != "" && m.Name != pid {
				attrs = append(attrs, fmt.Sprintf("description = \"%s\"", escapePlantString(m.Name)))
			}
			if len(attrs) > 0 {
				b.WriteString(fmt.Sprintf("    %s [%s];\n", pid, strings.Join(attrs, ", ")))
			} else {
				b.WriteString(fmt.Sprintf("    %s;\n", pid))
			}
		}
		for _, g := range sub.Collapsed {
			pid := g.PlantID
			if pid == "" {
				pid = sanitizePlantID(g.ID, "group")
			}
			var attrs []string
			if g.AddressRange != "" {
				attrs = append(attrs, fmt.Sprintf("address = \"%s\"", escapePlantString(g.AddressRange)))
			}
			if g.Label != "" {
				attrs = append(attrs, fmt.Sprintf("description = \"%s\"", escapePlantString(g.Label)))
			}
			if len(attrs) > 0 {
				b.WriteString(fmt.Sprintf("    %s [%s];\n", pid, strings.Join(attrs, ", ")))
			} else {
				b.WriteString(fmt.Sprintf("    %s;\n", pid))
			}
		}
		b.WriteString("  }\n")
	}

	b.WriteString("}\n")
	b.WriteString("@enduml\n")
	return b.String()
}
