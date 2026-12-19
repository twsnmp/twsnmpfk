package backend

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func TestUpdateLineState(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_map_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)

	// 1. ノードの作成
	node1 := &datastore.NodeEnt{
		Name:  "Node1",
		State: "normal",
	}
	if err := datastore.AddNode(node1); err != nil {
		t.Fatal(err)
	}

	node2 := &datastore.NodeEnt{
		Name:  "Node2",
		State: "repair",
	}
	if err := datastore.AddNode(node2); err != nil {
		t.Fatal(err)
	}

	// 2. ポーリング未指定のラインのテスト
	line1 := &datastore.LineEnt{
		NodeID1: node1.ID,
		NodeID2: node2.ID,
	}
	if err := datastore.AddLine(line1); err != nil {
		t.Fatal(err)
	}

	UpdateLineState()

	l1 := datastore.GetLine(line1.ID)
	if l1 == nil {
		t.Fatal("line1 not found")
	}
	if l1.State1 != "normal" {
		t.Errorf("expected line1.State1 to be 'normal', got '%s'", l1.State1)
	}
	if l1.State2 != "repair" {
		t.Errorf("expected line1.State2 to be 'repair', got '%s'", l1.State2)
	}

	// 3. ノード再確認時 (node2.State = "unknown")
	node2.State = "unknown"
	UpdateLineState()

	l1 = datastore.GetLine(line1.ID)
	if l1.State2 != "unknown" {
		t.Errorf("expected line1.State2 to reflect node unknown, got '%s'", l1.State2)
	}

	// 4. ポーリング指定ありのラインのテスト
	poll1 := &datastore.PollingEnt{
		NodeID: node1.ID,
		Name:   "PING",
		State:  "normal",
	}
	if err := datastore.AddPolling(poll1); err != nil {
		t.Fatal(err)
	}

	line2 := &datastore.LineEnt{
		NodeID1:    node1.ID,
		PollingID1: poll1.ID,
		NodeID2:    node2.ID,
	}
	if err := datastore.AddLine(line2); err != nil {
		t.Fatal(err)
	}

	UpdateLineState()
	l2 := datastore.GetLine(line2.ID)
	if l2 == nil {
		t.Fatal("line2 not found")
	}
	if l2.State1 != "normal" {
		t.Errorf("expected line2.State1 to be 'normal', got '%s'", l2.State1)
	}

	// node1 を unknown にした場合、ポーリング指定があっても unknown が反映されること
	node1.State = "unknown"
	UpdateLineState()
	l2 = datastore.GetLine(line2.ID)
	if l2.State1 != "unknown" {
		t.Errorf("expected line2.State1 to be 'unknown' when node is unknown, got '%s'", l2.State1)
	}
	datastore.CloseDB()
}

func TestUpdateLineStateInfoFormatting(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_map_info_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)
	defer datastore.CloseDB()

	n1 := &datastore.NodeEnt{Name: "N1", State: "normal"}
	n2 := &datastore.NodeEnt{Name: "N2", State: "normal"}
	if err := datastore.AddNode(n1); err != nil {
		t.Fatal(err)
	}
	if err := datastore.AddNode(n2); err != nil {
		t.Fatal(err)
	}

	// 1. Traffic polling (bps + obps in Bytes/sec -> displayed in bits/sec) preserves static Info and clamps Width >= 1
	pTraffic := &datastore.PollingEnt{
		NodeID: n1.ID,
		Name:   "Traffic",
		Type:   "snmp",
		Mode:   "traffic",
		State:  "normal",
	}
	if err := datastore.AddPolling(pTraffic); err != nil {
		t.Fatal(err)
	}
	pTraffic.Result = map[string]interface{}{
		"bps":  float64(100),
		"obps": float64(5000000),
	}
	lineTraffic := &datastore.LineEnt{
		NodeID1:   n1.ID,
		NodeID2:   n2.ID,
		PollingID: pTraffic.ID,
		Width:     1,
		Info:      "Uplink",
	}
	if err := datastore.AddLine(lineTraffic); err != nil {
		t.Fatal(err)
	}

	// 1b. SNMP ps mode polling (ifHCInOctets/ifHCOutOctets *_PS) and total-based Width
	pPS := &datastore.PollingEnt{
		NodeID: n1.ID,
		Name:   "PS Traffic",
		Type:   "snmp",
		Mode:   "ps",
		State:  "normal",
	}
	if err := datastore.AddPolling(pPS); err != nil {
		t.Fatal(err)
	}
	pPS.Result = map[string]interface{}{
		"ifHCInOctets.103_PS":  float64(17127412),
		"ifHCOutOctets.103_PS": float64(4073135),
	}
	linePS := &datastore.LineEnt{
		NodeID1:   n1.ID,
		NodeID2:   n2.ID,
		PollingID: pPS.ID,
		Width:     1,
	}
	if err := datastore.AddLine(linePS); err != nil {
		t.Fatal(err)
	}

	// 1c. Zero traffic does not fall back to RTT and shows 0 bps / 0 bps
	pZero := &datastore.PollingEnt{
		NodeID: n1.ID,
		Name:   "Zero Traffic",
		Type:   "snmp",
		Mode:   "traffic",
		State:  "normal",
	}
	if err := datastore.AddPolling(pZero); err != nil {
		t.Fatal(err)
	}
	pZero.Result = map[string]interface{}{
		"bps":  float64(0),
		"obps": float64(0),
		"rtt":  float64(2500000),
	}
	lineZero := &datastore.LineEnt{
		NodeID1:   n1.ID,
		NodeID2:   n2.ID,
		PollingID: pZero.ID,
		Width:     1,
	}
	if err := datastore.AddLine(lineZero); err != nil {
		t.Fatal(err)
	}

	// 1d. Single-direction traffic (e.g. NetFlow bps only) and Out-heavy Width calculation
	pSingle := &datastore.PollingEnt{
		NodeID: n1.ID,
		Name:   "Single Traffic",
		Type:   "netflow",
		Mode:   "traffic",
		State:  "normal",
	}
	if err := datastore.AddPolling(pSingle); err != nil {
		t.Fatal(err)
	}
	pSingle.Result = map[string]interface{}{
		"bps": float64(1000000),
	}
	lineSingle := &datastore.LineEnt{
		NodeID1:   n1.ID,
		NodeID2:   n2.ID,
		PollingID: pSingle.ID,
		Width:     1,
	}
	if err := datastore.AddLine(lineSingle); err != nil {
		t.Fatal(err)
	}

	pOutHeavy := &datastore.PollingEnt{
		NodeID: n1.ID,
		Name:   "Out Heavy",
		Type:   "snmp",
		Mode:   "traffic",
		State:  "normal",
	}
	if err := datastore.AddPolling(pOutHeavy); err != nil {
		t.Fatal(err)
	}
	pOutHeavy.Result = map[string]interface{}{
		"bps":  float64(100),
		"obps": float64(30 * 1024 * 1024),
	}
	lineOutHeavy := &datastore.LineEnt{
		NodeID1:   n1.ID,
		NodeID2:   n2.ID,
		PollingID: pOutHeavy.ID,
		Width:     1,
	}
	if err := datastore.AddLine(lineOutHeavy); err != nil {
		t.Fatal(err)
	}

	// 2. PING RTT + loss formatting
	pPing := &datastore.PollingEnt{
		NodeID: n1.ID,
		Name:   "Ping",
		Type:   "ping",
		Mode:   "smoke",
		State:  "warn",
	}
	if err := datastore.AddPolling(pPing); err != nil {
		t.Fatal(err)
	}
	pPing.Result = map[string]interface{}{
		"rtt":  float64(1500000),
		"loss": float64(10),
	}
	linePing := &datastore.LineEnt{
		NodeID1:   n1.ID,
		NodeID2:   n2.ID,
		PollingID: pPing.ID,
		Width:     2,
	}
	if err := datastore.AddLine(linePing); err != nil {
		t.Fatal(err)
	}

	// 3. PPS, rate, val, count, and state fallback
	pPps := &datastore.PollingEnt{NodeID: n1.ID, Name: "PPS", Type: "snmp", State: "normal"}
	pRate := &datastore.PollingEnt{NodeID: n1.ID, Name: "Rate", Type: "snmp", State: "normal"}
	pVal := &datastore.PollingEnt{NodeID: n1.ID, Name: "Val", Type: "snmp", State: "normal"}
	pCount := &datastore.PollingEnt{NodeID: n1.ID, Name: "Count", Type: "syslog", State: "normal"}
	pStateOnly := &datastore.PollingEnt{NodeID: n1.ID, Name: "StateOnly", Type: "tcp", State: "high"}
	for _, p := range []*datastore.PollingEnt{pPps, pRate, pVal, pCount, pStateOnly} {
		if err := datastore.AddPolling(p); err != nil {
			t.Fatal(err)
		}
	}
	pPps.Result = map[string]interface{}{"pps": float64(1250)}
	pRate.Result = map[string]interface{}{"rate": float64(98.5)}
	pVal.Result = map[string]interface{}{"val": float64(42)}
	pCount.Result = map[string]interface{}{"count": float64(7)}

	addTestLine := func(pid string) *datastore.LineEnt {
		l := &datastore.LineEnt{NodeID1: n1.ID, NodeID2: n2.ID, PollingID: pid, Width: 2}
		if err := datastore.AddLine(l); err != nil {
			t.Fatal(err)
		}
		return l
	}
	lPps := addTestLine(pPps.ID)
	lRate := addTestLine(pRate.ID)
	lVal := addTestLine(pVal.ID)
	lCount := addTestLine(pCount.ID)
	lStateOnly := addTestLine(pStateOnly.ID)

	UpdateLineState()

	gotTraffic := datastore.GetLine(lineTraffic.ID)
	wantTrafficInfo := "800 bps / 40.0 Mbps"
	if gotTraffic.PollingInfo != wantTrafficInfo {
		t.Errorf("got PollingInfo=%q, want %q", gotTraffic.PollingInfo, wantTrafficInfo)
	}
	if gotTraffic.Info != "Uplink" {
		t.Errorf("expected static Info='Uplink' preserved, got %q", gotTraffic.Info)
	}
	if gotTraffic.Width != 1 {
		t.Errorf("expected minimum Width=1 for low traffic, got %d", gotTraffic.Width)
	}

	gotPS := datastore.GetLine(linePS.ID)
	if gotPS.PollingInfo != "137.0 Mbps / 32.6 Mbps" {
		t.Errorf("unexpected ps PollingInfo: got %q, want %q", gotPS.PollingInfo, "137.0 Mbps / 32.6 Mbps")
	}
	if gotPS.Width != 2 {
		t.Errorf("expected ps Width=2 from In+Out total, got %d", gotPS.Width)
	}

	gotZero := datastore.GetLine(lineZero.ID)
	if gotZero.PollingInfo != "0 bps / 0 bps" {
		t.Errorf("unexpected zero traffic PollingInfo: got %q, want %q", gotZero.PollingInfo, "0 bps / 0 bps")
	}

	gotSingle := datastore.GetLine(lineSingle.ID)
	if gotSingle.PollingInfo != "8.0 Mbps" {
		t.Errorf("unexpected single-direction PollingInfo: got %q, want %q", gotSingle.PollingInfo, "8.0 Mbps")
	}

	gotOutHeavy := datastore.GetLine(lineOutHeavy.ID)
	if gotOutHeavy.Width != 3 {
		t.Errorf("expected Out-heavy Width=3 from In+Out total, got %d", gotOutHeavy.Width)
	}

	gotPing := datastore.GetLine(linePing.ID)
	if gotPing.PollingInfo != "1.5 ms (10% loss)" || gotPing.State != "warn" {
		t.Errorf("unexpected ping line state: %+v", gotPing)
	}
	if datastore.GetLine(lPps.ID).PollingInfo != "1,250PPS" {
		t.Errorf("unexpected pps PollingInfo: %q", datastore.GetLine(lPps.ID).PollingInfo)
	}
	if datastore.GetLine(lRate.ID).PollingInfo != "98.5%" {
		t.Errorf("unexpected rate PollingInfo: %q", datastore.GetLine(lRate.ID).PollingInfo)
	}
	if datastore.GetLine(lVal.ID).PollingInfo != "42" {
		t.Errorf("unexpected val PollingInfo: %q", datastore.GetLine(lVal.ID).PollingInfo)
	}
	if datastore.GetLine(lCount.ID).PollingInfo != "7" {
		t.Errorf("unexpected count PollingInfo: %q", datastore.GetLine(lCount.ID).PollingInfo)
	}
	if datastore.GetLine(lStateOnly.ID).PollingInfo != "HIGH" {
		t.Errorf("unexpected state-only PollingInfo: %q", datastore.GetLine(lStateOnly.ID).PollingInfo)
	}

	// Clearing PollingID resets PollingInfo
	gotTraffic.PollingID = ""
	UpdateLineState()
	if gotTraffic.PollingInfo != "" {
		t.Errorf("expected PollingInfo cleared when PollingID is empty, got %q", gotTraffic.PollingInfo)
	}
}
