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
