package topology

import (
	"testing"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func TestNormalizePortNameAndMAC(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"GigabitEthernet0/1", "gi0/1"},
		{"Gi 0/1", "gi0/1"},
		{"GE0/1", "gi0/1"},
		{"TenGigabitEthernet1/0/24", "te1/0/24"},
		{"Port-channel1", "po1"},
		{"PortChannel 1", "po1"},
		{"FastEthernet0/24", "fa0/24"},
		{"ge-0/0/1.0", "gi0/0/1"},
		{"LAN1", "lan1"},
	}
	for _, tc := range cases {
		if got := NormalizePortName(tc.in); got != tc.want {
			t.Errorf("NormalizePortName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	macCases := []struct {
		in   string
		want string
	}{
		{"aa-bb-cc-dd-ee-ff", "AA:BB:CC:DD:EE:FF"},
		{"aabb.ccdd.eeff", "AA:BB:CC:DD:EE:FF"},
		{"0:1a:2b:3:4:5", "00:1A:2B:03:04:05"},
		{"00:00:00:00:00:00", ""},
		{"ff:ff:ff:ff:ff:ff", ""},
	}
	for _, tc := range macCases {
		if got := NormalizeMAC(tc.in); got != tc.want {
			t.Errorf("NormalizeMAC(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestBidirectionalLLDPAndPortNormalization(t *testing.T) {
	swA := &datastore.NetworkEnt{
		ID:       "SWA",
		Name:     "Core-SW1",
		IP:       "192.168.1.2",
		SystemID: "AA:AA:AA:00:00:01",
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "GigabitEthernet0/1", Index: "1"},
			{ID: "p2", Name: "GigabitEthernet0/2", Index: "2"},
		},
	}
	swB := &datastore.NetworkEnt{
		ID:       "SWB",
		Name:     "Access-SW2",
		IP:       "192.168.1.3",
		SystemID: "BB:BB:BB:00:00:02",
		Ports: []datastore.PortEnt{
			{ID: "p24", Name: "Gi0/24", Index: "24"},
		},
	}
	swC := &datastore.NetworkEnt{
		ID:       "SWC",
		Name:     "Edge-SW3",
		IP:       "192.168.1.4",
		SystemID: "CC:CC:CC:00:00:03",
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "GE1", Index: "1"},
		},
	}

	obs := []*DeviceObservation{
		{
			TargetID:  "NET:SWA",
			TargetIP:  "192.168.1.2",
			ChassisID: "aa:aa:aa:00:00:01",
			LLDPNeighbors: []NeighborObs{
				{
					Protocol:       "LLDP",
					LocalIfIndex:   1,
					RemoteChassis:  "bb-bb-bb-00-00-02",
					RemotePortName: "GigabitEthernet0/24", // normalized to match "Gi0/24"
				},
				{
					Protocol:       "LLDP",
					LocalIfIndex:   2,
					RemoteChassis:  "CC:CC:CC:00:00:03",
					RemotePortName: "GigabitEthernet1", // unidirectional (SWC didn't report back)
				},
			},
		},
		{
			TargetID:  "NET:SWB",
			TargetIP:  "192.168.1.3",
			ChassisID: "bb:bb:bb:00:00:02",
			LLDPNeighbors: []NeighborObs{
				{
					Protocol:       "LLDP",
					LocalIfIndex:   24,
					RemoteChassis:  "AA:AA:AA:00:00:01",
					RemotePortName: "Gi0/1", // normalized to match "GigabitEthernet0/1"
				},
			},
		},
	}

	engine := NewGraphEngine(DefaultInferenceOptions())
	res := engine.Infer([]*datastore.NetworkEnt{swA, swB, swC}, nil, nil, obs)

	if len(res.Links) != 2 {
		t.Fatalf("expected 2 links, got %d: %+v", len(res.Links), res.Links)
	}

	// First link must be bidirectional SWA <-> SWB with score 100 and exact PortEnt IDs
	bidir := res.Links[0]
	if bidir.Confidence != 100 || bidir.Status != "confirmed" || bidir.Evidences[0].Protocol != "LLDP-Bidir" {
		t.Errorf("expected LLDP-Bidir score 100, got %+v", bidir)
	}
	if bidir.PortID1 != "p1" || bidir.PortID2 != "p24" {
		t.Errorf("expected normalized port IDs p1 <-> p24, got %s <-> %s", bidir.PortID1, bidir.PortID2)
	}

	// Second link must be unidirectional SWA -> SWC with score 80
	unidir := res.Links[1]
	if unidir.Confidence != 80 || unidir.Evidences[0].Protocol != "LLDP-Unidir" {
		t.Errorf("expected LLDP-Unidir score 80, got %+v", unidir)
	}
}

func TestLAGAggregationCollapsesDualLinks(t *testing.T) {
	swA := &datastore.NetworkEnt{
		ID:       "SWA",
		Name:     "SW-A",
		IP:       "10.0.0.1",
		SystemID: "AA:00:00:00:00:01",
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "Gi0/1", Index: "1"},
			{ID: "p2", Name: "Gi0/2", Index: "2"},
			{ID: "po1", Name: "Port-channel1", Index: "100", IsLAG: true},
		},
	}
	swB := &datastore.NetworkEnt{
		ID:       "SWB",
		Name:     "SW-B",
		IP:       "10.0.0.2",
		SystemID: "BB:00:00:00:00:02",
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "Gi0/1", Index: "1"},
			{ID: "p2", Name: "Gi0/2", Index: "2"},
			{ID: "po1", Name: "Port-channel1", Index: "100", IsLAG: true},
		},
	}

	obs := []*DeviceObservation{
		{
			TargetID:  "NET:SWA",
			TargetIP:  "10.0.0.1",
			ChassisID: "AA:00:00:00:00:01",
			Interfaces: []InterfaceObs{
				{IfIndex: 1, Name: "Gi0/1"},
				{IfIndex: 2, Name: "Gi0/2"},
				{IfIndex: 100, Name: "Port-channel1", IsLAG: true},
			},
			LAGMembers: map[int]int{1: 100, 2: 100},
			LLDPNeighbors: []NeighborObs{
				{Protocol: "LLDP", LocalIfIndex: 1, RemoteChassis: "BB:00:00:00:00:02", RemotePortName: "Gi0/1"},
				{Protocol: "LLDP", LocalIfIndex: 2, RemoteChassis: "BB:00:00:00:00:02", RemotePortName: "Gi0/2"},
			},
		},
		{
			TargetID:  "NET:SWB",
			TargetIP:  "10.0.0.2",
			ChassisID: "BB:00:00:00:00:02",
			Interfaces: []InterfaceObs{
				{IfIndex: 1, Name: "Gi0/1"},
				{IfIndex: 2, Name: "Gi0/2"},
				{IfIndex: 100, Name: "Port-channel1", IsLAG: true},
			},
			LAGMembers: map[int]int{1: 100, 2: 100},
			LLDPNeighbors: []NeighborObs{
				{Protocol: "LLDP", LocalIfIndex: 1, RemoteChassis: "AA:00:00:00:00:01", RemotePortName: "Gi0/1"},
				{Protocol: "LLDP", LocalIfIndex: 2, RemoteChassis: "AA:00:00:00:00:01", RemotePortName: "Gi0/2"},
			},
		},
	}

	res := NewGraphEngine(DefaultInferenceOptions()).Infer([]*datastore.NetworkEnt{swA, swB}, nil, nil, obs)
	if len(res.Links) != 1 {
		t.Fatalf("expected 1 collapsed LAG link, got %d: %+v", len(res.Links), res.Links)
	}
	lk := res.Links[0]
	if !lk.IsLAG || lk.PortID1 != "po1" || lk.PortID2 != "po1" {
		t.Errorf("expected LAG link on po1 <-> po1, got %+v", lk)
	}
	if len(lk.LAGMembers) != 2 {
		t.Errorf("expected 2 LAG member names, got %+v", lk.LAGMembers)
	}
}

func TestMultiHomedEntityResolutionDetectsDuplicates(t *testing.T) {
	r1 := &datastore.NodeEnt{ID: "N1", Name: "CoreRouter-VLAN10", IP: "10.0.10.1", SerialNumber: "FTX1234ABCD"}
	r2 := &datastore.NodeEnt{ID: "N2", Name: "CoreRouter-VLAN20", IP: "10.0.20.1"}

	obs := []*DeviceObservation{
		{
			TargetID:      "N1",
			TargetIP:      "10.0.10.1",
			SysName:       "CoreRouter",
			SerialNumbers: []string{"FTX1234ABCD"},
			IPAddresses:   []string{"10.0.10.1", "10.0.20.1"},
			IPForwarding:  true,
		},
	}

	res := NewGraphEngine(DefaultInferenceOptions()).Infer(nil, []*datastore.NodeEnt{r1, r2}, nil, obs)
	if len(res.DuplicateNodes) != 1 {
		t.Fatalf("expected 1 duplicate node proposal, got %+v", res.DuplicateNodes)
	}
	if res.DuplicateNodes[0].PrimaryEntityID != "N1" || len(res.DuplicateNodes[0].DuplicateIDs) != 1 || res.DuplicateNodes[0].DuplicateIDs[0] != "N2" {
		t.Errorf("unexpected duplicate proposal: %+v", res.DuplicateNodes[0])
	}
	if res.Entities["N1"].Role != "router" {
		t.Errorf("expected structured role 'router', got %q", res.Entities["N1"].Role)
	}
}

func TestFDBSetIntersectionUplinkAndUnmanagedSwitch(t *testing.T) {
	swA := &datastore.NetworkEnt{
		ID:       "SWA",
		Name:     "CoreSW",
		IP:       "192.168.1.2",
		SystemID: "AA:AA:AA:00:00:01",
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "Gi1", Index: "1"}, // uplink to SWB (no LLDP)
			{ID: "p2", Name: "Gi2", Index: "2"}, // edge port -> Host1
		},
	}
	swB := &datastore.NetworkEnt{
		ID:       "SWB",
		Name:     "FloorSW",
		IP:       "192.168.1.3",
		SystemID: "BB:BB:BB:00:00:02",
		Ports: []datastore.PortEnt{
			{ID: "p24", Name: "Gi24", Index: "24"}, // uplink to SWA
			{ID: "p5", Name: "Gi5", Index: "5"},    // unmanaged hub with 3 hosts
		},
	}
	nodes := []*datastore.NodeEnt{
		{ID: "H1", Name: "Server1", IP: "192.168.1.10", MAC: "11:11:11:00:00:01"},
		{ID: "H2", Name: "PC1", IP: "192.168.1.11", MAC: "22:22:22:00:00:01"},
		{ID: "H3", Name: "PC2", IP: "192.168.1.12", MAC: "22:22:22:00:00:02"},
		{ID: "H4", Name: "PC3", IP: "192.168.1.13", MAC: "22:22:22:00:00:03"},
	}

	obs := []*DeviceObservation{
		{
			TargetID: "NET:SWA",
			TargetIP: "192.168.1.2",
			FDBEntries: []FDBObs{
				// Port 1 sees SWB + H2, H3, H4 (behind SWB)
				{IfIndex: 1, MAC: "BB:BB:BB:00:00:02"},
				{IfIndex: 1, MAC: "22:22:22:00:00:01"},
				{IfIndex: 1, MAC: "22:22:22:00:00:02"},
				{IfIndex: 1, MAC: "22:22:22:00:00:03"},
				// Port 2 sees only H1
				{IfIndex: 2, MAC: "11:11:11:00:00:01"},
			},
		},
		{
			TargetID: "NET:SWB",
			TargetIP: "192.168.1.3",
			FDBEntries: []FDBObs{
				// Port 24 sees SWA + H1 (behind SWA)
				{IfIndex: 24, MAC: "AA:AA:AA:00:00:01"},
				{IfIndex: 24, MAC: "11:11:11:00:00:01"},
				// Port 5 sees H2, H3, H4 behind an unmanaged desk hub
				{IfIndex: 5, MAC: "22:22:22:00:00:01"},
				{IfIndex: 5, MAC: "22:22:22:00:00:02"},
				{IfIndex: 5, MAC: "22:22:22:00:00:03"},
			},
		},
	}

	res := NewGraphEngine(DefaultInferenceOptions()).Infer([]*datastore.NetworkEnt{swA, swB}, nodes, nil, obs)

	// Verify SWA:p1 <-> SWB:p24 inferred via FDB-Intersect
	foundUplink := false
	foundH1Edge := false
	for _, lk := range res.Links {
		if (lk.EntityID1 == "NET:SWA" && lk.EntityID2 == "NET:SWB") || (lk.EntityID1 == "NET:SWB" && lk.EntityID2 == "NET:SWA") {
			if lk.Evidences[0].Protocol == "FDB-Intersect" && lk.Status == "confirmed" {
				foundUplink = true
			}
		}
		if (lk.EntityID1 == "NET:SWA" && lk.EntityID2 == "H1") || (lk.EntityID1 == "H1" && lk.EntityID2 == "NET:SWA") {
			if lk.Evidences[0].Protocol == "FDB-Edge" && lk.Status == "confirmed" {
				foundH1Edge = true
			}
		}
		// H2/H3/H4 must NOT be attached to SWA (because SWA:p1 is an uplink)
		if (lk.EntityID1 == "NET:SWA" && (lk.EntityID2 == "H2" || lk.EntityID2 == "H3" || lk.EntityID2 == "H4")) ||
			(lk.EntityID2 == "NET:SWA" && (lk.EntityID1 == "H2" || lk.EntityID1 == "H3" || lk.EntityID1 == "H4")) {
			t.Errorf("downstream host should not connect to uplink port on SWA: %+v", lk)
		}
	}
	if !foundUplink {
		t.Fatalf("expected FDB-Intersect uplink between SWA and SWB, links=%+v", res.Links)
	}
	if !foundH1Edge {
		t.Fatalf("expected FDB-Edge link between SWA and H1, links=%+v", res.Links)
	}
	if len(res.VirtualSwitches) != 1 {
		t.Fatalf("expected 1 virtual unmanaged switch proposal on SWB:p5, got %+v", res.VirtualSwitches)
	}
	if res.VirtualSwitches[0].UplinkEntityID != "NET:SWB" || res.VirtualSwitches[0].UplinkPortID != "p5" || len(res.VirtualSwitches[0].DownstreamNodeIDs) != 3 {
		t.Errorf("unexpected virtual switch proposal: %+v", res.VirtualSwitches[0])
	}
}

func TestConflictSuppressionAndRejectedProtection(t *testing.T) {
	swA := &datastore.NetworkEnt{
		ID:       "SWA",
		Name:     "SW-A",
		IP:       "192.168.1.2",
		SystemID: "AA:AA:AA:00:00:01",
		Ports:    []datastore.PortEnt{{ID: "p1", Name: "Gi1", Index: "1"}},
	}
	swB := &datastore.NetworkEnt{
		ID:       "SWB",
		Name:     "SW-B",
		IP:       "192.168.1.3",
		SystemID: "BB:BB:BB:00:00:02",
		Ports:    []datastore.PortEnt{{ID: "p1", Name: "Gi1", Index: "1"}},
	}
	host := &datastore.NodeEnt{ID: "H1", Name: "Host1", IP: "192.168.1.50", MAC: "11:22:33:44:55:66"}
	router2 := &datastore.NodeEnt{ID: "R2", Name: "Router2", IP: "10.10.10.2"}
	router1 := &datastore.NodeEnt{ID: "R1", Name: "Router1", IP: "10.10.10.1"}

	existing := []ExistingLineInfo{
		{ID: "L_REJ", NodeID1: "R1", NodeID2: "R2", Auto: true, Status: "rejected"},
	}

	obs := []*DeviceObservation{
		{
			TargetID: "NET:SWA",
			TargetIP: "192.168.1.2",
			LLDPNeighbors: []NeighborObs{
				{Protocol: "LLDP", LocalIfIndex: 1, RemoteIP: "192.168.1.50", RemoteChassis: "11:22:33:44:55:66"},
			},
		},
		{
			TargetID: "NET:SWB",
			TargetIP: "192.168.1.3",
			ARPNDPNeighbors: []ARPNDPObs{
				// Low-confidence ARP from another switch should be suppressed because H1 has LLDP on SWA
				{IfIndex: 1, IP: "192.168.1.50", MAC: "11:22:33:44:55:66"},
			},
		},
		{
			TargetID: "R1",
			TargetIP: "10.10.10.1",
			L3Neighbors: []L3NeighborObs{
				// Rejected link must never reappear
				{Protocol: "OSPF", RemoteIP: "10.10.10.2", State: "full"},
			},
		},
	}

	res := NewGraphEngine(DefaultInferenceOptions()).Infer([]*datastore.NetworkEnt{swA, swB}, []*datastore.NodeEnt{host, router1, router2}, existing, obs)
	if len(res.Links) != 1 {
		t.Fatalf("expected only 1 confirmed LLDP link (ARP suppressed, OSPF rejected), got %d: %+v", len(res.Links), res.Links)
	}
	if res.Links[0].EntityID1 != "H1" && res.Links[0].EntityID2 != "H1" {
		t.Errorf("unexpected remaining link: %+v", res.Links[0])
	}
}

func TestSharedBridgeMACDoesNotCrossMergeSwitches(t *testing.T) {
	sw1 := &datastore.NetworkEnt{ID: "SW1", Name: "SW-CORE1", IP: "10.100.10.11"}
	sw2 := &datastore.NetworkEnt{ID: "SW2", Name: "SW-DIST-IOS", IP: "10.100.10.12"}
	obs := []*DeviceObservation{
		{
			TargetID:     "NET:SW1",
			TargetIP:     "10.100.10.11",
			SysName:      "SW-CORE1",
			ChassisID:    "50:00:00:04:00:00",
			IPAddresses:  []string{"10.100.10.11"},
			MACAddresses: []string{"CC:CC:00:00:00:02", "50:00:00:04:00:00"},
		},
		{
			TargetID:     "NET:SW2",
			TargetIP:     "10.100.10.12",
			SysName:      "SW-DIST-IOS",
			ChassisID:    "50:00:00:05:00:00",
			IPAddresses:  []string{"10.100.10.12"},
			MACAddresses: []string{"CC:CC:00:00:00:02", "50:00:00:05:00:00"},
		},
	}
	resolver := NewEntityResolver([]*datastore.NetworkEnt{sw1, sw2}, nil, obs)
	if len(resolver.AliasToEntity) != 0 {
		t.Fatalf("expected no cross-device merge on shared bridge MAC, got aliases=%+v", resolver.AliasToEntity)
	}
	if !resolver.SharedMACs["CC:CC:00:00:00:02"] {
		t.Errorf("expected CC:CC:00:00:00:02 to be flagged as shared MAC")
	}
	if len(resolver.Entities["NET:SW1"].AltIPs) != 0 || len(resolver.Entities["NET:SW2"].AltIPs) != 0 {
		t.Errorf("expected isolated AltIPs, got SW1=%v SW2=%v",
			resolver.Entities["NET:SW1"].AltIPs, resolver.Entities["NET:SW2"].AltIPs)
	}
}

func TestInferStructuredRolePrefersSwitchOverIPForwarding(t *testing.T) {
	swObs := &DeviceObservation{
		Capabilities:  []string{"router"},
		IPForwarding:  true,
		STPRootBridge: "50:00:00:04:00:00",
		STPNeighbors:  []STPNeighborObs{{LocalIfIndex: 1, DesignatedBridge: "50:00:00:04:00:00"}},
	}
	if got := inferStructuredRole(swObs); got != "switch" {
		t.Errorf("expected L2/L3 switch with STP to be classified as switch, got %q", got)
	}
	rtrObs := &DeviceObservation{
		Capabilities: []string{"router"},
		IPForwarding: true,
		L3Neighbors:  []L3NeighborObs{{Protocol: "OSPF", RemoteIP: "10.100.1.2", State: "full"}},
	}
	if got := inferStructuredRole(rtrObs); got != "router" {
		t.Errorf("expected OSPF router to be classified as router, got %q", got)
	}
	invalid := FindInvalidCIDRs([]string{"10.100.0.0./16", "192.168.1.241/32"})
	if len(invalid) != 1 || invalid[0] != "10.100.0.0./16" {
		t.Errorf("expected [10.100.0.0./16] invalid, got %v", invalid)
	}
}
