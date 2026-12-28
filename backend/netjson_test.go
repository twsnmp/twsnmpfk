package backend

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func TestBuildNetJSON(t *testing.T) {
	// Test default empty map name and stateToCost mapping
	g := BuildNetJSON("", false)
	if g.Type != "NetworkGraph" {
		t.Fatalf("unexpected type: %s", g.Type)
	}
	if g.Protocol != "twsnmpfk" {
		t.Fatalf("unexpected protocol: %s", g.Protocol)
	}
	if g.Label != "TWSNMP FK" {
		t.Fatalf("unexpected default label: %s", g.Label)
	}
	if g.Nodes == nil || g.Links == nil {
		t.Fatalf("expected non-nil Nodes and Links slices")
	}

	cases := []struct {
		state string
		want  float64
	}{
		{"high", 100.0},
		{"low", 50.0},
		{"warn", 20.0},
		{"unknown", 10.0},
		{"normal", 1.0},
		{"", 1.0},
	}
	for _, tc := range cases {
		if got := netjsonStateToCost(tc.state); got != tc.want {
			t.Errorf("netjsonStateToCost(%q) = %v, want %v", tc.state, got, tc.want)
		}
	}

	// Verify datastore.InitTestDB-free call doesn't panic even when DB is closed
	_ = datastore.MapConf.MapName
}

func TestBuildNetJSON_LineDisplayInfo(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_netjson_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)
	defer datastore.CloseDB()

	n1 := &datastore.NodeEnt{Name: "A", IP: "10.0.0.1", AltIPs: []string{"10.0.1.1"}, State: "normal"}
	n2 := &datastore.NodeEnt{Name: "B", IP: "10.0.0.2", State: "normal"}
	if err := datastore.AddNode(n1); err != nil {
		t.Fatal(err)
	}
	if err := datastore.AddNode(n2); err != nil {
		t.Fatal(err)
	}
	l := &datastore.LineEnt{
		NodeID1:     n1.ID,
		NodeID2:     n2.ID,
		Info:        "Primary",
		PollingInfo: "10 MBPS",
		Width:       2,
		State:       "normal",
		Auto:        true,
		Status:      "confirmed",
		Score:       95,
		Layer:       "L2",
		Evidences:   []string{"LLDP-Bidir"},
	}
	if err := datastore.AddLine(l); err != nil {
		t.Fatal(err)
	}
	rej := &datastore.LineEnt{
		NodeID1: n1.ID,
		NodeID2: n2.ID,
		Auto:    true,
		Status:  "rejected",
	}
	if err := datastore.AddLine(rej); err != nil {
		t.Fatal(err)
	}

	g := BuildNetJSON("TestMap", false)
	found := false
	for _, link := range g.Links {
		if link.Properties["id"] == rej.ID {
			t.Errorf("rejected line %s must not be exported to NetJSON", rej.ID)
		}
		if link.Properties["id"] == l.ID {
			found = true
			if got := link.Properties["info"]; got != "10 MBPS (Primary)" {
				t.Errorf("expected link info='10 MBPS (Primary)', got %v", got)
			}
			if got := link.Properties["confidence"]; got != 95 {
				t.Errorf("expected confidence=95, got %v", got)
			}
			if got := link.Properties["layer"]; got != "L2" {
				t.Errorf("expected layer='L2', got %v", got)
			}
		}
	}
	if !found {
		t.Fatalf("expected link %s in NetJSON output, got %d links", l.ID, len(g.Links))
	}
	for _, node := range g.Nodes {
		if node.ID == n1.ID && len(node.LocalAddresses) != 2 {
			t.Errorf("expected 2 LocalAddresses (IP+AltIPs) for n1, got %+v", node.LocalAddresses)
		}
	}
}
