package backend

import (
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
