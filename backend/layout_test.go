package backend

import (
	"context"
	"math"
	"os"
	"sync"
	"testing"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func clearTestMapEntities() {
	var lineIDs []string
	datastore.ForEachLines(func(l *datastore.LineEnt) bool {
		lineIDs = append(lineIDs, l.ID)
		return true
	})
	for _, id := range lineIDs {
		_ = datastore.DeleteLine(id)
	}
	var netIDs []string
	datastore.ForEachNetworks(func(n *datastore.NetworkEnt) bool {
		netIDs = append(netIDs, n.ID)
		return true
	})
	for _, id := range netIDs {
		_ = datastore.DeleteNetwork(id)
	}
	var nodeIDs []string
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		nodeIDs = append(nodeIDs, n.ID)
		return true
	})
	for _, id := range nodeIDs {
		_ = datastore.DeleteNode(id)
	}
}

func setupTestDB(t *testing.T) (context.CancelFunc, func()) {
	ctx, cancel := context.WithCancel(context.Background())
	td, err := os.MkdirTemp("", "twsnmpfk_layout_test")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)
	clearTestMapEntities()

	cleanup := func() {
		clearTestMapEntities()
		cancel()
		os.RemoveAll(td)
	}
	return cancel, cleanup
}

func TestLayoutHierarchical(t *testing.T) {
	_, cleanup := setupTestDB(t)
	defer cleanup()

	// Add Gateway
	gw := &datastore.NodeEnt{
		Name: "Gateway",
		IP:   "192.168.1.1",
		Icon: "router",
		X:    10,
		Y:    10,
	}
	_ = datastore.AddNode(gw)

	// Add Switch
	sw := &datastore.NetworkEnt{
		Name: "CoreSwitch",
		IP:   "192.168.1.2",
		X:    20,
		Y:    20,
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "port1", X: 0, Y: 0},
			{ID: "p2", Name: "port2", X: 1, Y: 0},
		},
	}
	_ = datastore.AddNetwork(sw)

	// Add Connected Node 1
	n1 := &datastore.NodeEnt{
		Name: "Server1",
		IP:   "192.168.1.10",
		Icon: "server",
		X:    30,
		Y:    30,
	}
	_ = datastore.AddNode(n1)

	// Add Connected Node 2
	n2 := &datastore.NodeEnt{
		Name: "PC1",
		IP:   "192.168.1.50",
		Icon: "desktop",
		X:    40,
		Y:    40,
	}
	_ = datastore.AddNode(n2)

	// Connect lines
	_ = datastore.AddLine(&datastore.LineEnt{
		NodeID1:    "NET:" + sw.ID,
		PollingID1: "p1",
		NodeID2:    n1.ID,
	})
	_ = datastore.AddLine(&datastore.LineEnt{
		NodeID1:    "NET:" + sw.ID,
		PollingID1: "p2",
		NodeID2:    n2.ID,
	})

	// Run Hierarchical Layout
	count, err := OptimizeLayout(datastore.AutoLayoutHierarchical)
	if err != nil {
		t.Fatalf("OptimizeLayout error: %v", err)
	}
	if count < 4 {
		t.Fatalf("expected at least 4 items laid out, got %d", count)
	}

	// Verify Gateway is at Layer 0 (Y=100)
	savedGW := datastore.GetNode(gw.ID)
	if savedGW.Y != 100 {
		t.Errorf("expected gateway Y=100, got %d", savedGW.Y)
	}

	// Verify Switch is at Layer 1 (Y=280)
	savedSW := datastore.GetNetwork(sw.ID)
	if savedSW.Y != 280 {
		t.Errorf("expected switch Y=280, got %d", savedSW.Y)
	}

	// Verify n1 and n2 are positioned below the switch (Y > savedSW.Y)
	savedN1 := datastore.GetNode(n1.ID)
	savedN2 := datastore.GetNode(n2.ID)
	if savedN1.Y <= savedSW.Y || savedN2.Y <= savedSW.Y {
		t.Errorf("expected connected nodes below switch Y=%d, got n1.Y=%d, n2.Y=%d", savedSW.Y, savedN1.Y, savedN2.Y)
	}

	// Verify Undo
	if !HasUndoLayout() {
		t.Fatal("expected HasUndoLayout to be true")
	}

	restored, err := UndoLayout()
	if err != nil {
		t.Fatalf("UndoLayout error: %v", err)
	}
	if restored == 0 {
		t.Errorf("expected items restored, got 0")
	}

	// Verify positions restored to initial values
	restoredGW := datastore.GetNode(gw.ID)
	if restoredGW.X != 10 || restoredGW.Y != 10 {
		t.Errorf("expected restored GW at (10, 10), got (%d, %d)", restoredGW.X, restoredGW.Y)
	}
}

func TestLayoutClusterAndCategorized(t *testing.T) {
	_, cleanup := setupTestDB(t)
	defer cleanup()

	sw := &datastore.NetworkEnt{
		Name: "Switch1",
		IP:   "192.168.1.2",
		X:    0,
		Y:    0,
	}
	_ = datastore.AddNetwork(sw)

	n1 := &datastore.NodeEnt{
		Name: "PC1",
		IP:   "192.168.1.10",
		Icon: "windows",
		X:    0,
		Y:    0,
	}
	_ = datastore.AddNode(n1)

	// Test Cluster Layout
	_, err := OptimizeLayout(datastore.AutoLayoutCluster)
	if err != nil {
		t.Fatalf("layoutCluster error: %v", err)
	}

	// Test Categorized Layout
	_, err = OptimizeLayout(datastore.AutoLayoutCategorized)
	if err != nil {
		t.Fatalf("layoutCategorized error: %v", err)
	}
}

type screenshotTopologyIDs struct {
	nodes map[string]string
	nets  map[string]string
}

// buildScreenshotTopology creates a topology mirroring a multi-switch, multi-category map:
// - Gateways: ntt.setup, TestEnv
// - Switches: test <-> test1 (LLDP), NETGEARSNMP (8 ports), vyos (4 ports)
// - Servers: DiskStationYMI (connected to NETGEARSNMP P4), YMIRYZ, google.com, www.twise.co.jp (connected to ntt.setup)
// - Clients: 192.168.1.15, 192.168.1.23 (unconnected), YMIM2ProMacMini.local (P1 & P5),
//   eve-ng-dell (P6), eve-ng-ymi (P7), miniPC2 (P3)
func buildScreenshotTopology(t *testing.T) screenshotTopologyIDs {
	t.Helper()
	ids := screenshotTopologyIDs{
		nodes: make(map[string]string),
		nets:  make(map[string]string),
	}

	nodeSpecs := []struct {
		key  string
		node *datastore.NodeEnt
	}{
		{"gw-testenv", &datastore.NodeEnt{Name: "TestEnv", IP: "10.0.0.1", Icon: "router"}},
		{"gw-ntt", &datastore.NodeEnt{Name: "ntt.setup", IP: "192.168.1.1", Icon: "router"}},
		{"srv-diskstation", &datastore.NodeEnt{Name: "DiskStationYMI", IP: "192.168.1.20", Icon: "nas"}},
		{"srv-ymiryz", &datastore.NodeEnt{Name: "YMIRYZ", IP: "192.168.1.21", Icon: "server"}},
		{"srv-google", &datastore.NodeEnt{Name: "google.com", IP: "8.8.8.8", Icon: "cloud"}},
		{"srv-twise", &datastore.NodeEnt{Name: "www.twise.co.jp", IP: "203.0.113.10", Icon: "cloud"}},
		{"cli-15", &datastore.NodeEnt{Name: "192.168.1.15", IP: "192.168.1.15", Icon: "desktop"}},
		{"cli-23", &datastore.NodeEnt{Name: "192.168.1.23", IP: "192.168.1.23", Icon: "desktop"}},
		{"cli-macmini", &datastore.NodeEnt{Name: "YMIM2ProMacMini.local", IP: "192.168.1.60", Icon: "mac"}},
		{"cli-eveng-dell", &datastore.NodeEnt{Name: "eve-ng-dell", IP: "192.168.1.61", Icon: "linux"}},
		{"cli-eveng-ymi", &datastore.NodeEnt{Name: "eve-ng-ymi", IP: "192.168.1.62", Icon: "linux"}},
		{"cli-minipc2", &datastore.NodeEnt{Name: "miniPC2", IP: "192.168.1.63", Icon: "linux"}},
	}
	for _, spec := range nodeSpecs {
		if err := datastore.AddNode(spec.node); err != nil {
			t.Fatal(err)
		}
		ids.nodes[spec.key] = spec.node.ID
	}

	netSpecs := []struct {
		key string
		net *datastore.NetworkEnt
	}{
		{"net-test", &datastore.NetworkEnt{
			Name: "test", W: 155, H: 90,
			Ports: []datastore.PortEnt{
				{ID: "p1", Name: "enp1s0", X: 0, Y: 0},
				{ID: "p2", Name: "enp2s0", X: 1, Y: 0},
				{ID: "p3", Name: "wlp5s0", X: 2, Y: 0},
			},
		}},
		{"net-test1", &datastore.NetworkEnt{
			Name: "test1", W: 155, H: 90,
			Ports: []datastore.PortEnt{
				{ID: "p1", Name: "enp1s0", X: 0, Y: 0},
				{ID: "p2", Name: "enp2s0", X: 1, Y: 0},
				{ID: "p3", Name: "wlp5s0", X: 2, Y: 0},
			},
		}},
		{"net-netgear", &datastore.NetworkEnt{
			Name: "NETGEARSNMP", W: 380, H: 90,
			Ports: []datastore.PortEnt{
				{ID: "ge1", Name: "GigabitEthernet1", X: 0, Y: 0},
				{ID: "ge2", Name: "GigabitEthernet2", X: 1, Y: 0},
				{ID: "ge3", Name: "GigabitEthernet3", X: 2, Y: 0},
				{ID: "ge4", Name: "GigabitEthernet4", X: 3, Y: 0},
				{ID: "ge5", Name: "GigabitEthernet5", X: 4, Y: 0},
				{ID: "ge6", Name: "GigabitEthernet6", X: 5, Y: 0},
				{ID: "ge7", Name: "GigabitEthernet7", X: 6, Y: 0},
				{ID: "ge8", Name: "GigabitEthernet8", X: 7, Y: 0},
			},
		}},
		{"net-vyos", &datastore.NetworkEnt{
			Name: "vyos", W: 200, H: 90,
			Ports: []datastore.PortEnt{
				{ID: "p1", Name: "OUTSIDE", X: 0, Y: 0},
				{ID: "p2", Name: "LAN", X: 1, Y: 0},
				{ID: "p3", Name: "eth2", X: 2, Y: 0},
				{ID: "p4", Name: "eth3", X: 3, Y: 0},
			},
		}},
	}
	for _, spec := range netSpecs {
		if err := datastore.AddNetwork(spec.net); err != nil {
			t.Fatal(err)
		}
		ids.nets[spec.key] = spec.net.ID
	}

	lines := []*datastore.LineEnt{
		// LLDP between test and test1
		{NodeID1: "NET:" + ids.nets["net-test"], PollingID1: "p2", NodeID2: "NET:" + ids.nets["net-test1"], PollingID2: "p1"},
		// Gateway to server
		{NodeID1: ids.nodes["gw-ntt"], NodeID2: ids.nodes["srv-twise"]},
		// NETGEARSNMP ports
		{NodeID1: "NET:" + ids.nets["net-netgear"], PollingID1: "ge1", NodeID2: ids.nodes["cli-macmini"]},
		{NodeID1: "NET:" + ids.nets["net-netgear"], PollingID1: "ge3", NodeID2: ids.nodes["cli-minipc2"]},
		{NodeID1: "NET:" + ids.nets["net-netgear"], PollingID1: "ge4", NodeID2: ids.nodes["srv-diskstation"]},
		{NodeID1: "NET:" + ids.nets["net-netgear"], PollingID1: "ge5", NodeID2: ids.nodes["cli-macmini"]},
		{NodeID1: "NET:" + ids.nets["net-netgear"], PollingID1: "ge6", NodeID2: ids.nodes["cli-eveng-dell"]},
		{NodeID1: "NET:" + ids.nets["net-netgear"], PollingID1: "ge7", NodeID2: ids.nodes["cli-eveng-ymi"]},
	}
	for _, l := range lines {
		if err := datastore.AddLine(l); err != nil {
			t.Fatal(err)
		}
	}

	return ids
}

func loadLayoutMaps(t *testing.T) (map[string]*datastore.NodeEnt, map[string]*datastore.NetworkEnt, []*datastore.LineEnt) {
	t.Helper()
	nm := make(map[string]*datastore.NodeEnt)
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		nm[n.ID] = n
		return true
	})
	netm := make(map[string]*datastore.NetworkEnt)
	datastore.ForEachNetworks(func(net *datastore.NetworkEnt) bool {
		netm[net.ID] = net
		return true
	})
	var lines []*datastore.LineEnt
	datastore.ForEachLines(func(l *datastore.LineEnt) bool {
		lines = append(lines, l)
		return true
	})
	return nm, netm, lines
}

func assertNoSameRowOverlap(t *testing.T, nodes map[string]*datastore.NodeEnt, minDist int) {
	t.Helper()
	list := make([]*datastore.NodeEnt, 0, len(nodes))
	for _, n := range nodes {
		list = append(list, n)
	}
	for i := 0; i < len(list); i++ {
		for j := i + 1; j < len(list); j++ {
			if math.Abs(float64(list[i].Y-list[j].Y)) < 40 {
				dx := math.Abs(float64(list[i].X - list[j].X))
				if dx < float64(minDist) {
					t.Errorf("nodes %s (%d,%d) and %s (%d,%d) overlap horizontally (dx=%.0f < %d)",
						list[i].Name, list[i].X, list[i].Y, list[j].Name, list[j].X, list[j].Y, dx, minDist)
				}
			}
		}
	}
}

func TestCategorizedMinimizesCrossings(t *testing.T) {
	_, cleanup := setupTestDB(t)
	defer cleanup()
	ids := buildScreenshotTopology(t)

	if _, err := OptimizeLayout(datastore.AutoLayoutCategorized); err != nil {
		t.Fatalf("OptimizeLayout(Categorized) error: %v", err)
	}

	nm, netm, lines := loadLayoutMaps(t)

	// 1. miniPC2 (P3) must be strictly to the left of eve-ng-dell (P6) and eve-ng-ymi (P7)
	miniPC2 := nm[ids.nodes["cli-minipc2"]]
	dell := nm[ids.nodes["cli-eveng-dell"]]
	ymi := nm[ids.nodes["cli-eveng-ymi"]]
	if !(miniPC2.X < dell.X && dell.X < ymi.X) {
		t.Errorf("expected miniPC2.X (%d) < eve-ng-dell.X (%d) < eve-ng-ymi.X (%d)", miniPC2.X, dell.X, ymi.X)
	}

	// 2. DiskStationYMI (P4) must be near NETGEARSNMP Port 4 X, not stuck at far left
	netgear := netm[ids.nets["net-netgear"]]
	p4DX, _ := portOffset(netgear, "ge4")
	p4AbsX := float64(netgear.X) + p4DX
	diskStation := nm[ids.nodes["srv-diskstation"]]
	if math.Abs(float64(diskStation.X)-p4AbsX) > 150 {
		t.Errorf("expected DiskStationYMI.X (%d) near NETGEARSNMP Port 4 X (%.0f)", diskStation.X, p4AbsX)
	}

	// 3. ntt.setup and www.twise.co.jp should be aligned horizontally
	ntt := nm[ids.nodes["gw-ntt"]]
	twise := nm[ids.nodes["srv-twise"]]
	if math.Abs(float64(ntt.X-twise.X)) > 20 {
		t.Errorf("expected ntt.setup.X (%d) aligned with www.twise.co.jp.X (%d)", ntt.X, twise.X)
	}

	// 4. Total crossings should be minimal (at most 1 unavoidable crossing from dual-port MacMini spanning P1 & P5 over P3)
	crossings := countLineCrossings(lines, nm, netm)
	if crossings > 1 {
		t.Errorf("expected <= 1 crossing in Categorized layout, got %d", crossings)
	}

	assertNoSameRowOverlap(t, nm, 100)
}

func TestHierarchicalMinimizesCrossings(t *testing.T) {
	_, cleanup := setupTestDB(t)
	defer cleanup()
	ids := buildScreenshotTopology(t)

	if _, err := OptimizeLayout(datastore.AutoLayoutHierarchical); err != nil {
		t.Fatalf("OptimizeLayout(Hierarchical) error: %v", err)
	}

	nm, netm, lines := loadLayoutMaps(t)

	miniPC2 := nm[ids.nodes["cli-minipc2"]]
	diskStation := nm[ids.nodes["srv-diskstation"]]
	dell := nm[ids.nodes["cli-eveng-dell"]]
	ymi := nm[ids.nodes["cli-eveng-ymi"]]
	if !(miniPC2.X < diskStation.X && diskStation.X < dell.X && dell.X < ymi.X) {
		t.Errorf("expected port order miniPC2(%d) < DiskStation(%d) < dell(%d) < ymi(%d)",
			miniPC2.X, diskStation.X, dell.X, ymi.X)
	}

	crossings := countLineCrossings(lines, nm, netm)
	if crossings > 2 {
		t.Errorf("expected <= 2 crossings in Hierarchical layout, got %d", crossings)
	}

	assertNoSameRowOverlap(t, nm, 100)
}

func TestClusterMinimizesCrossings(t *testing.T) {
	_, cleanup := setupTestDB(t)
	defer cleanup()
	buildScreenshotTopology(t)

	if _, err := OptimizeLayout(datastore.AutoLayoutCluster); err != nil {
		t.Fatalf("OptimizeLayout(Cluster) error: %v", err)
	}

	nm, netm, lines := loadLayoutMaps(t)

	// In cluster layout, port-ordered arc should keep crossings minimal
	crossings := countLineCrossings(lines, nm, netm)
	if crossings > 2 {
		t.Errorf("expected <= 2 crossings in Cluster layout, got %d", crossings)
	}
}

func TestSinglePortZeroCrossings(t *testing.T) {
	_, cleanup := setupTestDB(t)
	defer cleanup()

	sw := &datastore.NetworkEnt{
		Name: "SW1", W: 200, H: 90,
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "p1", X: 0, Y: 0},
			{ID: "p2", Name: "p2", X: 1, Y: 0},
			{ID: "p3", Name: "p3", X: 2, Y: 0},
			{ID: "p4", Name: "p4", X: 3, Y: 0},
		},
	}
	if err := datastore.AddNetwork(sw); err != nil {
		t.Fatal(err)
	}

	// Intentionally save nodes in reverse order vs port order
	n1 := &datastore.NodeEnt{Name: "A", Icon: "desktop"}
	n2 := &datastore.NodeEnt{Name: "B", Icon: "desktop"}
	n3 := &datastore.NodeEnt{Name: "C", Icon: "desktop"}
	n4 := &datastore.NodeEnt{Name: "D", Icon: "desktop"}
	for _, n := range []*datastore.NodeEnt{n1, n2, n3, n4} {
		if err := datastore.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}

	linesToAdd := []*datastore.LineEnt{
		{NodeID1: "NET:" + sw.ID, PollingID1: "p4", NodeID2: n1.ID},
		{NodeID1: "NET:" + sw.ID, PollingID1: "p3", NodeID2: n2.ID},
		{NodeID1: "NET:" + sw.ID, PollingID1: "p2", NodeID2: n3.ID},
		{NodeID1: "NET:" + sw.ID, PollingID1: "p1", NodeID2: n4.ID},
	}
	for _, l := range linesToAdd {
		if err := datastore.AddLine(l); err != nil {
			t.Fatal(err)
		}
	}

	for _, mode := range []int{
		datastore.AutoLayoutHierarchical,
		datastore.AutoLayoutCluster,
		datastore.AutoLayoutCategorized,
	} {
		if _, err := OptimizeLayout(mode); err != nil {
			t.Fatalf("mode %d error: %v", mode, err)
		}
		nm, netm, lines := loadLayoutMaps(t)
		if c := countLineCrossings(lines, nm, netm); c != 0 {
			t.Errorf("mode %d: expected 0 crossings, got %d", mode, c)
		}
	}
}

func TestLayoutPosLockedProtection(t *testing.T) {
	_, cleanup := setupTestDB(t)
	defer cleanup()

	lockedNet := &datastore.NetworkEnt{
		Name:      "LockedSW",
		IP:        "192.168.1.2",
		X:         777,
		Y:         333,
		PosLocked: true,
		Ports:     []datastore.PortEnt{{ID: "p1", Name: "p1", X: 0, Y: 0}},
	}
	_ = datastore.AddNetwork(lockedNet)

	lockedNode := &datastore.NodeEnt{
		Name:      "LockedServer",
		IP:        "192.168.1.10",
		Icon:      "server",
		X:         999,
		Y:         555,
		PosLocked: true,
	}
	_ = datastore.AddNode(lockedNode)

	freeNode := &datastore.NodeEnt{
		Name: "FreePC",
		IP:   "192.168.1.20",
		Icon: "desktop",
		X:    10,
		Y:    10,
	}
	_ = datastore.AddNode(freeNode)

	_ = datastore.AddLine(&datastore.LineEnt{
		NodeID1:    "NET:" + lockedNet.ID,
		PollingID1: "p1",
		NodeID2:    freeNode.ID,
	})

	for _, mode := range []int{
		datastore.AutoLayoutHierarchical,
		datastore.AutoLayoutCluster,
		datastore.AutoLayoutCategorized,
		datastore.AutoLayoutVLANCluster,
	} {
		if _, err := OptimizeLayout(mode); err != nil {
			t.Fatalf("mode %d error: %v", mode, err)
		}
		gotNet := datastore.GetNetwork(lockedNet.ID)
		if gotNet.X != 777 || gotNet.Y != 333 {
			t.Errorf("mode %d moved locked network: got (%d,%d), want (777,333)", mode, gotNet.X, gotNet.Y)
		}
		gotNode := datastore.GetNode(lockedNode.ID)
		if gotNode.X != 999 || gotNode.Y != 555 {
			t.Errorf("mode %d moved locked node: got (%d,%d), want (999,555)", mode, gotNode.X, gotNode.Y)
		}
	}
}

func TestLayoutMultiTierSwitchesAndSTPRoot(t *testing.T) {
	_, cleanup := setupTestDB(t)
	defer cleanup()

	core := &datastore.NetworkEnt{
		Name:      "CoreSW",
		IP:        "10.0.0.1",
		IsSTPRoot: true,
		W:         200,
		H:         90,
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "p1", X: 0, Y: 0},
			{ID: "p2", Name: "p2", X: 1, Y: 0},
		},
	}
	dist := &datastore.NetworkEnt{
		Name: "DistSW",
		IP:   "10.0.0.2",
		W:    200,
		H:    90,
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "p1", X: 0, Y: 0},
			{ID: "p2", Name: "p2", X: 1, Y: 0},
		},
	}
	hub := &datastore.NetworkEnt{
		Name:      "DeskHub",
		Unmanaged: true,
		W:         200,
		H:         90,
		Ports: []datastore.PortEnt{
			{ID: "p1", Name: "p1", X: 0, Y: 0},
			{ID: "p2", Name: "p2", X: 1, Y: 0},
		},
	}
	_ = datastore.AddNetwork(core)
	_ = datastore.AddNetwork(dist)
	_ = datastore.AddNetwork(hub)

	host := &datastore.NodeEnt{Name: "PC1", IP: "10.0.0.50", Icon: "desktop"}
	_ = datastore.AddNode(host)

	_ = datastore.AddLine(&datastore.LineEnt{NodeID1: "NET:" + core.ID, PollingID1: "p1", NodeID2: "NET:" + dist.ID, PollingID2: "p1"})
	_ = datastore.AddLine(&datastore.LineEnt{NodeID1: "NET:" + dist.ID, PollingID1: "p2", NodeID2: "NET:" + hub.ID, PollingID2: "p1"})
	_ = datastore.AddLine(&datastore.LineEnt{NodeID1: "NET:" + hub.ID, PollingID1: "p2", NodeID2: host.ID})

	if _, err := OptimizeLayout(datastore.AutoLayoutHierarchical); err != nil {
		t.Fatalf("OptimizeLayout error: %v", err)
	}

	gotCore := datastore.GetNetwork(core.ID)
	gotDist := datastore.GetNetwork(dist.ID)
	gotHub := datastore.GetNetwork(hub.ID)
	gotHost := datastore.GetNode(host.ID)

	if !(gotCore.Y < gotDist.Y && gotDist.Y < gotHub.Y && gotHub.Y < gotHost.Y) {
		t.Errorf("expected multi-tier vertical hierarchy Core(%d) < Dist(%d) < Hub(%d) < Host(%d)",
			gotCore.Y, gotDist.Y, gotHub.Y, gotHost.Y)
	}
}

func TestLayoutVLANCluster(t *testing.T) {
	_, cleanup := setupTestDB(t)
	defer cleanup()

	n1 := &datastore.NodeEnt{Name: "V10-A", IP: "10.10.0.10", VLAN: 10}
	n2 := &datastore.NodeEnt{Name: "V10-B", IP: "10.10.0.11", VLAN: 10}
	n3 := &datastore.NodeEnt{Name: "V20-A", IP: "10.20.0.10", VLAN: 20}
	_ = datastore.AddNode(n1)
	_ = datastore.AddNode(n2)
	_ = datastore.AddNode(n3)

	if _, err := OptimizeLayout(datastore.AutoLayoutVLANCluster); err != nil {
		t.Fatalf("AutoLayoutVLANCluster error: %v", err)
	}
	g1 := datastore.GetNode(n1.ID)
	g2 := datastore.GetNode(n2.ID)
	g3 := datastore.GetNode(n3.ID)
	if g1.Y != g2.Y {
		t.Errorf("expected VLAN 10 nodes on same row, got Y=%d and Y=%d", g1.Y, g2.Y)
	}
	if g3.Y <= g1.Y {
		t.Errorf("expected VLAN 20 cluster below VLAN 10, got V20.Y=%d <= V10.Y=%d", g3.Y, g1.Y)
	}
}
