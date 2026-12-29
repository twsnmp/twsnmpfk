package polling

import (
	"context"
	"os"
	"sync"
	"testing"

	gosnmp "github.com/gosnmp/gosnmp"
	"github.com/twsnmp/twsnmpfk/datastore"
)

func TestApplyIfXTableVariables(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_snmp_ifx_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)
	defer datastore.CloseDB()

	// 1. NoSuchObject / NoSuchInstance must not overwrite 32-bit counters with 0.
	lrMissing := map[string]interface{}{
		"ifInOctets.1":      float64(12345),
		"ifOutOctets.1":     float64(67890),
		"ifInNUcastPkts.1":  float64(10),
		"ifOutNUcastPkts.1": float64(20),
	}
	varsMissing := []gosnmp.SnmpPDU{
		{Name: datastore.MIBDB.NameToOID("ifHCInOctets.1"), Type: gosnmp.NoSuchObject, Value: nil},
		{Name: datastore.MIBDB.NameToOID("ifHCOutOctets.1"), Type: gosnmp.NoSuchInstance, Value: nil},
		{Name: datastore.MIBDB.NameToOID("ifHCInMulticastPkts.1"), Type: gosnmp.NoSuchObject, Value: nil},
		{Name: datastore.MIBDB.NameToOID("ifHCOutBroadcastPkts.1"), Type: gosnmp.Null, Value: nil},
	}
	applyIfXTableVariables(lrMissing, "1", varsMissing)
	if lrMissing["ifInOctets.1"] != float64(12345) {
		t.Errorf("ifInOctets.1 was overwritten: got %v, want 12345", lrMissing["ifInOctets.1"])
	}
	if lrMissing["ifOutOctets.1"] != float64(67890) {
		t.Errorf("ifOutOctets.1 was overwritten: got %v, want 67890", lrMissing["ifOutOctets.1"])
	}
	if lrMissing["ifInNUcastPkts.1"] != float64(10) || lrMissing["ifOutNUcastPkts.1"] != float64(20) {
		t.Errorf("NUcastPkts were overwritten: in=%v out=%v", lrMissing["ifInNUcastPkts.1"], lrMissing["ifOutNUcastPkts.1"])
	}

	// 2. Valid 64-bit counters overwrite 32-bit counters and keep In/Out NUcastPkts in the right direction.
	lrValid := map[string]interface{}{
		"ifInOctets.103":  float64(100),
		"ifOutOctets.103": float64(200),
	}
	varsValid := []gosnmp.SnmpPDU{
		{Name: datastore.MIBDB.NameToOID("ifHCInOctets.103"), Type: gosnmp.Counter64, Value: uint64(5000000000)},
		{Name: datastore.MIBDB.NameToOID("ifHCOutOctets.103"), Type: gosnmp.Counter64, Value: uint64(6000000000)},
		{Name: datastore.MIBDB.NameToOID("ifHCInMulticastPkts.103"), Type: gosnmp.Counter64, Value: uint64(11)},
		{Name: datastore.MIBDB.NameToOID("ifHCInBroadcastPkts.103"), Type: gosnmp.Counter64, Value: uint64(22)},
		{Name: datastore.MIBDB.NameToOID("ifHCOutMulticastPkts.103"), Type: gosnmp.Counter64, Value: uint64(33)},
		{Name: datastore.MIBDB.NameToOID("ifHCOutBroadcastPkts.103"), Type: gosnmp.Counter64, Value: uint64(44)},
	}
	applyIfXTableVariables(lrValid, "103", varsValid)
	if lrValid["ifInOctets.103"] != float64(5000000000) {
		t.Errorf("ifInOctets.103 = %v, want 5000000000", lrValid["ifInOctets.103"])
	}
	if lrValid["ifOutOctets.103"] != float64(6000000000) {
		t.Errorf("ifOutOctets.103 = %v, want 6000000000", lrValid["ifOutOctets.103"])
	}
	if lrValid["ifInNUcastPkts.103"] != float64(33) {
		t.Errorf("ifInNUcastPkts.103 = %v, want 33", lrValid["ifInNUcastPkts.103"])
	}
	if lrValid["ifOutNUcastPkts.103"] != float64(77) {
		t.Errorf("ifOutNUcastPkts.103 = %v, want 77", lrValid["ifOutNUcastPkts.103"])
	}
}

func TestGetSnmpAgentNoneDisabled(t *testing.T) {
	disabled := &datastore.NodeEnt{
		IP:        "192.168.1.50",
		SnmpMode:  "none",
		Community: "public",
	}
	if getSnmpAgent(disabled) != nil {
		t.Error("expected nil agent when SnmpMode is none")
	}
	enabled := &datastore.NodeEnt{
		IP:        "192.168.1.51",
		SnmpMode:  "v2c",
		Community: "public",
	}
	if getSnmpAgent(enabled) == nil {
		t.Error("expected non-nil agent when SnmpMode is v2c")
	}
}
