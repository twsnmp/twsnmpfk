package backend

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func TestNwdiag_BuildAndRenderPlantUML(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_nwdiag_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)
	defer datastore.CloseDB()

	// DMZ (192.168.10.0/24) + VLAN20 (10.0.20.0/24) + VLAN10 (10.0.10.0/24)
	fw := &datastore.NodeEnt{
		Name:   "firewall",
		IP:     "192.168.10.1",
		AltIPs: []string{"10.0.20.1"},
		Role:   "gateway",
		State:  "normal",
	}
	web01 := &datastore.NodeEnt{Name: "web01", IP: "192.168.10.11", Role: "server", State: "normal"}
	web02 := &datastore.NodeEnt{Name: "web02", IP: "192.168.10.12", Role: "server", State: "warn"}
	l3sw := &datastore.NetworkEnt{
		Name:   "l3_sw",
		IP:     "10.0.20.2",
		AltIPs: []string{"10.0.10.1"},
		Role:   "switch",
		VLAN:   20,
	}
	appDB := &datastore.NodeEnt{Name: "app-db 01", IP: "10.0.20.10", Role: "server", VLAN: 20, State: "normal"}

	for _, n := range []*datastore.NodeEnt{fw, web01, web02, appDB} {
		if err := datastore.AddNode(n); err != nil {
			t.Fatal(err)
		}
		id := n.ID
		defer datastore.DeleteNode(id)
	}
	if err := datastore.AddNetwork(l3sw); err != nil {
		t.Fatal(err)
	}
	defer datastore.DeleteNetwork(l3sw.ID)

	// Add 5 office client nodes to trigger range collapse
	for i := 50; i < 55; i++ {
		pc := &datastore.NodeEnt{
			Name:  "pc",
			IP:    "10.0.10." + string(rune('0'+i/10)) + string(rune('0'+i%10)),
			Role:  "client",
			VLAN:  10,
			State: "normal",
		}
		if err := datastore.AddNode(pc); err != nil {
			t.Fatal(err)
		}
		id := pc.ID
		defer datastore.DeleteNode(id)
	}

	opts := DefaultNwdiagOptions()
	model := BuildNwdiagModel(opts)

	if model.TotalSubnets != 3 {
		t.Fatalf("expected 3 subnets, got %d", model.TotalSubnets)
	}
	if model.TotalBridges != 2 {
		t.Fatalf("expected 2 bridges (firewall, l3_sw), got %d", model.TotalBridges)
	}

	// Verify collapsed group exists in 10.0.10.0/24
	foundCollapsed := false
	for _, s := range model.Subnets {
		if s.CIDR == "10.0.10.0/24" {
			if len(s.Collapsed) != 1 {
				t.Fatalf("expected 1 collapsed group in 10.0.10.0/24, got %d", len(s.Collapsed))
			}
			if s.Collapsed[0].AddressRange != ".50-54" {
				t.Errorf("expected range .50-54, got %s", s.Collapsed[0].AddressRange)
			}
			if s.Collapsed[0].Count != 5 {
				t.Errorf("expected count 5, got %d", s.Collapsed[0].Count)
			}
			foundCollapsed = true
		}
	}
	if !foundCollapsed {
		t.Fatalf("subnet 10.0.10.0/24 not found")
	}

	// Verify PlantUML syntax & sanitization
	puml := model.PlantUML
	if !strings.HasPrefix(puml, "@startuml\n") || !strings.Contains(puml, "nwdiag {") || !strings.HasSuffix(puml, "@enduml\n") {
		t.Fatalf("invalid PlantUML wrapper:\n%s", puml)
	}
	if !strings.Contains(puml, `firewall [address = "192.168.10.1"];`) {
		t.Errorf("expected firewall DMZ entry in PlantUML:\n%s", puml)
	}
	if !strings.Contains(puml, `firewall [address = "10.0.20.1"];`) {
		t.Errorf("expected firewall VLAN20 entry in PlantUML:\n%s", puml)
	}
	if !strings.Contains(puml, `app_db_01 [address = "10.0.20.10", description = "app-db 01"];`) {
		t.Errorf("expected sanitized app_db_01 with description in PlantUML:\n%s", puml)
	}

	// Verify hiding a subnet excludes it from re-rendered PlantUML
	model.Subnets[0].Hidden = true
	hiddenCIDR := model.Subnets[0].CIDR
	rerendered := RenderNwdiagPlantUML(model)
	if strings.Contains(rerendered, hiddenCIDR) {
		t.Errorf("expected hidden subnet %s to be omitted from PlantUML", hiddenCIDR)
	}
}

func TestNwdiag_LineInferredBridge(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_nwdiag_line_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)
	defer datastore.CloseDB()

	rtr := &datastore.NodeEnt{Name: "core-rtr", IP: "10.1.0.1", Role: "router", State: "normal"}
	srv := &datastore.NodeEnt{Name: "srv01", IP: "10.2.0.10", Role: "server", State: "normal"}
	if err := datastore.AddNode(rtr); err != nil {
		t.Fatal(err)
	}
	defer datastore.DeleteNode(rtr.ID)
	if err := datastore.AddNode(srv); err != nil {
		t.Fatal(err)
	}
	defer datastore.DeleteNode(srv.ID)
	line := &datastore.LineEnt{
		NodeID1: rtr.ID,
		NodeID2: srv.ID,
		Layer:   "L3",
		Status:  "confirmed",
	}
	if err := datastore.AddLine(line); err != nil {
		t.Fatal(err)
	}
	defer datastore.DeleteLine(line.ID)

	opts := DefaultNwdiagOptions()
	opts.IncludeLineBridges = true
	model := BuildNwdiagModel(opts)

	if model.TotalBridges != 1 {
		t.Fatalf("expected 1 line-inferred bridge, got %d", model.TotalBridges)
	}
	if !model.Nodes[rtr.ID].IsBridge {
		t.Errorf("expected router %s to be marked as bridge", rtr.Name)
	}

	// Rejected lines must not infer bridges
	opts.IncludeLineBridges = false
	modelNoLine := BuildNwdiagModel(opts)
	if modelNoLine.TotalBridges != 0 {
		t.Fatalf("expected 0 bridges when IncludeLineBridges=false, got %d", modelNoLine.TotalBridges)
	}
}

func TestNwdiag_DeduplicateNodeAndNetwork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_nwdiag_dedup_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)
	defer datastore.CloseDB()

	// Same physical router/switch registered as both NodeEnt and NetworkEnt
	nodeCore := &datastore.NodeEnt{
		Name:   "R-CORE",
		IP:     "10.100.10.1",
		AltIPs: []string{"10.100.20.1"},
		Role:   "router",
		State:  "normal",
	}
	netCore := &datastore.NetworkEnt{
		Name:   "R-CORE",
		IP:     "10.100.10.1",
		AltIPs: []string{"10.100.20.1", "10.100.0.2"},
		Role:   "router",
	}
	if err := datastore.AddNode(nodeCore); err != nil {
		t.Fatal(err)
	}
	defer datastore.DeleteNode(nodeCore.ID)
	if err := datastore.AddNetwork(netCore); err != nil {
		t.Fatal(err)
	}
	defer datastore.DeleteNetwork(netCore.ID)

	model := BuildNwdiagModel(DefaultNwdiagOptions())
	if model.TotalNodes != 1 {
		t.Fatalf("expected 1 deduplicated node, got %d", model.TotalNodes)
	}
	if model.TotalSubnets != 3 {
		t.Fatalf("expected 3 subnets (including merged AltIP 10.100.0.2), got %d", model.TotalSubnets)
	}
	for _, s := range model.Subnets {
		if len(s.Members) != 1 {
			t.Errorf("expected 1 member in subnet %s, got %d", s.CIDR, len(s.Members))
		}
	}
}
