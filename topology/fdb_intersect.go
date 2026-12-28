package topology

import (
	"fmt"
	"sort"
)

// fdbAnalysisResult holds links and virtual unmanaged switch proposals derived from FDB set intersection.
type fdbAnalysisResult struct {
	UplinkLinks     []*linkCandidate
	AccessLinks     []*linkCandidate
	VirtualSwitches []VirtualSwitchProposal
}

// analyzeFDBSetIntersection applies cross-switch FDB set intersection to:
//  1. Ignore already-confirmed uplink ports (LLDP/CDP/STP).
//  2. Infer direct switch-to-switch uplinks when LLDP/CDP is disabled.
//  3. Emit FDB-Edge links for access ports (1-2 MACs) and VirtualSwitchProposals
//     when 3+ known endpoints share a single non-uplink access port.
func analyzeFDBSetIntersection(
	resolver *EntityResolver,
	observations []*DeviceObservation,
	confirmedUplinks map[string]map[string]bool, // switchEntityID -> portID -> true
	directSwitchPairs map[string]bool, // unorderedPairKey(swA, swB) -> true
	macToIP map[string]string,
	opts InferenceOptions,
) fdbAnalysisResult {
	res := fdbAnalysisResult{}
	if opts.UnmanagedSwitchMinMACs <= 0 {
		opts.UnmanagedSwitchMinMACs = 3
	}

	// Build switch MAC index & per-(switch, resolvedPort) MAC sets.
	switchMACs := make(map[string]map[string]bool) // switchID -> set of own MACs
	allSwitchMACOwner := make(map[string]string)   // MAC -> switchID
	for eid, ent := range resolver.Entities {
		if !ent.IsNetwork || ent.Unmanaged {
			continue
		}
		if switchMACs[eid] == nil {
			switchMACs[eid] = make(map[string]bool)
		}
		for _, m := range ent.MACs {
			if nm := NormalizeMAC(m); nm != "" {
				switchMACs[eid][nm] = true
				allSwitchMACOwner[nm] = eid
			}
		}
		for _, ch := range ent.ChassisIDs {
			if nm := NormalizeMAC(ch); nm != "" {
				switchMACs[eid][nm] = true
				allSwitchMACOwner[nm] = eid
			}
		}
	}

	// Collect FDB MAC sets per (switchEntityID, resolvedPortID), collapsing LAG members.
	type portFDB struct {
		portID     string
		portName   string
		isLAG      bool
		lagMembers []string
		macs       map[string]bool
		vlans      map[int]bool
	}
	swPorts := make(map[string]map[string]*portFDB) // switchID -> portID -> *portFDB

	for _, obs := range observations {
		if obs == nil || len(obs.FDBEntries) == 0 {
			continue
		}
		srcEnt := resolver.findEntityForObs(obs)
		if srcEnt == nil || !srcEnt.IsNetwork {
			continue
		}
		if swPorts[srcEnt.EntityID] == nil {
			swPorts[srcEnt.EntityID] = make(map[string]*portFDB)
		}
		for _, e := range obs.FDBEntries {
			nm := NormalizeMAC(e.MAC)
			if nm == "" {
				continue
			}
			// Skip self MACs
			if switchMACs[srcEnt.EntityID][nm] {
				continue
			}
			pid, pname, isLAG, lagMembers := ResolvePortOnEntity(srcEnt, e.IfIndex, "", "")
			if pid == "" {
				continue
			}
			pf := swPorts[srcEnt.EntityID][pid]
			if pf == nil {
				pf = &portFDB{
					portID:     pid,
					portName:   pname,
					isLAG:      isLAG,
					lagMembers: lagMembers,
					macs:       make(map[string]bool),
					vlans:      make(map[int]bool),
				}
				swPorts[srcEnt.EntityID][pid] = pf
			}
			pf.macs[nm] = true
			if e.VLAN > 0 {
				pf.vlans[e.VLAN] = true
			}
		}
	}

	if len(swPorts) == 0 {
		return res
	}

	// Track inferred uplinks alongside confirmed uplinks
	uplinkPorts := make(map[string]map[string]bool)
	for swID, pmap := range confirmedUplinks {
		uplinkPorts[swID] = make(map[string]bool, len(pmap))
		for pid, ok := range pmap {
			uplinkPorts[swID][pid] = ok
		}
	}
	markUplink := func(swID, pid string) {
		if uplinkPorts[swID] == nil {
			uplinkPorts[swID] = make(map[string]bool)
		}
		uplinkPorts[swID][pid] = true
	}

	// Compute deterministic list of switch IDs with FDB data
	swIDs := make([]string, 0, len(swPorts))
	for swID := range swPorts {
		swIDs = append(swIDs, swID)
	}
	sort.Strings(swIDs)

	// Step 1: Identify switch-to-switch direct uplinks via FDB set intersection
	// For each pair (A, B) not already directly linked via LLDP/CDP/STP:
	//   A's port pA sees B's MAC (or B's exclusive downstream MACs) AND
	//   B's port pB sees A's MAC (or A's exclusive downstream MACs) AND
	//   no third switch C's MAC lies in both M(A, pA) and M(B, pB) (direct adjacency).
	for i := 0; i < len(swIDs); i++ {
		for j := i + 1; j < len(swIDs); j++ {
			swA, swB := swIDs[i], swIDs[j]
			pairKey := unorderedEntityPair(swA, swB)
			if directSwitchPairs[pairKey] {
				continue
			}

			var bestPA, bestPB *portFDB
			bestScore := -1

			for _, pA := range swPorts[swA] {
				if uplinkPorts[swA][pA.portID] {
					continue
				}
				aSeesB := containsAnyMAC(pA.macs, switchMACs[swB])
				if !aSeesB {
					continue
				}
				for _, pB := range swPorts[swB] {
					if uplinkPorts[swB][pB.portID] {
						continue
					}
					bSeesA := containsAnyMAC(pB.macs, switchMACs[swA])
					if !bSeesA {
						continue
					}

					// Directness check: if another switch C sits between A and B,
					// C's MAC will appear in BOTH M(A, pA) and M(B, pB).
					intermediateSwitch := false
					commonCount := 0
					for mac := range pA.macs {
						if pB.macs[mac] {
							commonCount++
							if owner, isSw := allSwitchMACOwner[mac]; isSw && owner != swA && owner != swB {
								intermediateSwitch = true
								break
							}
						}
					}
					if intermediateSwitch {
						continue
					}

					// Prefer pairs with minimal intersection (disjoint MAC worlds across a direct trunk)
					score := 1000 - commonCount
					if score > bestScore {
						bestScore = score
						bestPA = pA
						bestPB = pB
					}
				}
			}

			if bestPA != nil && bestPB != nil {
				markUplink(swA, bestPA.portID)
				markUplink(swB, bestPB.portID)
				directSwitchPairs[pairKey] = true

				cand := &linkCandidate{
					EntityID1:  swA,
					PortID1:    bestPA.portID,
					PortName1:  bestPA.portName,
					EntityID2:  swB,
					PortID2:    bestPB.portID,
					PortName2:  bestPB.portName,
					Layer:      "L2",
					IsLAG:      bestPA.isLAG || bestPB.isLAG,
					LAGMembers: mergeStringSlices(bestPA.lagMembers, bestPB.lagMembers),
					Evidences: []LinkEvidence{
						{
							Protocol:   "FDB-Intersect",
							Score:      75,
							Layer:      "L2",
							Detail:     fmt.Sprintf("%s <-> %s (mutual FDB)", bestPA.portName, bestPB.portName),
							ObservedBy: swA,
						},
					},
				}
				res.UplinkLinks = append(res.UplinkLinks, cand)
			}
		}
	}

	// Also mark any port learning another known switch's MAC as a transit/uplink port
	// so endpoints behind that switch are never directly attached to this transit port.
	for _, swID := range swIDs {
		for _, pf := range swPorts[swID] {
			if uplinkPorts[swID][pf.portID] {
				continue
			}
			for mac := range pf.macs {
				if owner, isSw := allSwitchMACOwner[mac]; isSw && owner != swID {
					markUplink(swID, pf.portID)
					break
				}
			}
		}
	}

	// Step 2: Process non-uplink access ports -> FDB-Edge or Virtual Unmanaged Switch proposal
	for _, swID := range swIDs {
		swEnt := resolver.Entities[swID]
		portIDs := make([]string, 0, len(swPorts[swID]))
		for pid := range swPorts[swID] {
			portIDs = append(portIDs, pid)
		}
		sort.Strings(portIDs)

		for _, pid := range portIDs {
			pf := swPorts[swID][pid]
			if uplinkPorts[swID][pid] {
				continue
			}

			// Resolve known end-host entities learned on this port
			hostSet := make(map[string]*Entity)
			for mac := range pf.macs {
				if _, isSw := allSwitchMACOwner[mac]; isSw {
					continue
				}
				host := resolver.ResolveNeighborEntity("", macToIP[mac], mac, "", false)
				if host == nil || host.IsNetwork || host.EntityID == swID {
					continue
				}
				hostSet[host.EntityID] = host
			}

			if len(hostSet) == 0 {
				continue
			}

			hostIDs := make([]string, 0, len(hostSet))
			for hid := range hostSet {
				hostIDs = append(hostIDs, hid)
			}
			sort.Strings(hostIDs)

			totalMACs := len(pf.macs)
			if totalMACs <= 2 {
				// Clean edge access port (single host or IP phone + PC)
				for _, hid := range hostIDs {
					res.AccessLinks = append(res.AccessLinks, &linkCandidate{
						EntityID1:  swID,
						PortID1:    pf.portID,
						PortName1:  pf.portName,
						EntityID2:  hid,
						PortID2:    "",
						Layer:      "L2",
						IsLAG:      pf.isLAG,
						LAGMembers: pf.lagMembers,
						Evidences: []LinkEvidence{
							{
								Protocol:   "FDB-Edge",
								Score:      72,
								Layer:      "L2",
								Detail:     fmt.Sprintf("%s (%d MAC)", pf.portName, totalMACs),
								ObservedBy: swID,
							},
						},
					})
				}
			} else {
				// Multiple MACs on a non-uplink access port -> infer virtual unmanaged switch if enough known hosts
				if len(hostIDs) >= opts.UnmanagedSwitchMinMACs {
					swName := swID
					if swEnt != nil && swEnt.Name != "" {
						swName = swEnt.Name
					}
					pLabel := pf.portName
					if pLabel == "" {
						pLabel = pf.portID
					}
					res.VirtualSwitches = append(res.VirtualSwitches, VirtualSwitchProposal{
						SuggestedID:       fmt.Sprintf("UNMANAGED:%s:%s", swID, pf.portID),
						Name:              fmt.Sprintf("Unmanaged Hub (%s:%s)", swName, pLabel),
						UplinkEntityID:    swID,
						UplinkPortID:      pf.portID,
						UplinkPortName:    pLabel,
						DownstreamNodeIDs: hostIDs,
						MACCount:          totalMACs,
						Confidence:        55,
					})
				}
				// Also emit low-confidence heuristic candidates (suppressed automatically if a confirmed link exists)
				for _, hid := range hostIDs {
					res.AccessLinks = append(res.AccessLinks, &linkCandidate{
						EntityID1:  swID,
						PortID1:    pf.portID,
						PortName1:  pf.portName,
						EntityID2:  hid,
						PortID2:    "",
						Layer:      "L2",
						IsLAG:      pf.isLAG,
						LAGMembers: pf.lagMembers,
						Evidences: []LinkEvidence{
							{
								Protocol:   "FDB-Heuristic",
								Score:      40,
								Layer:      "L2",
								Detail:     fmt.Sprintf("%s (%d MACs)", pf.portName, totalMACs),
								ObservedBy: swID,
							},
						},
					})
				}
			}
		}
	}

	return res
}

func containsAnyMAC(haystack, needles map[string]bool) bool {
	for m := range needles {
		if haystack[m] {
			return true
		}
	}
	return false
}
