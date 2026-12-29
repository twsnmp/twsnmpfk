package datastore

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"
)

func TestClearMapElements(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	td, err := os.MkdirTemp("", "twsnmpfk_clear_map_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	if err := Init(ctx, td, wg); err != nil {
		t.Fatalf("Init: %v", err)
	}

	// Populate map elements
	n1 := &NodeEnt{Name: "Router-1", IP: "192.168.1.1", State: "normal"}
	n2 := &NodeEnt{Name: "Server-1", IP: "192.168.1.2", State: "high"}
	if err := AddNode(n1); err != nil {
		t.Fatalf("AddNode n1: %v", err)
	}
	if err := AddNode(n2); err != nil {
		t.Fatalf("AddNode n2: %v", err)
	}
	SetNodeStateChanged(n1.ID)

	nw := &NetworkEnt{Name: "Core-SW", IP: "192.168.1.254"}
	if err := AddNetwork(nw); err != nil {
		t.Fatalf("AddNetwork: %v", err)
	}
	di := &DrawItemEnt{Type: DrawItemTypeText, Text: "Label"}
	if err := AddDrawItem(di); err != nil {
		t.Fatalf("AddDrawItem: %v", err)
	}
	line := &LineEnt{NodeID1: n1.ID, NodeID2: "NET:" + nw.ID, Width: 2}
	if err := AddLine(line); err != nil {
		t.Fatalf("AddLine: %v", err)
	}
	p := &PollingEnt{NodeID: n1.ID, Name: "PING", Type: "ping", State: "normal"}
	if err := AddPolling(p); err != nil {
		t.Fatalf("AddPolling: %v", err)
	}
	if err := SaveAIResult(&AIResult{PollingID: p.ID, LastTime: time.Now().Unix()}); err != nil {
		t.Fatalf("SaveAIResult: %v", err)
	}

	// Populate preserved settings
	MapConf.MapName = "KeepMeMap"
	if err := SaveMapConf(); err != nil {
		t.Fatalf("SaveMapConf: %v", err)
	}
	BackImage = BackImageEnt{Path: "bg.png", Width: 1000, Height: 800}
	if err := SaveBackImage(); err != nil {
		t.Fatalf("SaveBackImage: %v", err)
	}

	counts := GetMapElementCounts()
	if counts.Nodes != 2 || counts.Networks != 1 || counts.DrawItems != 1 || counts.Lines != 1 || counts.Pollings != 1 {
		t.Fatalf("unexpected GetMapElementCounts: %+v", counts)
	}

	res, err := ClearMapElements()
	if err != nil {
		t.Fatalf("ClearMapElements: %v", err)
	}
	if res.Nodes != 2 || res.Networks != 1 || res.DrawItems != 1 || res.Lines != 1 || res.Pollings != 1 {
		t.Fatalf("unexpected ClearMapResult: %+v", res)
	}

	after := GetMapElementCounts()
	if after.Nodes != 0 || after.Networks != 0 || after.DrawItems != 0 || after.Lines != 0 || after.Pollings != 0 {
		t.Fatalf("expected all counts 0 after clear, got %+v", after)
	}
	changedCount := 0
	ForEachStateChangedNodes(func(_ string) bool {
		changedCount++
		return true
	})
	if changedCount != 0 {
		t.Fatalf("expected stateChangedNodes cleared, got %d", changedCount)
	}
	if _, err := GetAIReesult(p.ID); err == nil {
		t.Fatalf("expected AI result cleared")
	}

	// Close and reopen DB to verify persistence and ability to add new elements
	cancel()
	wg.Wait()
	CloseDB()

	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	wg2 := &sync.WaitGroup{}
	if err := Init(ctx2, td, wg2); err != nil {
		t.Fatalf("reopen Init: %v", err)
	}
	defer func() {
		cancel2()
		wg2.Wait()
		CloseDB()
	}()

	reopenCounts := GetMapElementCounts()
	if reopenCounts.Nodes != 0 || reopenCounts.Networks != 0 || reopenCounts.DrawItems != 0 || reopenCounts.Lines != 0 || reopenCounts.Pollings != 0 {
		t.Fatalf("expected all counts 0 after reopen, got %+v", reopenCounts)
	}
	if MapConf.MapName != "KeepMeMap" {
		t.Fatalf("expected MapConf.MapName preserved, got %q", MapConf.MapName)
	}
	if BackImage.Path != "bg.png" {
		t.Fatalf("expected BackImage.Path preserved, got %q", BackImage.Path)
	}

	// Ensure inserting a new node works after bucket recreation
	if err := AddNode(&NodeEnt{Name: "NewNode", IP: "10.0.0.1"}); err != nil {
		t.Fatalf("AddNode after clear: %v", err)
	}
	if got := GetMapElementCounts().Nodes; got != 1 {
		t.Fatalf("expected 1 node after re-add, got %d", got)
	}
}
