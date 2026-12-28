package topology

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"

	"github.com/twsnmp/twsnmpfk/datastore"
)

// EntityResolver maps raw DeviceObservations and existing map Nodes/Networks into unified logical Entities.
type EntityResolver struct {
	Entities        map[string]*Entity // EntityID -> Entity
	ByIP            map[string]string  // IP -> EntityID
	ByMAC           map[string]string  // Normalized MAC -> EntityID
	ByChassis       map[string]string  // Normalized ChassisID/SystemID -> EntityID
	BySerial        map[string]string  // Uppercase SerialNumber -> EntityID
	ByName          map[string]string  // Lowercase SysName/Name -> EntityID
	AliasToEntity   map[string]string  // Secondary/duplicate EntityID -> Canonical EntityID
	SharedMACs      map[string]bool    // Virtual/colliding MACs (VRRP/HSRP/shared bridge MAC) excluded from merging
	DuplicateGroups []DuplicateNodeProposal
}

// NewEntityResolver builds an EntityResolver seeded with existing datastore networks and nodes,
// then enriches and reconciles them with newly collected DeviceObservations.
func NewEntityResolver(networks []*datastore.NetworkEnt, nodes []*datastore.NodeEnt, observations []*DeviceObservation) *EntityResolver {
	r := &EntityResolver{
		Entities:      make(map[string]*Entity),
		ByIP:          make(map[string]string),
		ByMAC:         make(map[string]string),
		ByChassis:     make(map[string]string),
		BySerial:      make(map[string]string),
		ByName:        make(map[string]string),
		AliasToEntity: make(map[string]string),
		SharedMACs:    detectSharedMACs(observations),
	}

	// Deterministic ordering for reproducible canonical selection.
	sortedNets := make([]*datastore.NetworkEnt, len(networks))
	copy(sortedNets, networks)
	sort.SliceStable(sortedNets, func(i, j int) bool {
		return sortedNets[i].ID < sortedNets[j].ID
	})
	sortedNodes := make([]*datastore.NodeEnt, len(nodes))
	copy(sortedNodes, nodes)
	sort.SliceStable(sortedNodes, func(i, j int) bool {
		return sortedNodes[i].ID < sortedNodes[j].ID
	})

	// 1. Seed NetworkEnt (switches/routers with port panels take precedence as L2 fabric anchors).
	for _, nw := range sortedNets {
		if nw == nil {
			continue
		}
		eid := "NET:" + nw.ID
		ent := &Entity{
			EntityID:       eid,
			IsNetwork:      true,
			NetworkID:      nw.ID,
			Name:           nw.Name,
			PrimaryIP:      nw.IP,
			AltIPs:         append([]string(nil), nw.AltIPs...),
			Role:           nw.Role,
			IsSTPRoot:      nw.IsSTPRoot,
			STPRootID:      nw.STPRootID,
			PrimaryVLAN:    nw.VLAN,
			Ports:          append([]datastore.PortEnt(nil), nw.Ports...),
			LAGMembers:     make(map[int]int),
			LAGMemberNames: make(map[int][]string),
			Unmanaged:      nw.Unmanaged,
		}
		if ent.Role == "" {
			ent.Role = "switch"
		}
		if nw.SystemID != "" {
			if m := NormalizeMAC(nw.SystemID); m != "" {
				ent.MACs = appendUnique(ent.MACs, m)
				ent.ChassisIDs = appendUnique(ent.ChassisIDs, m)
			} else {
				ent.ChassisIDs = appendUnique(ent.ChassisIDs, strings.ToUpper(strings.TrimSpace(nw.SystemID)))
			}
		}
		for _, m := range nw.AltMACs {
			if nm := NormalizeMAC(m); nm != "" {
				ent.MACs = appendUnique(ent.MACs, nm)
			}
		}
		if nw.SerialNumber != "" {
			ent.SerialNumbers = appendUnique(ent.SerialNumbers, strings.ToUpper(strings.TrimSpace(nw.SerialNumber)))
		}
		r.Entities[eid] = ent
		r.indexEntity(ent)
	}

	// 2. Seed NodeEnt. If a NodeEnt shares primary IP with an existing NetworkEnt, keep it as a separate
	// entity in Entities (so node-specific lines still resolve) unless explicitly merged by observation,
	// while preferring NetworkEnt for switch lookups via ByIP/ByChassis.
	for _, nd := range sortedNodes {
		if nd == nil {
			continue
		}
		eid := nd.ID
		ent := &Entity{
			EntityID:       eid,
			IsNetwork:      false,
			NodeID:         nd.ID,
			Name:           nd.Name,
			PrimaryIP:      nd.IP,
			AltIPs:         append([]string(nil), nd.AltIPs...),
			Role:           nd.Role,
			PrimaryVLAN:    nd.VLAN,
			LAGMembers:     make(map[int]int),
			LAGMemberNames: make(map[int][]string),
		}
		if m := NormalizeMAC(nd.MAC); m != "" {
			ent.MACs = appendUnique(ent.MACs, m)
		}
		for _, m := range nd.AltMACs {
			if nm := NormalizeMAC(m); nm != "" {
				ent.MACs = appendUnique(ent.MACs, nm)
			}
		}
		if nd.SerialNumber != "" {
			ent.SerialNumbers = appendUnique(ent.SerialNumbers, strings.ToUpper(strings.TrimSpace(nd.SerialNumber)))
		}
		r.Entities[eid] = ent
		r.indexEntity(ent)
	}

	// 3. Apply observations and reconcile multi-homed identities.
	dupMap := make(map[string]*DuplicateNodeProposal)
	for _, obs := range observations {
		if obs == nil {
			continue
		}
		ent := r.findOrMergeForObservation(obs, dupMap)
		if ent == nil {
			continue
		}
		r.enrichEntity(ent, obs)
		r.indexEntity(ent)
	}

	// Collect duplicate node proposals in deterministic order.
	for _, prop := range dupMap {
		sort.Strings(prop.DuplicateIDs)
		r.DuplicateGroups = append(r.DuplicateGroups, *prop)
	}
	sort.Slice(r.DuplicateGroups, func(i, j int) bool {
		return r.DuplicateGroups[i].PrimaryEntityID < r.DuplicateGroups[j].PrimaryEntityID
	})

	return r
}

func (r *EntityResolver) indexEntity(ent *Entity) {
	if ent == nil {
		return
	}
	setIfBetter := func(m map[string]string, key, eid string) {
		if key == "" {
			return
		}
		if existingID, ok := m[key]; !ok {
			m[key] = eid
		} else if existingID != eid {
			// Prefer NetworkEnt over regular NodeEnt when both share the same management IP/Chassis.
			if existing, ok2 := r.Entities[existingID]; ok2 && !existing.IsNetwork && ent.IsNetwork {
				m[key] = eid
			}
		}
	}

	if ent.PrimaryIP != "" {
		setIfBetter(r.ByIP, ent.PrimaryIP, ent.EntityID)
	}
	for _, ip := range ent.AltIPs {
		setIfBetter(r.ByIP, ip, ent.EntityID)
	}
	for _, mac := range ent.MACs {
		if !r.isSharedMAC(mac) {
			setIfBetter(r.ByMAC, mac, ent.EntityID)
		}
	}
	for _, ch := range ent.ChassisIDs {
		if !r.isSharedMAC(ch) {
			setIfBetter(r.ByChassis, ch, ent.EntityID)
		}
	}
	for _, sn := range ent.SerialNumbers {
		setIfBetter(r.BySerial, sn, ent.EntityID)
	}
	if nameKey := normalizeHostName(ent.Name); nameKey != "" {
		setIfBetter(r.ByName, nameKey, ent.EntityID)
	}
}

func (r *EntityResolver) findOrMergeForObservation(obs *DeviceObservation, dupMap map[string]*DuplicateNodeProposal) *Entity {
	var matchedIDs []string
	var matchReason string

	addMatch := func(id, reason string) {
		if id == "" {
			return
		}
		if canon, ok := r.AliasToEntity[id]; ok {
			id = canon
		}
		if _, ok := r.Entities[id]; !ok {
			return
		}
		for _, existing := range matchedIDs {
			if existing == id {
				return
			}
		}
		matchedIDs = append(matchedIDs, id)
		if matchReason == "" {
			matchReason = reason
		}
	}

	// Explicit TargetID first
	if obs.TargetID != "" {
		addMatch(obs.TargetID, "target-id")
	}
	// Serial number match (highest confidence hardware identity)
	for _, sn := range obs.SerialNumbers {
		normSN := strings.ToUpper(strings.TrimSpace(sn))
		if isMeaningfulSerial(normSN) {
			if id, ok := r.BySerial[normSN]; ok {
				addMatch(id, "serial:"+normSN)
			}
		}
	}
	// Chassis ID match
	if obs.ChassisID != "" {
		chKey := normalizeChassisKey(obs.ChassisID)
		if !r.isSharedMAC(chKey) {
			if id, ok := r.ByChassis[chKey]; ok {
				addMatch(id, "chassis:"+chKey)
			}
			if id, ok := r.ByMAC[chKey]; ok {
				addMatch(id, "chassis-mac:"+chKey)
			}
		}
	}
	// IP addresses match (target IP + all ipAdEntAddr)
	if obs.TargetIP != "" {
		if id, ok := r.ByIP[obs.TargetIP]; ok {
			addMatch(id, "ip:"+obs.TargetIP)
		}
	}
	for _, ip := range obs.IPAddresses {
		if isUsableDeviceIP(ip) {
			if id, ok := r.ByIP[ip]; ok {
				addMatch(id, "alt-ip:"+ip)
			}
		}
	}
	// MAC addresses match (excluding shared/virtual MACs such as VRRP/HSRP or cloned bridge MACs)
	for _, m := range obs.MACAddresses {
		if nm := NormalizeMAC(m); nm != "" && !r.isSharedMAC(nm) {
			if id, ok := r.ByMAC[nm]; ok {
				addMatch(id, "mac:"+nm)
			}
		}
	}

	if len(matchedIDs) == 0 {
		// Create a synthetic entity for this observed device if not yet in datastore.
		eid := obs.TargetID
		if eid == "" {
			eid = "OBS:" + obs.TargetIP
		}
		ent := &Entity{
			EntityID:       eid,
			Name:           obs.SysName,
			PrimaryIP:      obs.TargetIP,
			LAGMembers:     make(map[int]int),
			LAGMemberNames: make(map[int][]string),
		}
		if ent.Name == "" {
			ent.Name = obs.TargetIP
		}
		r.Entities[eid] = ent
		return ent
	}

	// Pick canonical entity: prefer NetworkEnt over NodeEnt, then explicit TargetID, then lowest ID.
	canonicalID := matchedIDs[0]
	for _, id := range matchedIDs[1:] {
		cur := r.Entities[canonicalID]
		cand := r.Entities[id]
		if !cur.IsNetwork && cand.IsNetwork {
			canonicalID = id
		}
	}
	canonical := r.Entities[canonicalID]

	// Record multi-homed duplicate nodes (same kind: Node+Node or Net+Net) without deleting from DB.
	for _, id := range matchedIDs {
		if id == canonicalID {
			continue
		}
		other := r.Entities[id]
		// NodeEnt and NetworkEnt sharing a switch IP is normal in TWSNMP FK; only flag same-type duplicates.
		if other.IsNetwork == canonical.IsNetwork {
			r.AliasToEntity[id] = canonicalID
			prop, ok := dupMap[canonicalID]
			if !ok {
				prop = &DuplicateNodeProposal{
					PrimaryEntityID: canonicalID,
					MatchReason:     matchReason,
				}
				dupMap[canonicalID] = prop
			}
			prop.DuplicateIDs = appendUnique(prop.DuplicateIDs, id)
			// Merge IPs/MACs from duplicate into canonical for resolution
			if other.PrimaryIP != "" && other.PrimaryIP != canonical.PrimaryIP {
				canonical.AltIPs = appendUnique(canonical.AltIPs, other.PrimaryIP)
			}
			for _, ip := range other.AltIPs {
				if ip != canonical.PrimaryIP {
					canonical.AltIPs = appendUnique(canonical.AltIPs, ip)
				}
			}
			for _, m := range other.MACs {
				canonical.MACs = appendUnique(canonical.MACs, m)
			}
		}
	}

	return canonical
}

func (r *EntityResolver) enrichEntity(ent *Entity, obs *DeviceObservation) {
	if ent.Name == "" && obs.SysName != "" {
		ent.Name = obs.SysName
	}
	if obs.ChassisID != "" {
		chKey := normalizeChassisKey(obs.ChassisID)
		if !r.isSharedMAC(chKey) {
			ent.ChassisIDs = appendUnique(ent.ChassisIDs, chKey)
			if nm := NormalizeMAC(obs.ChassisID); nm != "" {
				ent.MACs = appendUnique(ent.MACs, nm)
			}
		}
	}
	for _, sn := range obs.SerialNumbers {
		normSN := strings.ToUpper(strings.TrimSpace(sn))
		if isMeaningfulSerial(normSN) {
			ent.SerialNumbers = appendUnique(ent.SerialNumbers, normSN)
		}
	}
	if isUsableDeviceIP(obs.TargetIP) && obs.TargetIP != ent.PrimaryIP {
		if ent.PrimaryIP == "" {
			ent.PrimaryIP = obs.TargetIP
		} else {
			ent.AltIPs = appendUnique(ent.AltIPs, obs.TargetIP)
		}
	}
	for _, ip := range obs.IPAddresses {
		if isUsableDeviceIP(ip) && ip != ent.PrimaryIP {
			ent.AltIPs = appendUnique(ent.AltIPs, ip)
		}
	}
	for _, m := range obs.MACAddresses {
		if nm := NormalizeMAC(m); nm != "" && !r.isSharedMAC(nm) {
			ent.MACs = appendUnique(ent.MACs, nm)
		}
	}

	// Merge interfaces
	ifByIdx := make(map[int]int, len(ent.Interfaces))
	for i, ifc := range ent.Interfaces {
		ifByIdx[ifc.IfIndex] = i
	}
	for _, ifc := range obs.Interfaces {
		if nm := NormalizeMAC(ifc.MAC); nm != "" {
			ifc.MAC = nm
			if !r.isSharedMAC(nm) {
				ent.MACs = appendUnique(ent.MACs, nm)
			}
		}
		for _, ip := range ifc.IPs {
			if isUsableDeviceIP(ip) && ip != ent.PrimaryIP {
				ent.AltIPs = appendUnique(ent.AltIPs, ip)
			}
		}
		if pos, exists := ifByIdx[ifc.IfIndex]; exists {
			existing := &ent.Interfaces[pos]
			if existing.Name == "" {
				existing.Name = ifc.Name
			}
			if existing.Descr == "" {
				existing.Descr = ifc.Descr
			}
			if existing.MAC == "" {
				existing.MAC = ifc.MAC
			}
			if ifc.IsLAG {
				existing.IsLAG = true
			}
			if ifc.LAGParent > 0 {
				existing.LAGParent = ifc.LAGParent
			}
			if ifc.LLDPPortID != "" && existing.LLDPPortID == "" {
				existing.LLDPPortID = ifc.LLDPPortID
			}
			if ifc.VLAN > 0 && existing.VLAN == 0 {
				existing.VLAN = ifc.VLAN
			}
		} else {
			ifByIdx[ifc.IfIndex] = len(ent.Interfaces)
			ent.Interfaces = append(ent.Interfaces, ifc)
		}
	}

	// Merge LAG membership maps (from both obs.LAGMembers and InterfaceObs.LAGParent)
	ifNameByIdx := make(map[int]string, len(ent.Interfaces))
	for _, ifc := range ent.Interfaces {
		if ifc.Name != "" {
			ifNameByIdx[ifc.IfIndex] = ifc.Name
		} else if ifc.Descr != "" {
			ifNameByIdx[ifc.IfIndex] = ifc.Descr
		}
	}
	for _, p := range ent.Ports {
		if idx, err := strconv.Atoi(p.Index); err == nil && idx > 0 && ifNameByIdx[idx] == "" && p.Name != "" {
			ifNameByIdx[idx] = p.Name
		}
	}

	addLAGPair := func(memberIdx, lagIdx int) {
		if memberIdx <= 0 || lagIdx <= 0 || memberIdx == lagIdx {
			return
		}
		ent.LAGMembers[memberIdx] = lagIdx
		mName := ifNameByIdx[memberIdx]
		if mName == "" {
			mName = fmt.Sprintf("#%d", memberIdx)
		}
		ent.LAGMemberNames[lagIdx] = appendUnique(ent.LAGMemberNames[lagIdx], mName)
	}
	for memberIdx, lagIdx := range obs.LAGMembers {
		addLAGPair(memberIdx, lagIdx)
	}
	for _, ifc := range ent.Interfaces {
		if ifc.LAGParent > 0 {
			addLAGPair(ifc.IfIndex, ifc.LAGParent)
		}
	}

	// Annotate existing PortEnt entries with LAG info and append missing LAG ports if needed
	existingPortByIdx := make(map[string]int, len(ent.Ports))
	for i, p := range ent.Ports {
		existingPortByIdx[p.Index] = i
	}
	for lagIdx, members := range ent.LAGMemberNames {
		sort.Strings(members)
		ent.LAGMemberNames[lagIdx] = members
		idxStr := strconv.Itoa(lagIdx)
		if pos, ok := existingPortByIdx[idxStr]; ok {
			ent.Ports[pos].IsLAG = true
			ent.Ports[pos].LAGMembers = members
		} else if ent.IsNetwork {
			lagName := ifNameByIdx[lagIdx]
			if lagName == "" {
				lagName = fmt.Sprintf("LAG-%d", lagIdx)
			}
			ent.Ports = append(ent.Ports, datastore.PortEnt{
				ID:         idxStr,
				Name:       lagName,
				Index:      idxStr,
				Polling:    fmt.Sprintf("ifOperStatus.%s", idxStr),
				IsLAG:      true,
				LAGMembers: members,
				X:          len(ent.Ports) % 24,
				Y:          len(ent.Ports) / 24,
			})
			existingPortByIdx[idxStr] = len(ent.Ports) - 1
		}
	}

	// STP root tracking
	if obs.STPRootBridge != "" {
		normRoot := NormalizeMAC(obs.STPRootBridge)
		if normRoot != "" {
			ent.STPRootID = normRoot
			if obs.IsSTPRoot {
				ent.IsSTPRoot = true
			} else {
				for _, m := range ent.MACs {
					if strings.EqualFold(m, normRoot) {
						ent.IsSTPRoot = true
						break
					}
				}
			}
		}
	}

	// Structured role inference
	if inferred := inferStructuredRole(obs); inferred != "" {
		// Upgrade role priority: router/gateway > switch > server
		if ent.Role == "" || (ent.Role == "client" && inferred != "client") || (ent.Role == "switch" && inferred == "router") {
			ent.Role = inferred
		}
	}
}

// ResolveNeighborEntity finds the canonical EntityID matching a neighbor's ChassisID, IP, MAC, or SysName.
// When preferNetwork is true, a matching NetworkEnt is preferred over a NodeEnt.
func (r *EntityResolver) ResolveNeighborEntity(chassisID, ip, mac, sysName string, preferNetwork bool) *Entity {
	var candidates []string
	tryAdd := func(id string) {
		if id == "" {
			return
		}
		if canon, ok := r.AliasToEntity[id]; ok {
			id = canon
		}
		for _, c := range candidates {
			if c == id {
				return
			}
		}
		candidates = append(candidates, id)
	}

	if chassisID != "" {
		chKey := normalizeChassisKey(chassisID)
		tryAdd(r.ByChassis[chKey])
		tryAdd(r.ByMAC[chKey])
	}
	if mac != "" {
		if nm := NormalizeMAC(mac); nm != "" {
			tryAdd(r.ByMAC[nm])
			tryAdd(r.ByChassis[nm])
		}
	}
	if ip != "" {
		tryAdd(r.ByIP[ip])
	}
	if sysName != "" {
		tryAdd(r.ByName[normalizeHostName(sysName)])
	}

	if len(candidates) == 0 {
		return nil
	}
	if preferNetwork {
		for _, id := range candidates {
			if ent := r.Entities[id]; ent != nil && ent.IsNetwork {
				return ent
			}
		}
	}
	return r.Entities[candidates[0]]
}

// CanonicalID returns the canonical EntityID for an entity or aliased duplicate.
func (r *EntityResolver) CanonicalID(id string) string {
	if canon, ok := r.AliasToEntity[id]; ok {
		return canon
	}
	return id
}

func inferStructuredRole(obs *DeviceObservation) string {
	hasRouterCap := false
	hasBridgeCap := false
	for _, capStr := range obs.Capabilities {
		lc := strings.ToLower(capStr)
		if strings.Contains(lc, "router") {
			hasRouterCap = true
		}
		if strings.Contains(lc, "bridge") {
			hasBridgeCap = true
		}
	}
	hasRoutingPeer := false
	for _, l3 := range obs.L3Neighbors {
		if l3.Protocol == "OSPF" || l3.Protocol == "BGP" {
			hasRoutingPeer = true
			break
		}
	}
	if hasRoutingPeer {
		return "router"
	}
	if hasBridgeCap || len(obs.FDBEntries) > 0 || len(obs.STPNeighbors) > 0 || obs.STPRootBridge != "" || obs.IsSTPRoot {
		// L2/L3 switches stay "switch" in the L2 fabric even when ipForwarding=1 or LLDP advertises router
		return "switch"
	}
	if hasRouterCap || obs.IPForwarding {
		return "router"
	}
	return ""
}

func normalizeChassisKey(raw string) string {
	if m := NormalizeMAC(raw); m != "" {
		return m
	}
	return strings.ToUpper(strings.TrimSpace(raw))
}

func normalizeHostName(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	if s == "" {
		return ""
	}
	// Strip FQDN domain suffix for cross-matching "core-sw1.example.local" <-> "core-sw1"
	// but avoid stripping IPv4 addresses like "192.168.1.1"
	if net.ParseIP(s) != nil {
		return s
	}
	if idx := strings.Index(s, "."); idx > 0 {
		return s[:idx]
	}
	return s
}

func isUsableDeviceIP(raw string) bool {
	ip := net.ParseIP(strings.TrimSpace(raw))
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalMulticast() {
		return false
	}
	return true
}

func isMeaningfulSerial(sn string) bool {
	if len(sn) < 4 {
		return false
	}
	switch sn {
	case "NONE", "N/A", "UNKNOWN", "DEFAULT", "00000000", "12345678":
		return false
	}
	return true
}

func appendUnique(slice []string, val string) []string {
	if val == "" {
		return slice
	}
	for _, s := range slice {
		if strings.EqualFold(s, val) {
			return slice
		}
	}
	return append(slice, val)
}

func (r *EntityResolver) isSharedMAC(key string) bool {
	if key == "" {
		return false
	}
	if isVirtualSharedMAC(key) {
		return true
	}
	return r != nil && r.SharedMACs[key]
}

// isVirtualSharedMAC detects well-known gateway redundancy virtual MACs (VRRP, HSRP, GLBP)
// that are legitimately shared across multiple distinct physical routers.
func isVirtualSharedMAC(mac string) bool {
	m := NormalizeMAC(mac)
	if m == "" {
		return false
	}
	return strings.HasPrefix(m, "00:00:5E:00:01:") || // VRRPv2/v3 IPv4
		strings.HasPrefix(m, "00:00:5E:00:02:") || // VRRPv3 IPv6
		strings.HasPrefix(m, "00:00:0C:07:AC:") || // HSRPv1
		strings.HasPrefix(m, "00:00:0C:9F:F") || // HSRPv2
		strings.HasPrefix(m, "00:07:B4:00:") // GLBP
}

// detectSharedMACs finds MAC addresses that appear across multiple distinct observed devices
// (disjoint IP sets and different SysNames/TargetIDs), such as virtualized dummy bridge MACs
// (e.g., CC:CC:00:00:00:02 on Cisco vIOS-L2) or cloned virtual switch MACs.
func detectSharedMACs(observations []*DeviceObservation) map[string]bool {
	shared := make(map[string]bool)
	type obsIdentity struct {
		targetID string
		sysName  string
		ips      map[string]bool
	}
	macOwners := make(map[string][]obsIdentity)

	for _, obs := range observations {
		if obs == nil {
			continue
		}
		id := obsIdentity{
			targetID: obs.TargetID,
			sysName:  normalizeHostName(obs.SysName),
			ips:      make(map[string]bool),
		}
		if obs.TargetIP != "" {
			id.ips[obs.TargetIP] = true
		}
		for _, ip := range obs.IPAddresses {
			if isUsableDeviceIP(ip) {
				id.ips[ip] = true
			}
		}
		seenInObs := make(map[string]bool)
		collect := func(raw string) {
			if nm := NormalizeMAC(raw); nm != "" && !seenInObs[nm] {
				seenInObs[nm] = true
				macOwners[nm] = append(macOwners[nm], id)
			}
		}
		collect(obs.ChassisID)
		for _, m := range obs.MACAddresses {
			collect(m)
		}
		for _, ifc := range obs.Interfaces {
			collect(ifc.MAC)
		}
	}

	ipsOverlap := func(a, b map[string]bool) bool {
		for ip := range a {
			if b[ip] {
				return true
			}
		}
		return false
	}

	for mac, owners := range macOwners {
		if isVirtualSharedMAC(mac) {
			shared[mac] = true
			continue
		}
		if len(owners) < 2 {
			continue
		}
		for i := 0; i < len(owners); i++ {
			for j := i + 1; j < len(owners); j++ {
				a, b := owners[i], owners[j]
				if ipsOverlap(a.ips, b.ips) {
					continue
				}
				diffName := a.sysName != "" && b.sysName != "" && a.sysName != b.sysName
				diffTarget := a.targetID != "" && b.targetID != "" && a.targetID != b.targetID
				if diffName || diffTarget {
					shared[mac] = true
					break
				}
			}
			if shared[mac] {
				break
			}
		}
	}
	return shared
}
