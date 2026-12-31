package backend

import (
	"testing"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func TestDeviceMatchEVENGModels(t *testing.T) {
	datastore.LoadDeviceCatalog()

	cases := []struct {
		name   string
		net    *datastore.NetworkEnt
		wantID string
	}{
		{
			name: "Cisco IOSv Router",
			net: &datastore.NetworkEnt{
				Name:  "R-CORE",
				Descr: "Cisco IOS Software, IOSv Software (VIOS-ADVENTERPRISEK9-M), Version 15.9(3)M6, RELEASE SOFTWARE (fc1)",
				Ports: []datastore.PortEnt{
					{Name: "GigabitEthernet0/0"},
					{Name: "GigabitEthernet0/1"},
					{Name: "GigabitEthernet0/2"},
					{Name: "GigabitEthernet0/3"},
					{Name: "GigabitEthernet0/2.10"},
					{Name: "GigabitEthernet0/2.20"},
				},
			},
			wantID: "cisco-iosv",
		},
		{
			name: "Cisco IOSvL2 4-port",
			net: &datastore.NetworkEnt{
				Name:  "SW-ACC1",
				Descr: "Cisco IOS Software, vios_l2 Software (vios_l2-ADVENTERPRISEK9-M), Experimental Version 15.2",
				Ports: []datastore.PortEnt{
					{Name: "GigabitEthernet0/0"},
					{Name: "GigabitEthernet0/1"},
					{Name: "GigabitEthernet0/2"},
					{Name: "GigabitEthernet0/3"},
				},
			},
			wantID: "cisco-iosvl2-4p",
		},
		{
			name: "Cisco IOSvL2 8-port with LAG",
			net: &datastore.NetworkEnt{
				Name:  "SW-CORE1",
				Descr: "Cisco IOS Software, vios_l2 Software (vios_l2-ADVENTERPRISEK9-M), Experimental Version 15.2",
				Ports: []datastore.PortEnt{
					{Name: "GigabitEthernet0/0"},
					{Name: "GigabitEthernet0/1"},
					{Name: "GigabitEthernet0/2"},
					{Name: "GigabitEthernet0/3"},
					{Name: "GigabitEthernet1/0"},
					{Name: "GigabitEthernet1/1"},
					{Name: "GigabitEthernet1/2"},
					{Name: "GigabitEthernet1/3"},
					{Name: "Po1", IsLAG: true},
					{Name: "Po2", IsLAG: true},
				},
			},
			wantID: "cisco-iosvl2-8p",
		},
		{
			name: "Arista vEOS-lab",
			net: &datastore.NetworkEnt{
				Name:  "SW-DIST-VEOS",
				Descr: "Arista Networks EOS version 4.29.2F running on an Arista vEOS-lab 20 00 bridge(2)",
				Ports: []datastore.PortEnt{
					{Name: "Ethernet1"},
					{Name: "Ethernet2"},
					{Name: "to-PC4"},
					{Name: "Management1"},
					{Name: "Port-Channel1", IsLAG: true},
				},
			},
			wantID: "arista-veos-lab",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := MatchDeviceLocal(tc.net)
			if res.ModelID != tc.wantID {
				t.Fatalf("got ModelID=%q (score=%d, by=%s), want %q", res.ModelID, res.Score, res.MatchedBy, tc.wantID)
			}
		})
	}
}

func TestMatchPortToDeviceDef(t *testing.T) {
	datastore.LoadDeviceCatalog()

	iosv := datastore.GetDeviceModel("cisco-iosv")
	if p := MatchPortToDeviceDef("GigabitEthernet0/2", iosv); p == nil || p.ID != "gi0/2" {
		t.Fatalf("expected GigabitEthernet0/2 -> gi0/2, got %+v", p)
	}
	if p := MatchPortToDeviceDef("Gi0/1", iosv); p == nil || p.ID != "gi0/1" {
		t.Fatalf("expected Gi0/1 -> gi0/1, got %+v", p)
	}
	if p := MatchPortToDeviceDef("GigabitEthernet0/2.10", iosv); p != nil {
		t.Fatalf("expected subinterface GigabitEthernet0/2.10 to remain unmatched, got %+v", p)
	}

	veos := datastore.GetDeviceModel("arista-veos-lab")
	if p := MatchPortToDeviceDef("Ethernet1", veos); p == nil || p.ID != "eth1" {
		t.Fatalf("expected Ethernet1 -> eth1, got %+v", p)
	}
	if p := MatchPortToDeviceDef("Management1", veos); p == nil || p.ID != "management1" {
		t.Fatalf("expected Management1 -> management1, got %+v", p)
	}
	if p := MatchPortToDeviceDef("to-PC4", veos); p != nil {
		t.Fatalf("expected alias port to-PC4 to remain unmatched, got %+v", p)
	}
}
