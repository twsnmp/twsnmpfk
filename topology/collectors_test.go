package topology

import (
	"context"
	"strings"
	"testing"
)

func TestSNMPParsingHelpers(t *testing.T) {
	// 1. IPv4 ipNetToPhysicalPhysAddress
	ifIdx, ip, isV6, ok := ParseIPNetToPhysicalSuffix("10.1.4.192.168.1.55")
	if !ok || ifIdx != 10 || ip != "192.168.1.55" || isV6 {
		t.Errorf("IPv4 ipNetToPhysical parse failed: idx=%d ip=%s v6=%v ok=%v", ifIdx, ip, isV6, ok)
	}

	// 2. IPv6 NDP ipNetToPhysicalPhysAddress (fe80::1)
	v6Suffix := "12.2.16.254.128.0.0.0.0.0.0.0.0.0.0.0.0.0.1"
	ifIdx, ip, isV6, ok = ParseIPNetToPhysicalSuffix(v6Suffix)
	if !ok || ifIdx != 12 || ip != "fe80::1" || !isV6 {
		t.Errorf("IPv6 ipNetToPhysical parse failed: idx=%d ip=%s v6=%v ok=%v", ifIdx, ip, isV6, ok)
	}

	// 3. LLDP RemManAddr IPv4
	remKey, manIP := ParseLLDPManAddrSuffix(strings.Split("0.24.1.1.4.10.0.0.2", "."))
	if remKey != "0.24.1" || manIP != "10.0.0.2" {
		t.Errorf("LLDP ManAddr IPv4 failed: key=%s ip=%s", remKey, manIP)
	}

	// 4. InetCidrRoute NextHop (0.0.0.0/0 -> 10.0.0.1)
	nh, pfx, ok := ParseInetCidrRouteSuffix("1.4.0.0.0.0.0.2.0.0.1.4.10.0.0.1")
	if !ok || nh != "10.0.0.1" || pfx != 0 {
		t.Errorf("InetCidrRoute parse failed: nh=%s pfx=%d ok=%v", nh, pfx, ok)
	}

	// 5. STP Bridge ID (2-byte priority + 6-byte MAC)
	stpMAC := ParseSTPBridgeID([]byte{0x80, 0x00, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF})
	if stpMAC != "AA:BB:CC:DD:EE:FF" {
		t.Errorf("ParseSTPBridgeID = %q, want AA:BB:CC:DD:EE:FF", stpMAC)
	}
}

func TestOpenConfigGNMIParsers(t *testing.T) {
	ifJSON := `{
		"openconfig-interfaces:interfaces": {
			"interface": [
				{
					"name": "Port-Channel1",
					"state": {"ifindex": 100, "type": "iana-if-type:ieee8023adLag", "oper-status": "UP"}
				},
				{
					"name": "Ethernet1",
					"state": {"ifindex": 1, "type": "iana-if-type:ethernetCsmacd", "oper-status": "UP"},
					"openconfig-if-ethernet:ethernet": {
						"state": {
							"mac-address": "00:1c:73:00:00:01",
							"openconfig-if-aggregate:aggregate-id": "Port-Channel1"
						}
					},
					"subinterfaces": {
						"subinterface": [{
							"index": 0,
							"openconfig-if-ip:ipv4": {
								"addresses": {"address": [{"ip": "10.1.0.1"}]}
							}
						}]
					}
				}
			]
		}
	}`
	lldpJSON := `{
		"openconfig-lldp:lldp": {
			"state": {"system-name": "arista-leaf1", "chassis-id": "00:1c:73:00:00:01"},
			"interfaces": {
				"interface": [{
					"name": "Ethernet1",
					"neighbors": {
						"neighbor": [{
							"id": "1",
							"state": {
								"system-name": "arista-spine1",
								"chassis-id": "00:1c:73:00:00:99",
								"port-id": "Ethernet1",
								"management-address": "10.1.0.254"
							}
						}]
					}
				}]
			}
		}
	}`

	obs := &DeviceObservation{LAGMembers: make(map[int]int)}
	if err := ParseOpenConfigInterfacesJSON([]byte(ifJSON), obs); err != nil {
		t.Fatalf("ParseOpenConfigInterfacesJSON err=%v", err)
	}
	if err := ParseOpenConfigLLDPJSON([]byte(lldpJSON), obs); err != nil {
		t.Fatalf("ParseOpenConfigLLDPJSON err=%v", err)
	}

	if obs.SysName != "arista-leaf1" || obs.ChassisID != "00:1C:73:00:00:01" {
		t.Errorf("unexpected gNMI system identity: %+v", obs)
	}
	if obs.LAGMembers[1] != 100 {
		t.Errorf("expected Ethernet1 (ifIndex 1) to map to LAG 100, got %+v", obs.LAGMembers)
	}
	if len(obs.LLDPNeighbors) != 1 || obs.LLDPNeighbors[0].Protocol != "gNMI-LLDP" || obs.LLDPNeighbors[0].RemoteIP != "10.1.0.254" {
		t.Errorf("unexpected gNMI LLDP neighbors: %+v", obs.LLDPNeighbors)
	}
}

func TestSSHAllowlistAndParsers(t *testing.T) {
	if !IsAllowedReadOnlyCommand("show lldp neighbors detail") {
		t.Errorf("expected read-only Cisco command to be allowed")
	}
	for _, bad := range []string{
		"configure terminal",
		"reload",
		"show ip arp; rm -rf /",
		"ip -j neigh | cat /etc/shadow",
		"show running-config > /tmp/x",
	} {
		if IsAllowedReadOnlyCommand(bad) {
			t.Errorf("dangerous command %q must be rejected by allowlist", bad)
		}
	}

	ciscoLLDP := `------------------------------------------------
Local Intf: Gi0/1
Chassis id: aabb.ccdd.eeff
Port id: Gi0/24
Port Description: GigabitEthernet0/24
System Name: Floor-SW1
Management Addresses:
    IP: 192.168.10.2
`
	obs := &DeviceObservation{}
	ParseCiscoLLDPNeighborsDetail(ciscoLLDP, obs)
	if len(obs.LLDPNeighbors) != 1 || obs.LLDPNeighbors[0].RemoteChassis != "AA:BB:CC:DD:EE:FF" || obs.LLDPNeighbors[0].RemoteIP != "192.168.10.2" {
		t.Fatalf("Cisco LLDP parse failed: %+v", obs.LLDPNeighbors)
	}

	linuxNeigh := `[{"dst":"192.168.1.50","dev":"eth0","lladdr":"11:22:33:44:55:66","state":["REACHABLE"]},{"dst":"fe80::10","dev":"eth0","lladdr":"aa:bb:cc:dd:ee:01","state":["STALE"]}]`
	if err := ParseLinuxIPNeighJSON([]byte(linuxNeigh), obs); err != nil {
		t.Fatalf("ParseLinuxIPNeighJSON err=%v", err)
	}
	if len(obs.ARPNDPNeighbors) != 2 || !obs.ARPNDPNeighbors[1].IsIPv6 {
		t.Errorf("expected IPv4+IPv6 neighbors from ip -j neigh, got %+v", obs.ARPNDPNeighbors)
	}

	yamahaARP := `LAN1  192.168.100.25  00:a0:de:11:22:33  1050`
	ParseYamahaShowARP(yamahaARP, obs)
	if len(obs.ARPNDPNeighbors) != 3 || obs.ARPNDPNeighbors[2].MAC != "00:A0:DE:11:22:33" {
		t.Errorf("Yamaha ARP parse failed: %+v", obs.ARPNDPNeighbors)
	}
}

func TestSeedRecursiveExplorationBounds(t *testing.T) {
	graph := map[string][]string{
		"192.168.1.1": {"192.168.1.2", "8.8.8.8"}, // 8.8.8.8 must be blocked by RFC1918 filter
		"192.168.1.2": {"10.0.0.1"},
		"10.0.0.1":    {"10.0.0.2"}, // depth 3 (should be skipped when MaxDepth=2)
	}
	results := ExploreFromSeeds(context.Background(), SeedConfig{
		SeedIPs:  []string{"192.168.1.1"},
		MaxDepth: 2,
		MaxNodes: 50,
	}, func(_ context.Context, ip string, _ int) (*DeviceObservation, []string, error) {
		return &DeviceObservation{TargetIP: ip}, graph[ip], nil
	})

	visited := make(map[string]bool)
	for _, r := range results {
		visited[r.IP] = true
	}
	if !visited["192.168.1.1"] || !visited["192.168.1.2"] || !visited["10.0.0.1"] {
		t.Errorf("expected BFS up to depth 2, got %+v", visited)
	}
	if visited["8.8.8.8"] {
		t.Errorf("public IP 8.8.8.8 should have been blocked by AllowedCIDRs")
	}
	if visited["10.0.0.2"] {
		t.Errorf("depth 3 node 10.0.0.2 should have been bounded by MaxDepth=2")
	}
}

func TestTracerouteAndActiveParsers(t *testing.T) {
	obsList := CollectTracerouteObservations(context.Background(), []TargetDevice{
		{ID: "N1", IP: "10.20.0.50"},
	}, 5, func(_ string, ttl int) (string, bool, bool) {
		switch ttl {
		case 1:
			return "192.168.1.1", false, true
		case 2:
			return "10.20.0.1", false, true
		case 3:
			return "10.20.0.50", true, true
		default:
			return "", false, false
		}
	})
	if len(obsList) != 2 {
		t.Fatalf("expected 2 hop observations (gw->r2, r2->host), got %d: %+v", len(obsList), obsList)
	}
	if obsList[0].TargetIP != "192.168.1.1" || obsList[0].L3Neighbors[0].RemoteIP != "10.20.0.1" {
		t.Errorf("unexpected first hop: %+v", obsList[0])
	}

	banner, svcs := ParseSSDPResponse("HTTP/1.1 200 OK\r\nSERVER: Synology/DSM UPnP/1.0\r\nST: urn:schemas-upnp-org:device:MediaServer:1\r\n")
	if !strings.Contains(banner, "Synology") || len(svcs) != 1 {
		t.Errorf("ParseSSDPResponse failed: banner=%q svcs=%+v", banner, svcs)
	}
}

func TestCiscoPropVirtualLAGDetection(t *testing.T) {
	cases := []struct {
		ifc  InterfaceObs
		want bool
	}{
		{InterfaceObs{Name: "Po1", Descr: "Port-channel1", IfType: 53}, true},
		{InterfaceObs{Name: "Port-Channel1", IfType: 161}, true},
		{InterfaceObs{Name: "ae0", IfType: 53}, true},
		{InterfaceObs{Name: "Vlan10", Descr: "Vlan10", IfType: 53}, false},
		{InterfaceObs{Name: "Gi0/1", Descr: "GigabitEthernet0/1", IfType: 6}, false},
	}
	for _, tc := range cases {
		if got := isLAGInterface(&tc.ifc); got != tc.want {
			t.Errorf("isLAGInterface(%+v) = %v, want %v", tc.ifc, got, tc.want)
		}
	}
}

func TestSeedSkipsVisitedSecondaryIPs(t *testing.T) {
	probed := make(map[string]int)
	ExploreFromSeeds(context.Background(), SeedConfig{
		SeedIPs:  []string{"192.168.1.241"},
		MaxDepth: 2,
		MaxNodes: 20,
	}, func(_ context.Context, ip string, _ int) (*DeviceObservation, []string, error) {
		probed[ip]++
		if ip == "192.168.1.241" {
			return &DeviceObservation{
				TargetIP:    ip,
				IPAddresses: []string{"192.168.1.241", "10.100.1.1"},
				NextHopSeeds: []string{"10.100.1.1", "10.100.1.2"},
			}, nil, nil
		}
		return &DeviceObservation{TargetIP: ip}, nil, nil
	})
	if probed["10.100.1.1"] != 0 {
		t.Errorf("expected secondary self IP 10.100.1.1 to be skipped, probed=%d", probed["10.100.1.1"])
	}
	if probed["10.100.1.2"] != 1 {
		t.Errorf("expected neighbor 10.100.1.2 to be probed once, probed=%d", probed["10.100.1.2"])
	}
}
