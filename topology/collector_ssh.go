package topology

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"
)

// SSHExecFunc abstracts executing a single read-only command against a target over SSH.
type SSHExecFunc func(ctx context.Context, target TargetDevice, cmd string) (string, error)

// AllowedReadOnlySSHCommands defines the strict allowlist of read-only topology discovery commands.
// Any command not present in this map is refused by SSHCollector.
var AllowedReadOnlySSHCommands = map[string]bool{
	// Cisco IOS / IOS-XE / NX-OS
	"show lldp neighbors detail": true,
	"show cdp neighbors detail":  true,
	"show ip arp":                true,
	"show ip route":              true,
	"show interfaces status":     true,
	// Yamaha RTX / SWX
	"show status lan":            true,
	"show arp":                   true,
	"show status switch control": true,
	// Linux / OpenWrt
	"lldpctl -f json": true,
	"ip -j neigh":     true,
	"ip -j route":     true,
	"ip -j addr":      true,
}

// IsAllowedReadOnlyCommand validates that a command is strictly on the read-only allowlist
// and contains no shell metacharacters.
func IsAllowedReadOnlyCommand(cmd string) bool {
	trimmed := strings.TrimSpace(cmd)
	if trimmed == "" {
		return false
	}
	if strings.ContainsAny(trimmed, ";|&`$><\n\r") {
		return false
	}
	return AllowedReadOnlySSHCommands[trimmed]
}

// SSHCollector supplements topology discovery for SNMP-disabled devices using strict read-only SSH CLI commands.
type SSHCollector struct {
	ExecFunc SSHExecFunc
	Vendor   string // optional hint: "cisco", "yamaha", "linux", "openwrt", or "" (auto-probe)
	Cache    *ObservationCache
}

// NewSSHCollector creates an SSHCollector backed by the provided SSH execution callback.
func NewSSHCollector(execFn SSHExecFunc, cache *ObservationCache) *SSHCollector {
	return &SSHCollector{
		ExecFunc: execFn,
		Cache:    cache,
	}
}

func (c *SSHCollector) Name() string { return "ssh" }

func (c *SSHCollector) CanCollect(target TargetDevice) bool {
	if c.ExecFunc == nil || target.IP == "" || target.Unmanaged {
		return false
	}
	return target.SSHUser != "" || target.User != "" || target.Password != ""
}

func (c *SSHCollector) Collect(ctx context.Context, target TargetDevice) (*DeviceObservation, error) {
	if !c.CanCollect(target) {
		return nil, fmt.Errorf("ssh collector: target %s lacks SSH configuration", target.IP)
	}
	cacheKey := fmt.Sprintf("ssh:%s:%s", target.IP, target.ID)
	if obs, ok := c.Cache.Get(cacheKey); ok {
		return obs, nil
	}

	targetID := target.ID
	if target.IsNetwork && targetID != "" && !strings.HasPrefix(targetID, "NET:") {
		targetID = "NET:" + targetID
	}
	obs := &DeviceObservation{
		TargetID:    targetID,
		TargetIP:    target.IP,
		Source:      "ssh",
		CollectedAt: time.Now().Unix(),
		LAGMembers:  make(map[int]int),
	}

	run := func(cmd string) (string, bool) {
		if !IsAllowedReadOnlyCommand(cmd) {
			return "", false
		}
		out, err := c.ExecFunc(ctx, target, cmd)
		if err != nil || strings.TrimSpace(out) == "" {
			return "", false
		}
		return out, true
	}

	vendor := strings.ToLower(c.Vendor)
	if vendor == "" {
		vendor = detectSSHVendorHint(target.Name)
	}

	switch vendor {
	case "cisco":
		if out, ok := run("show lldp neighbors detail"); ok {
			ParseCiscoLLDPNeighborsDetail(out, obs)
		}
		if out, ok := run("show cdp neighbors detail"); ok {
			ParseCiscoCDPNeighborsDetail(out, obs)
		}
		if out, ok := run("show ip arp"); ok {
			ParseCiscoIPARP(out, obs)
		}
		if out, ok := run("show ip route"); ok {
			ParseCiscoIPRoute(out, obs)
		}
	case "yamaha":
		if out, ok := run("show arp"); ok {
			ParseYamahaShowARP(out, obs)
		}
		if out, ok := run("show ip route"); ok {
			ParseCiscoIPRoute(out, obs)
		}
	default: // Linux / OpenWrt / Generic auto-probe
		if out, ok := run("lldpctl -f json"); ok {
			_ = ParseLinuxLLDPctlJSON([]byte(out), obs)
		}
		if out, ok := run("ip -j neigh"); ok {
			_ = ParseLinuxIPNeighJSON([]byte(out), obs)
		}
		if out, ok := run("ip -j route"); ok {
			_ = ParseLinuxIPRouteJSON([]byte(out), obs)
		}
		// Fallback to Cisco CLI if Linux JSON commands produced no data
		if len(obs.LLDPNeighbors) == 0 && len(obs.ARPNDPNeighbors) == 0 && len(obs.L3Neighbors) == 0 {
			if out, ok := run("show lldp neighbors detail"); ok {
				ParseCiscoLLDPNeighborsDetail(out, obs)
			}
			if out, ok := run("show cdp neighbors detail"); ok {
				ParseCiscoCDPNeighborsDetail(out, obs)
			}
			if out, ok := run("show ip arp"); ok {
				ParseCiscoIPARP(out, obs)
			}
		}
	}

	c.Cache.Set(cacheKey, obs)
	return obs, nil
}

func detectSSHVendorHint(name string) string {
	ln := strings.ToLower(name)
	switch {
	case strings.Contains(ln, "rtx") || strings.Contains(ln, "swx") || strings.Contains(ln, "yamaha"):
		return "yamaha"
	case strings.Contains(ln, "cisco") || strings.Contains(ln, "catalyst") || strings.Contains(ln, "nexus"):
		return "cisco"
	default:
		return ""
	}
}

// -----------------------------------------------------------------------------
// Exported CLI Output Parsers (Pure functions for deterministic unit testing)
// -----------------------------------------------------------------------------

var (
	reIPv4 = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
)

// ParseCiscoLLDPNeighborsDetail parses Cisco IOS/NX-OS `show lldp neighbors detail` output.
func ParseCiscoLLDPNeighborsDetail(output string, obs *DeviceObservation) {
	blocks := regexp.MustCompile(`(?m)^-{5,}`).Split(output, -1)
	for _, blk := range blocks {
		blk = strings.TrimSpace(blk)
		if blk == "" {
			continue
		}
		nb := NeighborObs{Protocol: "SSH-LLDP"}
		for _, line := range strings.Split(blk, "\n") {
			line = strings.TrimSpace(line)
			switch {
			case strings.HasPrefix(line, "Local Intf:"):
				nb.LocalPortName = strings.TrimSpace(strings.TrimPrefix(line, "Local Intf:"))
				nb.LocalPortID = nb.LocalPortName
			case strings.HasPrefix(line, "Chassis id:"):
				raw := strings.TrimSpace(strings.TrimPrefix(line, "Chassis id:"))
				if m := NormalizeMAC(raw); m != "" {
					nb.RemoteChassis = m
				} else {
					nb.RemoteChassis = raw
				}
			case strings.HasPrefix(line, "Port id:"):
				nb.RemotePortID = strings.TrimSpace(strings.TrimPrefix(line, "Port id:"))
				if nb.RemotePortName == "" {
					nb.RemotePortName = nb.RemotePortID
				}
			case strings.HasPrefix(line, "Port Description:"):
				desc := strings.TrimSpace(strings.TrimPrefix(line, "Port Description:"))
				if desc != "" && !strings.EqualFold(desc, "not advertised") {
					nb.RemotePortName = desc
				}
			case strings.HasPrefix(line, "System Name:"):
				nb.RemoteSysName = strings.TrimSpace(strings.TrimPrefix(line, "System Name:"))
			case strings.HasPrefix(line, "IP:") || strings.HasPrefix(line, "Management Address:"):
				if m := reIPv4.FindString(line); m != "" && isUsableDeviceIP(m) {
					nb.RemoteIP = m
					obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, m)
				}
			}
		}
		if nb.RemoteChassis != "" || nb.RemoteSysName != "" || nb.RemoteIP != "" {
			obs.LLDPNeighbors = append(obs.LLDPNeighbors, nb)
		}
	}
}

// ParseCiscoCDPNeighborsDetail parses Cisco `show cdp neighbors detail` output.
func ParseCiscoCDPNeighborsDetail(output string, obs *DeviceObservation) {
	blocks := regexp.MustCompile(`(?m)^-{5,}`).Split(output, -1)
	for _, blk := range blocks {
		blk = strings.TrimSpace(blk)
		if blk == "" {
			continue
		}
		nb := NeighborObs{Protocol: "SSH-CDP"}
		for _, line := range strings.Split(blk, "\n") {
			line = strings.TrimSpace(line)
			switch {
			case strings.HasPrefix(line, "Device ID:"):
				nb.RemoteSysName = strings.TrimSpace(strings.TrimPrefix(line, "Device ID:"))
			case strings.HasPrefix(line, "IP address:") || strings.HasPrefix(line, "IPv4 Address:"):
				if m := reIPv4.FindString(line); m != "" && isUsableDeviceIP(m) && nb.RemoteIP == "" {
					nb.RemoteIP = m
					obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, m)
				}
			case strings.HasPrefix(line, "Platform:"):
				nb.RemotePlatform = strings.TrimSpace(strings.TrimPrefix(line, "Platform:"))
			case strings.HasPrefix(line, "Interface:"):
				// Interface: GigabitEthernet0/1,  Port ID (outgoing port): GigabitEthernet0/24
				parts := strings.Split(line, ",")
				if len(parts) >= 1 {
					nb.LocalPortName = strings.TrimSpace(strings.TrimPrefix(parts[0], "Interface:"))
					nb.LocalPortID = nb.LocalPortName
				}
				if len(parts) >= 2 {
					if idx := strings.Index(parts[1], ":"); idx >= 0 {
						rp := strings.TrimSpace(parts[1][idx+1:])
						nb.RemotePortID = rp
						nb.RemotePortName = rp
					}
				}
			}
		}
		if nb.RemoteSysName != "" || nb.RemoteIP != "" {
			obs.CDPNeighbors = append(obs.CDPNeighbors, nb)
		}
	}
}

// ParseCiscoIPARP parses Cisco `show ip arp` table lines.
func ParseCiscoIPARP(output string, obs *DeviceObservation) {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		// Internet  192.168.1.10   5   0011.2233.4455  ARPA   GigabitEthernet0/1
		if len(fields) < 5 || !strings.EqualFold(fields[0], "Internet") {
			continue
		}
		ip := fields[1]
		mac := NormalizeMAC(fields[3])
		if isUsableDeviceIP(ip) && mac != "" {
			obs.ARPNDPNeighbors = append(obs.ARPNDPNeighbors, ARPNDPObs{
				IP:  ip,
				MAC: mac,
			})
			obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, ip)
		}
	}
}

// ParseCiscoIPRoute extracts next-hop router IPs from Cisco/Yamaha `show ip route` output.
func ParseCiscoIPRoute(output string, obs *DeviceObservation) {
	seen := make(map[string]bool)
	reVia := regexp.MustCompile(`(?i)(?:via|gateway)\s+((?:\d{1,3}\.){3}\d{1,3})`)
	for _, line := range strings.Split(output, "\n") {
		m := reVia.FindStringSubmatch(line)
		if len(m) < 2 {
			continue
		}
		nh := m[1]
		if !isUsableDeviceIP(nh) || seen[nh] {
			continue
		}
		seen[nh] = true
		proto := "Route"
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "O") {
			proto = "OSPF"
		} else if strings.HasPrefix(trimmed, "B") {
			proto = "BGP"
		}
		obs.L3Neighbors = append(obs.L3Neighbors, L3NeighborObs{
			Protocol: proto,
			RemoteIP: nh,
			State:    "active",
		})
		obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, nh)
	}
}

// ParseYamahaShowARP parses Yamaha RTX `show arp` lines.
func ParseYamahaShowARP(output string, obs *DeviceObservation) {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		// Example: LAN1  192.168.100.10  aa:bb:cc:dd:ee:ff  1199
		var ip, mac string
		for _, f := range fields {
			if ip == "" && net.ParseIP(f) != nil {
				ip = f
			} else if mac == "" {
				if nm := NormalizeMAC(f); nm != "" {
					mac = nm
				}
			}
		}
		if isUsableDeviceIP(ip) && mac != "" {
			obs.ARPNDPNeighbors = append(obs.ARPNDPNeighbors, ARPNDPObs{
				IP:  ip,
				MAC: mac,
			})
			obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, ip)
		}
	}
}

// ParseLinuxIPNeighJSON parses `ip -j neigh` output (supports IPv4 ARP and IPv6 NDP).
func ParseLinuxIPNeighJSON(raw []byte, obs *DeviceObservation) error {
	var entries []struct {
		Dst    string   `json:"dst"`
		Dev    string   `json:"dev"`
		LLAddr string   `json:"lladdr"`
		State  []string `json:"state"`
	}
	if err := json.Unmarshal(raw, &entries); err != nil {
		return err
	}
	for _, e := range entries {
		mac := NormalizeMAC(e.LLAddr)
		if mac == "" || !isUsableDeviceIP(e.Dst) {
			continue
		}
		isV6 := strings.Contains(e.Dst, ":")
		obs.ARPNDPNeighbors = append(obs.ARPNDPNeighbors, ARPNDPObs{
			IP:     e.Dst,
			MAC:    mac,
			IsIPv6: isV6,
		})
		if !isV6 {
			obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, e.Dst)
		}
	}
	return nil
}

// ParseLinuxIPRouteJSON parses `ip -j route` output.
func ParseLinuxIPRouteJSON(raw []byte, obs *DeviceObservation) error {
	var entries []struct {
		Dst     string `json:"dst"`
		Gateway string `json:"gateway"`
		Dev     string `json:"dev"`
	}
	if err := json.Unmarshal(raw, &entries); err != nil {
		return err
	}
	seen := make(map[string]bool)
	for _, e := range entries {
		if e.Gateway == "" || !isUsableDeviceIP(e.Gateway) || seen[e.Gateway] {
			continue
		}
		seen[e.Gateway] = true
		obs.L3Neighbors = append(obs.L3Neighbors, L3NeighborObs{
			Protocol: "Route",
			RemoteIP: e.Gateway,
			State:    "active",
		})
		obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, e.Gateway)
	}
	return nil
}

// ParseLinuxLLDPctlJSON parses `lldpctl -f json` output from lldpd on Linux / OpenWrt.
func ParseLinuxLLDPctlJSON(raw []byte, obs *DeviceObservation) error {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return err
	}
	lldpObj := getMap(root, "lldp")
	if lldpObj == nil {
		return nil
	}
	// lldp.interface can be either an array of single-key maps or a map[ifname]entry depending on lldpd version
	parseEntry := func(localIf string, entry map[string]any) {
		nb := NeighborObs{
			Protocol:      "SSH-LLDP",
			LocalPortID:   localIf,
			LocalPortName: localIf,
		}
		if chWrap := getMap(entry, "chassis"); chWrap != nil {
			for sysName, chVal := range chWrap {
				nb.RemoteSysName = sysName
				if chMap, ok := chVal.(map[string]any); ok {
					if idObj := getMap(chMap, "id"); idObj != nil {
						v := getString(idObj, "value")
						if m := NormalizeMAC(v); m != "" {
							nb.RemoteChassis = m
						} else {
							nb.RemoteChassis = v
						}
					}
					if mip := getString(chMap, "mgmt-ip"); isUsableDeviceIP(mip) {
						nb.RemoteIP = mip
					} else if mips := getSlice(chMap, "mgmt-ip"); len(mips) > 0 {
						if s, ok := mips[0].(string); ok && isUsableDeviceIP(s) {
							nb.RemoteIP = s
						}
					}
					nb.RemoteDescr = getString(chMap, "descr")
				}
				break
			}
		}
		if portObj := getMap(entry, "port"); portObj != nil {
			if idObj := getMap(portObj, "id"); idObj != nil {
				nb.RemotePortID = getString(idObj, "value")
			}
			nb.RemotePortName = getString(portObj, "descr")
			if nb.RemotePortName == "" {
				nb.RemotePortName = nb.RemotePortID
			}
		}
		if nb.RemoteChassis != "" || nb.RemoteSysName != "" || nb.RemoteIP != "" {
			obs.LLDPNeighbors = append(obs.LLDPNeighbors, nb)
			if nb.RemoteIP != "" {
				obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, nb.RemoteIP)
			}
		}
	}

	if arr := getSlice(lldpObj, "interface"); len(arr) > 0 {
		for _, item := range arr {
			if m, ok := item.(map[string]any); ok {
				for ifName, val := range m {
					if entry, ok := val.(map[string]any); ok {
						parseEntry(ifName, entry)
					}
				}
			}
		}
	} else if m := getMap(lldpObj, "interface"); m != nil {
		for ifName, val := range m {
			if entry, ok := val.(map[string]any); ok {
				parseEntry(ifName, entry)
			}
		}
	}
	return nil
}
