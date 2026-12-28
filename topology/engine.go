package topology

import (
	"fmt"
	"sort"
	"strings"

	"github.com/twsnmp/twsnmpfk/datastore"
)

type linkCandidate struct {
	EntityID1  string
	PortID1    string
	PortName1  string
	EntityID2  string
	PortID2    string
	PortName2  string
	Layer      string // "L2" | "L3"
	IsLAG      bool
	LAGMembers []string
	Evidences  []LinkEvidence
}

// GraphEngine performs multi-source topology inference, bidirectional verification,
// FDB set intersection, confidence scoring, and conflict suppression.
type GraphEngine struct {
	Opts InferenceOptions
}

// NewGraphEngine returns a GraphEngine configured with defaults where unset.
func NewGraphEngine(opts InferenceOptions) *GraphEngine {
	if opts.ConfirmThreshold <= 0 {
		opts.ConfirmThreshold = 70
	}
	if opts.UnmanagedSwitchMinMACs <= 0 {
		opts.UnmanagedSwitchMinMACs = 3
	}
	return &GraphEngine{Opts: opts}
}

// Infer runs the full pure-Go topology inference pipeline on existing map entities and collected observations.
func (g *GraphEngine) Infer(
	networks []*datastore.NetworkEnt,
	nodes []*datastore.NodeEnt,
	existingLines []ExistingLineInfo,
	observations []*DeviceObservation,
) *InferenceResult {
	resolver := NewEntityResolver(networks, nodes, observations)

	// Index rejected lines so they are never re-proposed.
	rejectedPairs := make(map[string]bool)
	manualPairs := make(map[string]bool)
	for _, el := range existingLines {
		e1 := resolver.CanonicalID(el.NodeID1)
		e2 := resolver.CanonicalID(el.NodeID2)
		pair := unorderedEntityPair(e1, e2)
		if el.Status == "rejected" {
			rejectedPairs[pair] = true
			if el.PollingID1 != "" || el.PollingID2 != "" {
				rejectedPairs[unorderedPortPair(e1, el.PollingID1, e2, el.PollingID2)] = true
			}
		} else if !el.Auto {
			manualPairs[pair] = true
		}
	}

	// Build consolidated MAC -> IP lookup across all ARP/NDP observations
	macToIP := make(map[string]string)
	for _, obs := range observations {
		if obs == nil {
			continue
		}
		for _, a := range obs.ARPNDPNeighbors {
			if nm := NormalizeMAC(a.MAC); nm != "" && a.IP != "" {
				if _, exists := macToIP[nm]; !exists || !a.IsIPv6 {
					macToIP[nm] = a.IP
				}
			}
		}
	}

	// Consolidated link map keyed by canonical link key
	merged := make(map[string]*linkCandidate)
	confirmedUplinks := make(map[string]map[string]bool)
	directSwitchPairs := make(map[string]bool)

	markUplink := func(swID, portID string) {
		if swID == "" || portID == "" {
			return
		}
		if confirmedUplinks[swID] == nil {
			confirmedUplinks[swID] = make(map[string]bool)
		}
		confirmedUplinks[swID][portID] = true
	}

	addCandidate := func(c *linkCandidate) {
		if c == nil || c.EntityID1 == "" || c.EntityID2 == "" || c.EntityID1 == c.EntityID2 {
			return
		}
		// Canonical ordering so A<->B and B<->A merge into one link
		e1, p1, pn1 := c.EntityID1, c.PortID1, c.PortName1
		e2, p2, pn2 := c.EntityID2, c.PortID2, c.PortName2
		if e1 > e2 || (e1 == e2 && p1 > p2) {
			e1, e2 = e2, e1
			p1, p2 = p2, p1
			pn1, pn2 = pn2, pn1
		}
		layer := c.Layer
		if layer == "" {
			layer = "L2"
		}
		ent1 := resolver.Entities[e1]
		ent2 := resolver.Entities[e2]
		bothNetworks := ent1 != nil && ent2 != nil && ent1.IsNetwork && ent2.IsNetwork

		var key string
		if layer == "L2" && bothNetworks && (p1 != "" || p2 != "") {
			key = fmt.Sprintf("L2:%s|%s<->%s|%s", e1, p1, e2, p2)
		} else {
			key = fmt.Sprintf("%s:%s<->%s", layer, e1, e2)
		}

		// Also try to merge into an existing entry with empty port on one side for same switch pair
		if _, ok := merged[key]; !ok && layer == "L2" && bothNetworks {
			for k, existing := range merged {
				if existing.Layer != "L2" || existing.EntityID1 != e1 || existing.EntityID2 != e2 {
					continue
				}
				p1Compat := existing.PortID1 == "" || p1 == "" || existing.PortID1 == p1
				p2Compat := existing.PortID2 == "" || p2 == "" || existing.PortID2 == p2
				if p1Compat && p2Compat {
					key = k
					break
				}
			}
		}

		existing, ok := merged[key]
		if !ok {
			merged[key] = &linkCandidate{
				EntityID1:  e1,
				PortID1:    p1,
				PortName1:  pn1,
				EntityID2:  e2,
				PortID2:    p2,
				PortName2:  pn2,
				Layer:      layer,
				IsLAG:      c.IsLAG,
				LAGMembers: append([]string(nil), c.LAGMembers...),
				Evidences:  append([]LinkEvidence(nil), c.Evidences...),
			}
			return
		}
		// Fill missing port info from higher-fidelity side
		if existing.PortID1 == "" && p1 != "" {
			existing.PortID1 = p1
			existing.PortName1 = pn1
		}
		if existing.PortID2 == "" && p2 != "" {
			existing.PortID2 = p2
			existing.PortName2 = pn2
		}
		if c.IsLAG {
			existing.IsLAG = true
			existing.LAGMembers = mergeStringSlices(existing.LAGMembers, c.LAGMembers)
		}
		existing.Evidences = append(existing.Evidences, c.Evidences...)
	}

	// -------------------------------------------------------------------------
	// 1. Bidirectional LLDP / CDP / gNMI-LLDP / SSH-LLDP Verification
	// -------------------------------------------------------------------------
	type dirNeighbor struct {
		srcID      string
		srcPortID  string
		srcPortNm  string
		dstID      string
		dstPortID  string
		dstPortNm  string
		protocol   string
		isLAG      bool
		lagMembers []string
	}

	var directed []dirNeighbor
	unregMap := make(map[string]UnregisteredNetworkProposal)

	processNeighborList := func(srcEnt *Entity, list []NeighborObs) {
		for _, nb := range list {
			srcPortID, srcPortNm, srcLAG, srcMembers := ResolvePortOnEntity(
				srcEnt, nb.LocalIfIndex, nb.LocalPortID, nb.LocalPortName,
			)
			dstEnt := resolver.ResolveNeighborEntity(nb.RemoteChassis, nb.RemoteIP, nb.RemoteChassis, nb.RemoteSysName, true)
			if dstEnt == nil {
				// Record unregistered network switch/router candidate when LLDP/CDP reports it
				if nb.RemoteIP != "" || nb.RemoteChassis != "" {
					ukey := strings.ToUpper(nb.RemoteChassis) + "|" + nb.RemoteIP
					if _, exists := unregMap[ukey]; !exists {
						name := nb.RemoteSysName
						if name == "" {
							name = nb.RemoteIP
						}
						if name == "" {
							name = nb.RemoteChassis
						}
						descr := strings.TrimSpace(nb.RemoteDescr + " " + nb.RemotePlatform)
						unregMap[ukey] = UnregisteredNetworkProposal{
							Name:     name,
							IP:       nb.RemoteIP,
							SystemID: normalizeChassisKey(nb.RemoteChassis),
							Descr:    descr,
							ParentID: srcEnt.EntityID,
						}
					}
				}
				continue
			}
			if dstEnt.EntityID == srcEnt.EntityID {
				continue
			}
			dstPortID, dstPortNm, dstLAG, dstMembers := ResolvePortOnEntity(
				dstEnt, 0, nb.RemotePortID, nb.RemotePortName,
			)
			proto := nb.Protocol
			if proto == "" {
				proto = "LLDP"
			}
			directed = append(directed, dirNeighbor{
				srcID:      srcEnt.EntityID,
				srcPortID:  srcPortID,
				srcPortNm:  srcPortNm,
				dstID:      dstEnt.EntityID,
				dstPortID:  dstPortID,
				dstPortNm:  dstPortNm,
				protocol:   proto,
				isLAG:      srcLAG || dstLAG,
				lagMembers: mergeStringSlices(srcMembers, dstMembers),
			})
		}
	}

	for _, obs := range observations {
		if obs == nil {
			continue
		}
		srcEnt := resolver.findEntityForObs(obs)
		if srcEnt == nil {
			continue
		}
		processNeighborList(srcEnt, obs.LLDPNeighbors)
		processNeighborList(srcEnt, obs.CDPNeighbors)
	}

	// Match reverse observations for bidirectional verification
	usedDir := make([]bool, len(directed))
	for i := 0; i < len(directed); i++ {
		if usedDir[i] {
			continue
		}
		a := directed[i]
		matchedRev := -1
		for j := i + 1; j < len(directed); j++ {
			if usedDir[j] {
				continue
			}
			b := directed[j]
			if a.srcID == b.dstID && a.dstID == b.srcID && protocolFamily(a.protocol) == protocolFamily(b.protocol) {
				// Ports must be compatible (equal or one side unspecified)
				p1OK := a.srcPortID == "" || b.dstPortID == "" || a.srcPortID == b.dstPortID
				p2OK := a.dstPortID == "" || b.srcPortID == "" || a.dstPortID == b.srcPortID
				if p1OK && p2OK {
					matchedRev = j
					break
				}
			}
		}

		port1, port1Nm := a.srcPortID, a.srcPortNm
		port2, port2Nm := a.dstPortID, a.dstPortNm
		isLAG := a.isLAG
		lagMembers := a.lagMembers
		var ev LinkEvidence

		if matchedRev >= 0 {
			usedDir[matchedRev] = true
			b := directed[matchedRev]
			if port1 == "" {
				port1, port1Nm = b.dstPortID, b.dstPortNm
			}
			if port2 == "" {
				port2, port2Nm = b.srcPortID, b.srcPortNm
			}
			isLAG = isLAG || b.isLAG
			lagMembers = mergeStringSlices(lagMembers, b.lagMembers)
			ev = LinkEvidence{
				Protocol:   bidirProtocolName(a.protocol),
				Score:      bidirScore(a.protocol),
				Layer:      "L2",
				Detail:     formatPortDetail(port1Nm, port2Nm, isLAG, lagMembers),
				ObservedBy: a.srcID + "+" + b.srcID,
			}
		} else {
			ev = LinkEvidence{
				Protocol:   unidirProtocolName(a.protocol),
				Score:      unidirScore(a.protocol),
				Layer:      "L2",
				Detail:     formatPortDetail(port1Nm, port2Nm, isLAG, lagMembers),
				ObservedBy: a.srcID,
			}
		}
		usedDir[i] = true

		ent1 := resolver.Entities[a.srcID]
		ent2 := resolver.Entities[a.dstID]
		if ent1 != nil && ent2 != nil && ent1.IsNetwork && ent2.IsNetwork {
			markUplink(a.srcID, port1)
			markUplink(a.dstID, port2)
			directSwitchPairs[unorderedEntityPair(a.srcID, a.dstID)] = true
		}

		addCandidate(&linkCandidate{
			EntityID1:  a.srcID,
			PortID1:    port1,
			PortName1:  port1Nm,
			EntityID2:  a.dstID,
			PortID2:    port2,
			PortName2:  port2Nm,
			Layer:      "L2",
			IsLAG:      isLAG,
			LAGMembers: lagMembers,
			Evidences:  []LinkEvidence{ev},
		})
	}

	// -------------------------------------------------------------------------
	// 2. STP Designated Bridge Topology
	// -------------------------------------------------------------------------
	for _, obs := range observations {
		if obs == nil || len(obs.STPNeighbors) == 0 {
			continue
		}
		srcEnt := resolver.findEntityForObs(obs)
		if srcEnt == nil || !srcEnt.IsNetwork {
			continue
		}
		for _, stp := range obs.STPNeighbors {
			bridgeMAC := NormalizeMAC(stp.DesignatedBridge)
			if bridgeMAC == "" {
				continue
			}
			dstEnt := resolver.ResolveNeighborEntity(bridgeMAC, "", bridgeMAC, "", true)
			if dstEnt == nil || dstEnt.EntityID == srcEnt.EntityID || !dstEnt.IsNetwork {
				continue
			}
			portID, portNm, isLAG, lagMembers := ResolvePortOnEntity(srcEnt, stp.LocalIfIndex, stp.LocalPortID, "")
			markUplink(srcEnt.EntityID, portID)
			directSwitchPairs[unorderedEntityPair(srcEnt.EntityID, dstEnt.EntityID)] = true

			addCandidate(&linkCandidate{
				EntityID1:  srcEnt.EntityID,
				PortID1:    portID,
				PortName1:  portNm,
				EntityID2:  dstEnt.EntityID,
				PortID2:    "",
				Layer:      "L2",
				IsLAG:      isLAG,
				LAGMembers: lagMembers,
				Evidences: []LinkEvidence{
					{
						Protocol:   "STP",
						Score:      80,
						Layer:      "L2",
						Detail:     fmt.Sprintf("STP DesignatedBridge %s via %s", bridgeMAC, portNm),
						ObservedBy: srcEnt.EntityID,
					},
				},
			})
		}
	}

	// -------------------------------------------------------------------------
	// 3. L3 Dynamic Routing (OSPF / BGP / Route NextHop / Traceroute)
	// -------------------------------------------------------------------------
	for _, obs := range observations {
		if obs == nil || len(obs.L3Neighbors) == 0 {
			continue
		}
		srcEnt := resolver.findEntityForObs(obs)
		if srcEnt == nil {
			continue
		}
		for _, l3 := range obs.L3Neighbors {
			if l3.RemoteIP == "" && l3.RemoteRtrID == "" {
				continue
			}
			dstEnt := resolver.ResolveNeighborEntity("", l3.RemoteIP, "", "", false)
			if dstEnt == nil && l3.RemoteRtrID != "" {
				dstEnt = resolver.ResolveNeighborEntity("", l3.RemoteRtrID, "", "", false)
			}
			if dstEnt == nil || dstEnt.EntityID == srcEnt.EntityID {
				continue
			}
			portID, portNm, isLAG, lagMembers := ResolvePortOnEntity(srcEnt, l3.LocalIfIndex, "", "")
			score := 65
			detail := l3.Protocol
			switch l3.Protocol {
			case "OSPF":
				if strings.EqualFold(l3.State, "full") || l3.State == "" || l3.State == "8" {
					score = 90
				} else {
					score = 70
				}
				detail = fmt.Sprintf("OSPF neighbor %s", l3.RemoteIP)
			case "BGP":
				if strings.EqualFold(l3.State, "established") || l3.State == "6" {
					score = 90
				} else {
					score = 65
				}
				if l3.RemoteAS > 0 {
					detail = fmt.Sprintf("BGP AS%d (%s)", l3.RemoteAS, l3.RemoteIP)
				} else {
					detail = fmt.Sprintf("BGP peer %s", l3.RemoteIP)
				}
			case "Route":
				score = 65
				detail = fmt.Sprintf("Route NextHop %s", l3.RemoteIP)
			case "Traceroute":
				score = 52
				detail = fmt.Sprintf("Traceroute hop %d (%s)", l3.HopIndex, l3.RemoteIP)
			}

			addCandidate(&linkCandidate{
				EntityID1:  srcEnt.EntityID,
				PortID1:    portID,
				PortName1:  portNm,
				EntityID2:  dstEnt.EntityID,
				PortID2:    "",
				Layer:      "L3",
				IsLAG:      isLAG,
				LAGMembers: lagMembers,
				Evidences: []LinkEvidence{
					{
						Protocol:   l3.Protocol,
						Score:      score,
						Layer:      "L3",
						Detail:     detail,
						ObservedBy: srcEnt.EntityID,
					},
				},
			})
		}
	}

	// -------------------------------------------------------------------------
	// 4. FDB Set Intersection & Unmanaged Switch Proposal
	// -------------------------------------------------------------------------
	fdbRes := analyzeFDBSetIntersection(resolver, observations, confirmedUplinks, directSwitchPairs, macToIP, g.Opts)
	for _, c := range fdbRes.UplinkLinks {
		addCandidate(c)
	}
	for _, c := range fdbRes.AccessLinks {
		addCandidate(c)
	}

	// -------------------------------------------------------------------------
	// 5. ARP / IPv6 NDP Direct Resolution
	// -------------------------------------------------------------------------
	for _, obs := range observations {
		if obs == nil || len(obs.ARPNDPNeighbors) == 0 {
			continue
		}
		srcEnt := resolver.findEntityForObs(obs)
		if srcEnt == nil {
			continue
		}
		// Count entries per resolved port to distinguish dedicated ports vs shared VLAN SVIs
		portCounts := make(map[string]int)
		type resolvedARP struct {
			entry    ARPNDPObs
			portID   string
			portName string
			isLAG    bool
			members  []string
			dst      *Entity
		}
		var list []resolvedARP
		for _, a := range obs.ARPNDPNeighbors {
			dstEnt := resolver.ResolveNeighborEntity("", a.IP, a.MAC, "", false)
			if dstEnt == nil || dstEnt.EntityID == srcEnt.EntityID {
				continue
			}
			pid, pname, isLAG, members := ResolvePortOnEntity(srcEnt, a.IfIndex, "", "")
			if srcEnt.IsNetwork && pid != "" {
				if confirmedUplinks[srcEnt.EntityID][pid] {
					continue
				}
			}
			portCounts[pid]++
			list = append(list, resolvedARP{
				entry:    a,
				portID:   pid,
				portName: pname,
				isLAG:    isLAG,
				members:  members,
				dst:      dstEnt,
			})
		}
		for _, item := range list {
			proto := "ARP"
			if item.entry.IsIPv6 {
				proto = "NDP"
			}
			cnt := portCounts[item.portID]
			score := 62
			if cnt > 2 {
				proto = proto + "-Multi"
				score = 45
			}
			addCandidate(&linkCandidate{
				EntityID1:  srcEnt.EntityID,
				PortID1:    item.portID,
				PortName1:  item.portName,
				EntityID2:  item.dst.EntityID,
				PortID2:    "",
				Layer:      "L2",
				IsLAG:      item.isLAG,
				LAGMembers: item.members,
				Evidences: []LinkEvidence{
					{
						Protocol:   proto,
						Score:      score,
						Layer:      "L2",
						Detail:     fmt.Sprintf("%s %s (%d hosts on port)", proto, item.entry.IP, cnt),
						ObservedBy: srcEnt.EntityID,
					},
				},
			})
		}
	}

	// -------------------------------------------------------------------------
	// 6. Score Aggregation, Rejected Filtering, and Conflict Suppression
	// -------------------------------------------------------------------------
	var links []InferredLink
	for _, c := range merged {
		pairKey := unorderedEntityPair(c.EntityID1, c.EntityID2)
		portPairKey := unorderedPortPair(c.EntityID1, c.PortID1, c.EntityID2, c.PortID2)
		if rejectedPairs[pairKey] || rejectedPairs[portPairKey] {
			continue
		}

		// Deduplicate evidences by Protocol and compute combined confidence score
		dedupEv, score, primaryReason := aggregateEvidences(c.Evidences, c.IsLAG, c.LAGMembers)
		status := "pending"
		if score >= g.Opts.ConfirmThreshold {
			status = "confirmed"
		}

		links = append(links, InferredLink{
			EntityID1:  c.EntityID1,
			PortID1:    c.PortID1,
			PortName1:  c.PortName1,
			EntityID2:  c.EntityID2,
			PortID2:    c.PortID2,
			PortName2:  c.PortName2,
			Layer:      c.Layer,
			Confidence: score,
			Status:     status,
			Reason:     primaryReason,
			Evidences:  dedupEv,
			IsLAG:      c.IsLAG,
			LAGMembers: c.LAGMembers,
		})
	}

	// Suppress conflicting low-confidence L2 links for endpoints or switch pairs
	// that already have a confirmed L2 link (or a manually created line).
	if g.Opts.SuppressConflictingLow {
		endpointHasConfirmedL2 := make(map[string]bool)
		confirmedL2Pairs := make(map[string]bool)
		for _, el := range existingLines {
			if el.Status == "rejected" {
				continue
			}
			if !el.Auto || el.Status == "confirmed" || el.Status == "" {
				e1 := resolver.CanonicalID(el.NodeID1)
				e2 := resolver.CanonicalID(el.NodeID2)
				confirmedL2Pairs[unorderedEntityPair(e1, e2)] = true
				if ent := resolver.Entities[e1]; ent != nil && !ent.IsNetwork {
					endpointHasConfirmedL2[e1] = true
				}
				if ent := resolver.Entities[e2]; ent != nil && !ent.IsNetwork {
					endpointHasConfirmedL2[e2] = true
				}
			}
		}
		for _, lk := range links {
			if lk.Layer != "L2" || lk.Status != "confirmed" {
				continue
			}
			confirmedL2Pairs[unorderedEntityPair(lk.EntityID1, lk.EntityID2)] = true
			if ent := resolver.Entities[lk.EntityID1]; ent != nil && !ent.IsNetwork {
				endpointHasConfirmedL2[lk.EntityID1] = true
			}
			if ent := resolver.Entities[lk.EntityID2]; ent != nil && !ent.IsNetwork {
				endpointHasConfirmedL2[lk.EntityID2] = true
			}
		}
		for i := range links {
			lk := &links[i]
			if lk.Layer != "L2" || lk.Status != "pending" {
				continue
			}
			if confirmedL2Pairs[unorderedEntityPair(lk.EntityID1, lk.EntityID2)] {
				lk.Status = "suppressed"
				continue
			}
			e1 := resolver.Entities[lk.EntityID1]
			e2 := resolver.Entities[lk.EntityID2]
			if (e1 != nil && !e1.IsNetwork && endpointHasConfirmedL2[lk.EntityID1]) ||
				(e2 != nil && !e2.IsNetwork && endpointHasConfirmedL2[lk.EntityID2]) {
				lk.Status = "suppressed"
			}
		}
	}

	// Deterministic sort: confirmed first, then by Confidence descending, then EntityIDs
	sort.SliceStable(links, func(i, j int) bool {
		if links[i].Status != links[j].Status {
			return statusRank(links[i].Status) < statusRank(links[j].Status)
		}
		if links[i].Confidence != links[j].Confidence {
			return links[i].Confidence > links[j].Confidence
		}
		if links[i].EntityID1 != links[j].EntityID1 {
			return links[i].EntityID1 < links[j].EntityID1
		}
		if links[i].EntityID2 != links[j].EntityID2 {
			return links[i].EntityID2 < links[j].EntityID2
		}
		return links[i].PortID1 < links[j].PortID1
	})

	// Filter out suppressed links unless requested, and collect unregistered networks
	filteredLinks := make([]InferredLink, 0, len(links))
	for _, lk := range links {
		if lk.Status == "suppressed" {
			continue
		}
		if !g.Opts.IncludePendingInResults && lk.Status == "pending" {
			continue
		}
		// Keep manual pairs untouched in caller, but still include confirmed info in InferenceResult
		_ = manualPairs
		filteredLinks = append(filteredLinks, lk)
	}

	unregList := make([]UnregisteredNetworkProposal, 0, len(unregMap))
	for _, u := range unregMap {
		unregList = append(unregList, u)
	}
	sort.Slice(unregList, func(i, j int) bool {
		if unregList[i].IP != unregList[j].IP {
			return unregList[i].IP < unregList[j].IP
		}
		return unregList[i].Name < unregList[j].Name
	})

	return &InferenceResult{
		Entities:             resolver.Entities,
		Links:                filteredLinks,
		UnregisteredNetworks: unregList,
		VirtualSwitches:      fdbRes.VirtualSwitches,
		DuplicateNodes:       resolver.DuplicateGroups,
	}
}

func (r *EntityResolver) findEntityForObs(obs *DeviceObservation) *Entity {
	if obs.TargetID != "" {
		if ent, ok := r.Entities[r.CanonicalID(obs.TargetID)]; ok {
			return ent
		}
	}
	if ent := r.ResolveNeighborEntity(obs.ChassisID, obs.TargetIP, obs.ChassisID, obs.SysName, true); ent != nil {
		return ent
	}
	return r.Entities["OBS:"+obs.TargetIP]
}

func aggregateEvidences(evs []LinkEvidence, isLAG bool, lagMembers []string) ([]LinkEvidence, int, string) {
	if len(evs) == 0 {
		return nil, 0, ""
	}
	bestByProto := make(map[string]LinkEvidence)
	for _, ev := range evs {
		if cur, ok := bestByProto[ev.Protocol]; !ok || ev.Score > cur.Score {
			bestByProto[ev.Protocol] = ev
		}
	}
	dedup := make([]LinkEvidence, 0, len(bestByProto))
	for _, ev := range bestByProto {
		dedup = append(dedup, ev)
	}
	sort.Slice(dedup, func(i, j int) bool {
		if dedup[i].Score != dedup[j].Score {
			return dedup[i].Score > dedup[j].Score
		}
		return dedup[i].Protocol < dedup[j].Protocol
	})

	baseScore := dedup[0].Score
	// Corroboration boost from distinct independent protocols (e.g., LLDP + STP or LLDP + FDB)
	seenFamilies := map[string]bool{protocolFamily(dedup[0].Protocol): true}
	boost := 0
	for _, ev := range dedup[1:] {
		fam := protocolFamily(ev.Protocol)
		if !seenFamilies[fam] {
			seenFamilies[fam] = true
			boost += 5
		}
	}
	total := baseScore + boost
	if total > 100 {
		total = 100
	}

	reason := dedup[0].Protocol
	if isLAG {
		if len(lagMembers) > 0 {
			reason = fmt.Sprintf("%s [LAG: %s]", reason, strings.Join(lagMembers, ","))
		} else {
			reason = reason + " [LAG]"
		}
	}
	return dedup, total, reason
}

func protocolFamily(p string) string {
	lp := strings.ToLower(p)
	switch {
	case strings.Contains(lp, "lldp"):
		return "lldp"
	case strings.Contains(lp, "cdp"):
		return "cdp"
	case strings.Contains(lp, "stp"):
		return "stp"
	case strings.Contains(lp, "fdb"):
		return "fdb"
	case strings.Contains(lp, "arp"), strings.Contains(lp, "ndp"):
		return "arp"
	case strings.Contains(lp, "ospf"):
		return "ospf"
	case strings.Contains(lp, "bgp"):
		return "bgp"
	case strings.Contains(lp, "route"):
		return "route"
	case strings.Contains(lp, "traceroute"):
		return "traceroute"
	default:
		return lp
	}
}

func bidirProtocolName(proto string) string {
	switch proto {
	case "gNMI-LLDP":
		return "gNMI-LLDP-Bidir"
	case "CDP":
		return "CDP-Bidir"
	case "SSH-LLDP":
		return "SSH-LLDP-Bidir"
	case "SSH-CDP":
		return "SSH-CDP-Bidir"
	default:
		return "LLDP-Bidir"
	}
}

func unidirProtocolName(proto string) string {
	switch proto {
	case "gNMI-LLDP":
		return "gNMI-LLDP"
	case "CDP":
		return "CDP-Unidir"
	case "SSH-LLDP":
		return "SSH-LLDP"
	case "SSH-CDP":
		return "SSH-CDP"
	default:
		return "LLDP-Unidir"
	}
}

func bidirScore(proto string) int {
	switch proto {
	case "gNMI-LLDP":
		return 100
	case "CDP":
		return 98
	case "SSH-LLDP", "SSH-CDP":
		return 95
	default:
		return 100
	}
}

func unidirScore(proto string) int {
	switch proto {
	case "gNMI-LLDP":
		return 85
	default:
		return 80
	}
}

func formatPortDetail(p1, p2 string, isLAG bool, lagMembers []string) string {
	base := ""
	switch {
	case p1 != "" && p2 != "":
		base = fmt.Sprintf("%s <-> %s", p1, p2)
	case p1 != "":
		base = p1
	case p2 != "":
		base = p2
	}
	if isLAG && len(lagMembers) > 0 {
		if base != "" {
			return fmt.Sprintf("%s (LAG: %s)", base, strings.Join(lagMembers, ","))
		}
		return fmt.Sprintf("LAG: %s", strings.Join(lagMembers, ","))
	}
	return base
}

func unorderedEntityPair(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + "<->" + b
}

func unorderedPortPair(e1, p1, e2, p2 string) string {
	if e1 > e2 || (e1 == e2 && p1 > p2) {
		e1, e2 = e2, e1
		p1, p2 = p2, p1
	}
	return fmt.Sprintf("%s|%s<->%s|%s", e1, p1, e2, p2)
}

func statusRank(status string) int {
	switch status {
	case "confirmed":
		return 0
	case "pending":
		return 1
	default:
		return 2
	}
}
