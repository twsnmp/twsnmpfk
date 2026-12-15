package datastore

import (
	"io"
	"testing"

	gomibdb "github.com/twsnmp/go-mibdb"
)

func TestPrintHintedMIBIntVal(t *testing.T) {
	tests := []struct {
		val  int32
		hint string
		us   bool
		want string
	}{
		{1234, "d-3", false, "1.234"},
		{1234, "d-2", false, "12.34"},
		{1234, "d-1", false, "123.4"},
		{1234, "d-0", false, "1234"},
		{1, "d-3", false, "0.001"},
		{12, "d-3", false, "0.012"},
		{123, "d-3", false, "0.123"},
		{-1234, "d-3", false, "-1.234"},
	}
	for _, tt := range tests {
		got := PrintHintedMIBIntVal(tt.val, tt.hint, tt.us)
		if got != tt.want {
			t.Errorf("PrintHintedMIBIntVal(%d, %q, %v) = %q, want %q", tt.val, tt.hint, tt.us, got, tt.want)
		}
	}
}

func TestCiscoEnvMonMIBOIDs(t *testing.T) {
	f, err := conf.Open("conf/mib.txt")
	if err != nil {
		t.Fatalf("conf.Open(conf/mib.txt) err = %v", err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatalf("io.ReadAll err = %v", err)
	}
	mibdb, err := gomibdb.NewMIBDBFromStr(string(b), "")
	if err != nil {
		t.Fatalf("NewMIBDBFromStr err = %v", err)
	}

	tests := []struct {
		oid  string
		name string
	}{
		{".1.3.6.1.4.1.9.9.13.1.4.1.2.1015", "ciscoEnvMonFanStatusDescr.1015"},
		{".1.3.6.1.4.1.9.9.13.1.4.1.3.1015", "ciscoEnvMonFanState.1015"},
		{".1.3.6.1.4.1.9.9.13.1.5.1.2.1", "ciscoEnvMonSupplyStatusDescr.1"},
		{".1.3.6.1.4.1.9.9.13.1.5.1.3.1", "ciscoEnvMonSupplyState.1"},
	}

	for _, tc := range tests {
		if got := mibdb.OIDToName(tc.oid); got != tc.name {
			t.Errorf("OIDToName(%q) = %q, want %q", tc.oid, got, tc.name)
		}
		if got := mibdb.NameToOID(tc.name); got != tc.oid {
			t.Errorf("NameToOID(%q) = %q, want %q", tc.name, got, tc.oid)
		}
	}
}
