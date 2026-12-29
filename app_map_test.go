package main

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func TestCheckDrawItemTitles(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_drawitem_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)

	node := &datastore.NodeEnt{
		Name:  "TestNode",
		State: "normal",
	}
	if err := datastore.AddNode(node); err != nil {
		t.Fatal(err)
	}

	p := &datastore.PollingEnt{
		NodeID: node.ID,
		Name:   "CPU Utilization",
		Type:   "snmp",
	}
	if err := datastore.AddPolling(p); err != nil {
		t.Fatal(err)
	}
	p.Result["load"] = 42.5

	// 1. Classic Gauge (Type 5) with empty text
	diGauge := &datastore.DrawItemEnt{
		Type:      datastore.DrawItemTypePollingGauge,
		PollingID: p.ID,
		VarName:   "load",
		Text:      "",
	}
	checkDrawItem(diGauge)
	if diGauge.Text != "CPU Utilization (load)" {
		t.Errorf("expected diGauge.Text to be 'CPU Utilization (load)', got %q", diGauge.Text)
	}

	// 2. New Gauge (Type 6) with custom text
	diNewGauge := &datastore.DrawItemEnt{
		Type:      datastore.DrawItemTypePollingNewGauge,
		PollingID: p.ID,
		VarName:   "load",
		Text:      "Custom Title",
	}
	checkDrawItem(diNewGauge)
	if diNewGauge.Text != "Custom Title" {
		t.Errorf("expected diNewGauge.Text to be 'Custom Title', got %q", diNewGauge.Text)
	}

	// 3. Line (Type 8) with empty text and no VarName
	diLine := &datastore.DrawItemEnt{
		Type:      datastore.DrawItemTypePollingLine,
		PollingID: p.ID,
		Text:      "",
	}
	checkDrawItem(diLine)
	if diLine.Text != "CPU Utilization" {
		t.Errorf("expected diLine.Text to be 'CPU Utilization', got %q", diLine.Text)
	}

	// 4. Polling Text (Type 4) should keep metric text
	diText := &datastore.DrawItemEnt{
		Type:      datastore.DrawItemTypePollingText,
		PollingID: p.ID,
		VarName:   "load",
		Text:      "",
	}
	checkDrawItem(diText)
	if diText.Text != "42.500000" {
		t.Errorf("expected diText.Text to be '42.500000', got %q", diText.Text)
	}
	datastore.CloseDB()
}

func TestLineAppMethods(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_app_line_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)
	defer datastore.CloseDB()

	app := NewApp()
	empty := app.GetLineByID("nonexistent")
	if empty.ID != "" {
		t.Errorf("expected empty LineEnt for missing ID, got %+v", empty)
	}

	n1 := &datastore.NodeEnt{Name: "N1", State: "normal"}
	n2 := &datastore.NodeEnt{Name: "N2", State: "normal"}
	if err := datastore.AddNode(n1); err != nil {
		t.Fatal(err)
	}
	if err := datastore.AddNode(n2); err != nil {
		t.Fatal(err)
	}
	p := &datastore.PollingEnt{
		NodeID: n1.ID,
		Name:   "Ping",
		Type:   "ping",
		State:  "normal",
	}
	if err := datastore.AddPolling(p); err != nil {
		t.Fatal(err)
	}
	p.Result["rtt"] = float64(2500000)

	if !app.UpdateLine(datastore.LineEnt{
		NodeID1:   n1.ID,
		NodeID2:   n2.ID,
		PollingID: p.ID,
		Info:      "WAN",
		Width:     2,
	}) {
		t.Fatal("UpdateLine failed on add")
	}

	got := app.GetLine(n1.ID, n2.ID)
	if got.PollingInfo != "2.5 ms" || got.Info != "WAN" {
		t.Errorf("expected PollingInfo='2.5 ms' and Info='WAN', got %+v", got)
	}

	got.PollingID = ""
	if !app.UpdateLine(got) {
		t.Fatal("UpdateLine failed on clear PollingID")
	}
	cleared := app.GetLineByID(got.ID)
	if cleared.PollingInfo != "" || cleared.State != "" || cleared.Info != "WAN" {
		t.Errorf("expected PollingInfo and State cleared while keeping Info='WAN', got %+v", cleared)
	}
}

func TestApproveRejectAndPosLock(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_app_lock_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)
	defer datastore.CloseDB()

	app := NewApp()
	n1 := &datastore.NodeEnt{Name: "N1", IP: "10.0.0.1"}
	n2 := &datastore.NodeEnt{Name: "N2", IP: "10.0.0.2"}
	sw := &datastore.NetworkEnt{Name: "SW1", IP: "10.0.0.3"}
	_ = datastore.AddNode(n1)
	_ = datastore.AddNode(n2)
	_ = datastore.AddNetwork(sw)

	if !app.ToggleNodePosLock(n1.ID) {
		t.Fatalf("expected ToggleNodePosLock to lock node")
	}
	if !datastore.GetNode(n1.ID).PosLocked {
		t.Errorf("expected node PosLocked=true")
	}
	if !app.ToggleNetworkPosLock(sw.ID) {
		t.Fatalf("expected ToggleNetworkPosLock to lock network")
	}
	if !datastore.GetNetwork(sw.ID).PosLocked {
		t.Errorf("expected network PosLocked=true")
	}

	lApprove := &datastore.LineEnt{NodeID1: n1.ID, NodeID2: n2.ID, Auto: true, Status: "pending", Score: 60}
	_ = datastore.AddLine(lApprove)
	if !app.ApproveLine(lApprove.ID) {
		t.Fatalf("ApproveLine failed")
	}
	if got := datastore.GetLine(lApprove.ID); got.Status != "confirmed" || got.Auto {
		t.Errorf("expected approved line confirmed & manual-protected, got %+v", got)
	}

	lReject := &datastore.LineEnt{NodeID1: n1.ID, NodeID2: "NET:" + sw.ID, Auto: true, Status: "pending", Score: 40}
	_ = datastore.AddLine(lReject)
	if !app.RejectLine(lReject.ID) {
		t.Fatalf("RejectLine failed")
	}
	for _, l := range app.GetLines() {
		if l.ID == lReject.ID {
			t.Errorf("GetLines must exclude rejected line %s", lReject.ID)
		}
	}

	// Verify UpdateNetwork preserves topology and PosLocked metadata when omitted by caller
	sw.AltIPs = []string{"10.0.1.3"}
	sw.AltMACs = []string{"AA:BB:CC:DD:EE:FF"}
	sw.SerialNumber = "SN-TEST-1"
	sw.Role = "switch"
	sw.VLAN = 10
	sw.IsSTPRoot = true
	sw.STPRootID = "AA:BB:CC:DD:EE:FF"
	_ = datastore.UpdateNetwork(sw)

	if !app.UpdateNetwork(datastore.NetworkEnt{
		ID:   sw.ID,
		Name: "SW1-Renamed",
		IP:   sw.IP,
	}) {
		t.Fatalf("UpdateNetwork failed")
	}
	gotSW := datastore.GetNetwork(sw.ID)
	if gotSW.Name != "SW1-Renamed" {
		t.Errorf("expected renamed network, got %q", gotSW.Name)
	}
	if !gotSW.PosLocked || !gotSW.IsSTPRoot || gotSW.STPRootID != "AA:BB:CC:DD:EE:FF" ||
		gotSW.SerialNumber != "SN-TEST-1" || gotSW.Role != "switch" || gotSW.VLAN != 10 ||
		len(gotSW.AltIPs) != 1 || len(gotSW.AltMACs) != 1 {
		t.Errorf("UpdateNetwork did not preserve metadata: %+v", gotSW)
	}
}

func TestClearMapElementsApp(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	td, err := os.MkdirTemp("", "twsnmpfk_app_clear_map_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	if err := datastore.Init(ctx, td, wg); err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() {
		cancel()
		wg.Wait()
		datastore.CloseDB()
	}()

	app := NewApp()

	n1 := &datastore.NodeEnt{Name: "Node1", IP: "10.0.0.1", State: "normal"}
	if err := datastore.AddNode(n1); err != nil {
		t.Fatal(err)
	}
	nw1 := &datastore.NetworkEnt{Name: "SW1", IP: "10.0.0.2"}
	if err := datastore.AddNetwork(nw1); err != nil {
		t.Fatal(err)
	}
	di1 := &datastore.DrawItemEnt{Type: datastore.DrawItemTypeText, Text: "Memo"}
	if err := datastore.AddDrawItem(di1); err != nil {
		t.Fatal(err)
	}
	l1 := &datastore.LineEnt{NodeID1: n1.ID, NodeID2: "NET:" + nw1.ID, Width: 2}
	if err := datastore.AddLine(l1); err != nil {
		t.Fatal(err)
	}
	p1 := &datastore.PollingEnt{NodeID: n1.ID, Name: "Ping", Type: "ping"}
	if err := datastore.AddPolling(p1); err != nil {
		t.Fatal(err)
	}

	counts := app.GetMapElementCounts()
	if counts.Nodes != 1 || counts.Networks != 1 || counts.DrawItems != 1 || counts.Lines != 1 || counts.Pollings != 1 {
		t.Fatalf("unexpected counts: %+v", counts)
	}

	// Wrong confirmation phrases must be rejected without deleting data
	for _, phrase := range []string{"", "clear map", "DELETE", "CLEAR"} {
		if _, err := app.ClearMapElements(phrase, true); err == nil {
			t.Fatalf("expected error for confirmation phrase %q", phrase)
		}
	}
	if got := app.GetMapElementCounts().Nodes; got != 1 {
		t.Fatalf("expected node preserved after rejected attempts, got %d", got)
	}

	// Exact phrase succeeds
	resp, err := app.ClearMapElements("CLEAR MAP", true)
	if err != nil {
		t.Fatalf("ClearMapElements failed: %v", err)
	}
	if resp.Deleted.Nodes != 1 || resp.Deleted.Networks != 1 || resp.Deleted.DrawItems != 1 || resp.Deleted.Lines != 1 || resp.Deleted.Pollings != 1 {
		t.Fatalf("unexpected deleted counts: %+v", resp.Deleted)
	}
	if !resp.PollingLogsCleared {
		t.Fatalf("expected PollingLogsCleared to be true")
	}

	after := app.GetMapElementCounts()
	if after.Nodes != 0 || after.Networks != 0 || after.DrawItems != 0 || after.Lines != 0 || after.Pollings != 0 {
		t.Fatalf("expected all counts 0 after clear, got %+v", after)
	}
	if app.HasUndoAutoLayout() {
		t.Fatalf("expected undo layout cleared")
	}
}
