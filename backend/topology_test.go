package backend

import (
	"encoding/json"
	"testing"

	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/topology"
)

func TestMIBSymbolsLoaded(t *testing.T) {
	// Initialize or check MIBDB has loaded our topology symbols
	symbols := []string{
		"dot1dBaseBridgeAddress",
		"dot1dBasePortIfIndex",
		"dot1dStpDesignatedRoot",
		"dot1dStpPortTable",
		"dot1dStpPortDesignatedBridge",
		"dot1dStpPortDesignatedPort",
		"dot1dTpFdbTable",
		"dot1dTpFdbPort",
		"dot1qTpFdbTable",
		"dot1qTpFdbPort",
		"cdpCacheEntry",
		"cdpCacheDeviceId",
		"cdpCacheAddress",
		"cdpCacheDevicePort",
		"lldpRemoteSystemsData",
		"lldpRemManAddrTable",
		"entPhysicalSerialNum",
		"dot3adAggPortAttachedAggID",
		"ospfNbrTable",
		"bgpPeerTable",
		"ipNetToPhysicalTable",
		"ifStackStatus",
		"vtpVlanState",
	}

	for _, s := range symbols {
		oid := datastore.MIBDB.NameToOID(s)
		if oid == "" || oid == s {
			t.Errorf("MIB symbol %s was not resolved to an OID", s)
		}
	}
}

func TestNeighborLineEntJSON(t *testing.T) {
	line := NeighborLineEnt{
		LineEnt: datastore.LineEnt{
			ID:         "L1",
			NodeID1:    "NET:N1",
			PollingID1: "P1",
			NodeID2:    "NODE:N2",
			PollingID2: "P2",
			Width:      2,
		},
		Confidence: "strict",
		Reason:     "LLDP",
	}

	data, err := json.Marshal(line)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var parsed NeighborLineEnt
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if parsed.NodeID1 != "NET:N1" || parsed.Confidence != "strict" || parsed.Reason != "LLDP" {
		t.Errorf("unmarshaled line mismatch: %+v", parsed)
	}
}

func TestHasNeighborLine(t *testing.T) {
	lines := []NeighborLineEnt{
		{
			LineEnt: datastore.LineEnt{
				NodeID1:    "A",
				PollingID1: "1",
				NodeID2:    "B",
				PollingID2: "2",
			},
			Confidence: "strict",
		},
	}

	// Forward match
	match1 := &datastore.LineEnt{
		NodeID1:    "A",
		PollingID1: "1",
		NodeID2:    "B",
		PollingID2: "2",
	}
	if !hasNeighborLine(lines, match1) {
		t.Errorf("expected hasNeighborLine to return true for exact match")
	}

	// Reverse match
	match2 := &datastore.LineEnt{
		NodeID1:    "B",
		PollingID1: "2",
		NodeID2:    "A",
		PollingID2: "1",
	}
	if !hasNeighborLine(lines, match2) {
		t.Errorf("expected hasNeighborLine to return true for reversed match")
	}

	// No match
	noMatch := &datastore.LineEnt{
		NodeID1:    "A",
		PollingID1: "1",
		NodeID2:    "C",
		PollingID2: "3",
	}
	if hasNeighborLine(lines, noMatch) {
		t.Errorf("expected hasNeighborLine to return false for non-matching line")
	}
}

func TestAutoConnectLinesNone(t *testing.T) {
	strict, spec, err := AutoConnectLines(datastore.AutoLineNone)
	if err != nil {
		t.Errorf("unexpected error on AutoLineNone: %v", err)
	}
	if strict != 0 || spec != 0 {
		t.Errorf("expected 0 lines connected for AutoLineNone, got %d, %d", strict, spec)
	}
}

func TestApplyAutoConnectProtectsManualAndRejectedLines(t *testing.T) {
	_, cleanup := setupTestDB(t)
	defer cleanup()

	sw := &datastore.NetworkEnt{
		Name: "SW1",
		IP:   "192.168.1.2",
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "Gi1", Index: "1"},
			{ID: "p2", Name: "Gi2", Index: "2"},
			{ID: "p3", Name: "Gi3", Index: "3"},
		},
	}
	_ = datastore.AddNetwork(sw)
	n1 := &datastore.NodeEnt{Name: "ManualHost", IP: "192.168.1.10"}
	n2 := &datastore.NodeEnt{Name: "PendingHost", IP: "192.168.1.11"}
	n3 := &datastore.NodeEnt{Name: "RejectedHost", IP: "192.168.1.12"}
	_ = datastore.AddNode(n1)
	_ = datastore.AddNode(n2)
	_ = datastore.AddNode(n3)

	// Existing manual line (Auto=false) must never be modified
	manual := &datastore.LineEnt{
		NodeID1:    "NET:" + sw.ID,
		PollingID1: "p1",
		NodeID2:    n1.ID,
		Info:       "ManualLabel",
		Auto:       false,
	}
	_ = datastore.AddLine(manual)

	// Existing auto pending line should be upgraded to confirmed
	pending := &datastore.LineEnt{
		NodeID1:    "NET:" + sw.ID,
		PollingID1: "",
		NodeID2:    n2.ID,
		Info:       "ARP",
		Auto:       true,
		Status:     "pending",
		Score:      60,
	}
	_ = datastore.AddLine(pending)

	// Existing rejected line must never be re-added
	rejected := &datastore.LineEnt{
		NodeID1:    "NET:" + sw.ID,
		PollingID1: "p3",
		NodeID2:    n3.ID,
		Auto:       true,
		Status:     "rejected",
	}
	_ = datastore.AddLine(rejected)

	res := &topology.InferenceResult{
		Links: []topology.InferredLink{
			{EntityID1: "NET:" + sw.ID, PortID1: "p1", EntityID2: n1.ID, Confidence: 100, Status: "confirmed", Layer: "L2", Reason: "LLDP-Bidir"},
			{EntityID1: "NET:" + sw.ID, PortID1: "p2", EntityID2: n2.ID, Confidence: 100, Status: "confirmed", Layer: "L2", Reason: "LLDP-Bidir"},
			{EntityID1: "NET:" + sw.ID, PortID1: "p3", EntityID2: n3.ID, Confidence: 90, Status: "confirmed", Layer: "L2", Reason: "LLDP-Unidir"},
		},
	}

	strict, _ := applyAutoConnectResult(res, datastore.AutoLineStrict)
	if strict != 1 {
		t.Errorf("expected 1 upgraded strict line, got %d", strict)
	}
	if got := datastore.GetLine(manual.ID); got.Info != "ManualLabel" || got.Auto {
		t.Errorf("manual line was altered: %+v", got)
	}
	if got := datastore.GetLine(pending.ID); got.Status != "confirmed" || got.PollingID1 != "p2" || got.Score != 100 {
		t.Errorf("pending line was not upgraded cleanly: %+v", got)
	}
	if got := datastore.GetLine(rejected.ID); got.Status != "rejected" {
		t.Errorf("rejected line should stay rejected: %+v", got)
	}

	// Test ApproveLine and RejectLine helpers
	pLine := &datastore.LineEnt{NodeID1: n1.ID, NodeID2: n2.ID, Auto: true, Status: "pending", Score: 55}
	_ = datastore.AddLine(pLine)
	if err := ApproveLine(pLine.ID); err != nil {
		t.Fatalf("ApproveLine err=%v", err)
	}
	if got := datastore.GetLine(pLine.ID); got.Status != "confirmed" || got.Auto {
		t.Errorf("expected approved line to become protected confirmed, got %+v", got)
	}

	rLine := &datastore.LineEnt{NodeID1: n2.ID, NodeID2: n3.ID, Auto: true, Status: "pending", Score: 40}
	_ = datastore.AddLine(rLine)
	if err := RejectLine(rLine.ID); err != nil {
		t.Fatalf("RejectLine err=%v", err)
	}
	if got := datastore.GetLine(rLine.ID); got == nil || got.Status != "rejected" {
		t.Errorf("expected rejected line to be preserved with status='rejected', got %+v", got)
	}
}
