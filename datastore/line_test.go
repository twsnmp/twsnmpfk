package datastore

import (
	"context"
	"encoding/json"
	"os"
	"sync"
	"testing"

	"go.etcd.io/bbolt"
)

func TestLineEntPersistenceAndDisplayInfo(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_line_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	Init(ctx, td, wg)
	defer CloseDB()

	l := &LineEnt{
		NodeID1:     "n1",
		NodeID2:     "n2",
		Width:       2,
		Info:        "Uplink",
		PollingInfo: "10 MBPS",
	}
	if err := AddLine(l); err != nil {
		t.Fatalf("AddLine failed: %v", err)
	}

	var stored LineEnt
	if err := db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("lines"))
		v := b.Get([]byte(l.ID))
		if v == nil {
			t.Fatalf("line %s not found in bbolt", l.ID)
		}
		return json.Unmarshal(v, &stored)
	}); err != nil {
		t.Fatalf("db.View failed: %v", err)
	}
	if stored.PollingInfo != "" {
		t.Errorf("expected PollingInfo not to be persisted on AddLine, got %q", stored.PollingInfo)
	}
	if stored.Info != "Uplink" {
		t.Errorf("expected Info='Uplink', got %q", stored.Info)
	}

	l.PollingInfo = "20 MBPS"
	l.Info = "Core Link"
	if err := UpdateLine(l); err != nil {
		t.Fatalf("UpdateLine failed: %v", err)
	}
	stored = LineEnt{}
	if err := db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("lines"))
		v := b.Get([]byte(l.ID))
		return json.Unmarshal(v, &stored)
	}); err != nil {
		t.Fatalf("db.View after UpdateLine failed: %v", err)
	}
	if stored.PollingInfo != "" {
		t.Errorf("expected PollingInfo not to be persisted on UpdateLine, got %q", stored.PollingInfo)
	}
	if stored.Info != "Core Link" {
		t.Errorf("expected Info='Core Link', got %q", stored.Info)
	}

	cases := []struct {
		name string
		line *LineEnt
		want string
	}{
		{name: "nil", line: nil, want: ""},
		{name: "both different", line: &LineEnt{PollingInfo: "10 MBPS", Info: "Uplink"}, want: "10 MBPS (Uplink)"},
		{name: "legacy duplicate", line: &LineEnt{PollingInfo: "10 MBPS", Info: "10 MBPS"}, want: "10 MBPS"},
		{name: "polling only", line: &LineEnt{PollingInfo: "1.5 ms"}, want: "1.5 ms"},
		{name: "memo only", line: &LineEnt{Info: "Backup"}, want: "Backup"},
		{name: "empty", line: &LineEnt{}, want: ""},
	}
	for _, tc := range cases {
		if got := FormatLineDisplayInfo(tc.line); got != tc.want {
			t.Errorf("%s: FormatLineDisplayInfo() = %q, want %q", tc.name, got, tc.want)
		}
	}
}
