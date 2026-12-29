package topology

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// TTLPingFunc sends a single ICMP probe with a given TTL and returns (hopIP, reachedTarget, ok).
type TTLPingFunc func(targetIP string, ttl int) (hopIP string, reached bool, ok bool)

// CollectTracerouteObservations traces isolated remote hosts using TTL-limited ICMP probes
// and builds consecutive L3 hop observations ("Traceroute") so nodes behind non-SNMP firewalls/routers
// can be linked to their upstream gateway/hops.
func CollectTracerouteObservations(ctx context.Context, isolatedTargets []TargetDevice, maxHops int, pingFn TTLPingFunc) []*DeviceObservation {
	if len(isolatedTargets) == 0 || pingFn == nil {
		return nil
	}
	if maxHops <= 0 || maxHops > 20 {
		maxHops = 10
	}

	var observations []*DeviceObservation
	for _, tgt := range isolatedTargets {
		if ctx != nil && ctx.Err() != nil {
			break
		}
		if tgt.IP == "" || tgt.Unmanaged {
			continue
		}
		var hops []string
		consecutiveMiss := 0
		for ttl := 1; ttl <= maxHops; ttl++ {
			if ctx != nil && ctx.Err() != nil {
				break
			}
			hopIP, reached, ok := pingFn(tgt.IP, ttl)
			if !ok || hopIP == "" {
				consecutiveMiss++
				if consecutiveMiss >= 3 {
					break
				}
				continue
			}
			consecutiveMiss = 0
			if len(hops) == 0 || hops[len(hops)-1] != hopIP {
				hops = append(hops, hopIP)
			}
			if reached || hopIP == tgt.IP {
				break
			}
		}
		if len(hops) == 0 {
			continue
		}
		// Ensure target IP is the final hop
		if hops[len(hops)-1] != tgt.IP {
			hops = append(hops, tgt.IP)
		}
		// Emit consecutive hop links: hops[i] -> hops[i+1]
		observations = append(observations, BuildTracerouteObservationsFromHops(hops)...)
	}
	return observations
}

// BuildTracerouteObservationsFromHops converts an ordered list of L3 hop IPs into
// consecutive Traceroute DeviceObservations (hops[i] -> hops[i+1]).
func BuildTracerouteObservationsFromHops(hops []string) []*DeviceObservation {
	var observations []*DeviceObservation
	now := time.Now().Unix()
	for i := 0; i < len(hops)-1; i++ {
		fromIP := hops[i]
		toIP := hops[i+1]
		if fromIP == toIP || !isUsableDeviceIP(fromIP) || !isUsableDeviceIP(toIP) {
			continue
		}
		observations = append(observations, &DeviceObservation{
			TargetIP:    fromIP,
			Source:      "active",
			CollectedAt: now,
			L3Neighbors: []L3NeighborObs{
				{
					Protocol: "Traceroute",
					RemoteIP: toIP,
					HopIndex: i + 1,
					State:    "active",
				},
			},
		})
	}
	return observations
}

// ParseSystemTracerouteOutput extracts ordered hop IPs from `traceroute -n` output.
func ParseSystemTracerouteOutput(output string) []string {
	var hops []string
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		// Hop lines start with a decimal hop number (e.g. "1  192.168.1.241  1.3 ms")
		isNum := true
		for _, r := range fields[0] {
			if r < '0' || r > '9' {
				isNum = false
				break
			}
		}
		if !isNum {
			continue
		}
		for _, f := range fields[1:] {
			cand := strings.Trim(f, "(),")
			if ip := net.ParseIP(cand); ip != nil && ip.To4() != nil && isUsableDeviceIP(cand) {
				if len(hops) == 0 || hops[len(hops)-1] != cand {
					hops = append(hops, cand)
				}
				break
			}
		}
	}
	return hops
}

// LocalServiceInfo aggregates device hints discovered via mDNS, SSDP, and NetBIOS (NBNS).
type LocalServiceInfo struct {
	IP           string   `json:"IP"`
	HostName     string   `json:"HostName,omitempty"`
	Services     []string `json:"Services,omitempty"` // e.g., "_ipp._tcp", "_airplay._tcp", "_smb._tcp", "UPnP:MediaRenderer"
	ServerBanner string   `json:"ServerBanner,omitempty"`
	CategoryHint string   `json:"CategoryHint,omitempty"` // "printer"|"nas"|"iot"|"media"|"workstation"
}

// ProbeLocalServices performs a short, lightweight burst of SSDP (UDP 1900) and mDNS (UDP 5353)
// discovery queries on the local LAN and optionally queries NBNS (UDP 137) for specific IPs.
func ProbeLocalServices(ctx context.Context, targetIPs []string, duration time.Duration) map[string]*LocalServiceInfo {
	if duration <= 0 || duration > 5*time.Second {
		duration = 1500 * time.Millisecond
	}
	result := make(map[string]*LocalServiceInfo)
	var mu sync.Mutex

	merge := func(ip, hostName, banner string, services []string) {
		if !isUsableDeviceIP(ip) {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		info, ok := result[ip]
		if !ok {
			info = &LocalServiceInfo{IP: ip}
			result[ip] = info
		}
		if hostName != "" && info.HostName == "" {
			info.HostName = hostName
		}
		if banner != "" && info.ServerBanner == "" {
			info.ServerBanner = banner
		}
		for _, s := range services {
			info.Services = appendUnique(info.Services, s)
		}
		info.CategoryHint = inferCategoryFromLocalServices(info)
	}

	var wg sync.WaitGroup
	// 1. SSDP M-SEARCH burst
	wg.Add(1)
	go func() {
		defer wg.Done()
		probeSSDP(ctx, duration, merge)
	}()

	// 2. mDNS PTR query burst (_services._dns-sd._udp.local)
	wg.Add(1)
	go func() {
		defer wg.Done()
		probeMDNS(ctx, duration, merge)
	}()

	// 3. NBNS Node Status (UDP 137) for specific IPs (bounded to 64 IPs to stay lightweight)
	if len(targetIPs) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limit := len(targetIPs)
			if limit > 64 {
				limit = 64
			}
			sem := make(chan struct{}, 8)
			var nwg sync.WaitGroup
			for i := 0; i < limit; i++ {
				ip := targetIPs[i]
				if !isUsableDeviceIP(ip) {
					continue
				}
				nwg.Add(1)
				go func(dst string) {
					defer nwg.Done()
					select {
					case sem <- struct{}{}:
						defer func() { <-sem }()
					case <-ctx.Done():
						return
					}
					if name, ok := queryNBNSName(dst, 400*time.Millisecond); ok && name != "" {
						merge(dst, name, "", []string{"netbios"})
					}
				}(ip)
			}
			nwg.Wait()
		}()
	}

	wg.Wait()
	return result
}

func probeSSDP(ctx context.Context, duration time.Duration, merge func(ip, host, banner string, svcs []string)) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return
	}
	defer conn.Close()

	req := "M-SEARCH * HTTP/1.1\r\n" +
		"HOST: 239.255.255.250:1900\r\n" +
		"MAN: \"ssdp:discover\"\r\n" +
		"MX: 1\r\n" +
		"ST: ssdp:all\r\n\r\n"
	_, _ = conn.WriteToUDP([]byte(req), &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250), Port: 1900})

	deadline := time.Now().Add(duration)
	_ = conn.SetReadDeadline(deadline)
	buf := make([]byte, 4096)
	for {
		if ctx != nil && ctx.Err() != nil {
			return
		}
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		banner, svcs := ParseSSDPResponse(string(buf[:n]))
		if banner != "" || len(svcs) > 0 {
			merge(addr.IP.String(), "", banner, svcs)
		}
	}
}

func probeMDNS(ctx context.Context, duration time.Duration, merge func(ip, host, banner string, svcs []string)) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return
	}
	defer conn.Close()

	// Build minimal DNS PTR query for "_services._dns-sd._udp.local"
	pkt := buildMDNSPTRQuery("_services._dns-sd._udp.local")
	_, _ = conn.WriteToUDP(pkt, &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353})

	deadline := time.Now().Add(duration)
	_ = conn.SetReadDeadline(deadline)
	buf := make([]byte, 4096)
	for {
		if ctx != nil && ctx.Err() != nil {
			return
		}
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		host, svcs := ParseMDNSResponse(buf[:n])
		if host != "" || len(svcs) > 0 {
			merge(addr.IP.String(), host, "", svcs)
		}
	}
}

func queryNBNSName(ip string, timeout time.Duration) (string, bool) {
	conn, err := net.DialTimeout("udp4", net.JoinHostPort(ip, "137"), timeout)
	if err != nil {
		return "", false
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	// Standard RFC 1002 NBSTAT wildcard query ("*" encoded as CKAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA)
	pkt := []byte{
		0xAB, 0xCD, // Transaction ID
		0x00, 0x00, // Flags
		0x00, 0x01, // Questions: 1
		0x00, 0x00, // Answer RRs
		0x00, 0x00, // Authority RRs
		0x00, 0x00, // Additional RRs
		0x20, // Name length 32
		'C', 'K', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A',
		'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A', 'A',
		0x00,       // End of name
		0x00, 0x21, // Type: NBSTAT
		0x00, 0x01, // Class: IN
	}
	if _, err := conn.Write(pkt); err != nil {
		return "", false
	}
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil || n < 57 {
		return "", false
	}
	return ParseNBNSResponse(buf[:n])
}

// -----------------------------------------------------------------------------
// Exported Parsers for SSDP, mDNS, and NBNS (Pure functions for unit testing)
// -----------------------------------------------------------------------------

// ParseSSDPResponse extracts SERVER banner and ST/USN service types from an SSDP HTTP response.
func ParseSSDPResponse(resp string) (server string, services []string) {
	for _, line := range strings.Split(resp, "\n") {
		line = strings.TrimSpace(line)
		idx := strings.Index(line, ":")
		if idx <= 0 {
			continue
		}
		k := strings.ToUpper(strings.TrimSpace(line[:idx]))
		v := strings.TrimSpace(line[idx+1:])
		switch k {
		case "SERVER":
			server = v
		case "ST":
			if v != "" && !strings.EqualFold(v, "upnp:rootdevice") {
				services = appendUnique(services, "ssdp:"+v)
			}
		}
	}
	return server, services
}

// ParseNBNSResponse parses a NetBIOS NBSTAT response packet and returns the unique workstation/server name.
func ParseNBNSResponse(pkt []byte) (string, bool) {
	// Header(12) + Name(34) + Type(2) + Class(2) + TTL(4) + RdLen(2) + NumNames(1) = 57
	if len(pkt) < 57 {
		return "", false
	}
	numNames := int(pkt[56])
	offset := 57
	for i := 0; i < numNames && offset+18 <= len(pkt); i++ {
		rawName := strings.TrimSpace(string(pkt[offset : offset+15]))
		suffix := pkt[offset+15]
		flags := binary.BigEndian.Uint16(pkt[offset+16 : offset+18])
		isGroup := (flags & 0x8000) != 0
		if !isGroup && (suffix == 0x00 || suffix == 0x20) && rawName != "" {
			return rawName, true
		}
		offset += 18
	}
	return "", false
}

// buildMDNSPTRQuery builds a minimal DNS query packet for a single PTR name.
func buildMDNSPTRQuery(name string) []byte {
	buf := []byte{
		0x00, 0x00, // ID
		0x00, 0x00, // Flags (standard query)
		0x00, 0x01, // QDCOUNT = 1
		0x00, 0x00, // ANCOUNT
		0x00, 0x00, // NSCOUNT
		0x00, 0x00, // ARCOUNT
	}
	for _, label := range strings.Split(strings.TrimSuffix(name, "."), ".") {
		if label == "" || len(label) > 63 {
			continue
		}
		buf = append(buf, byte(len(label)))
		buf = append(buf, []byte(label)...)
	}
	buf = append(buf, 0x00)       // root terminator
	buf = append(buf, 0x00, 0x0C) // QTYPE = PTR (12)
	buf = append(buf, 0x00, 0x01) // QCLASS = IN (1)
	return buf
}

// ParseMDNSResponse extracts .local hostnames and DNS-SD service names from an mDNS response packet.
func ParseMDNSResponse(pkt []byte) (hostName string, services []string) {
	if len(pkt) < 12 {
		return "", nil
	}
	qdCount := int(binary.BigEndian.Uint16(pkt[4:6]))
	anCount := int(binary.BigEndian.Uint16(pkt[6:8]))
	arCount := int(binary.BigEndian.Uint16(pkt[10:12]))

	off := 12
	for i := 0; i < qdCount && off < len(pkt); i++ {
		_, next, ok := readDNSName(pkt, off, 0)
		if !ok || next+4 > len(pkt) {
			return hostName, services
		}
		off = next + 4
	}
	totalRR := anCount + arCount
	for i := 0; i < totalRR && off < len(pkt); i++ {
		rrName, next, ok := readDNSName(pkt, off, 0)
		if !ok || next+10 > len(pkt) {
			break
		}
		rrType := binary.BigEndian.Uint16(pkt[next : next+2])
		rdLen := int(binary.BigEndian.Uint16(pkt[next+8 : next+10]))
		rdataOff := next + 10
		if rdataOff+rdLen > len(pkt) {
			break
		}
		switch rrType {
		case 12: // PTR
			if target, _, ok := readDNSName(pkt, rdataOff, 0); ok && target != "" {
				services = appendUnique(services, target)
			}
		case 1, 28: // A / AAAA
			if strings.HasSuffix(strings.ToLower(rrName), ".local") && hostName == "" {
				hostName = rrName
			}
		}
		off = rdataOff + rdLen
	}
	return hostName, services
}

func readDNSName(pkt []byte, off int, depth int) (string, int, bool) {
	if depth > 10 || off >= len(pkt) {
		return "", off, false
	}
	var labels []string
	jumped := false
	endOff := off
	for off < len(pkt) {
		l := int(pkt[off])
		if l == 0 {
			if !jumped {
				endOff = off + 1
			}
			return strings.Join(labels, "."), endOff, true
		}
		if l&0xC0 == 0xC0 {
			if off+1 >= len(pkt) {
				return "", off, false
			}
			ptr := int(binary.BigEndian.Uint16(pkt[off:off+2]) & 0x3FFF)
			if !jumped {
				endOff = off + 2
				jumped = true
			}
			sub, _, ok := readDNSName(pkt, ptr, depth+1)
			if !ok {
				return "", endOff, false
			}
			if sub != "" {
				labels = append(labels, sub)
			}
			return strings.Join(labels, "."), endOff, true
		}
		off++
		if off+l > len(pkt) {
			return "", off, false
		}
		labels = append(labels, string(pkt[off:off+l]))
		off += l
	}
	return "", off, false
}

func inferCategoryFromLocalServices(info *LocalServiceInfo) string {
	joined := strings.ToLower(strings.Join(info.Services, " ") + " " + info.ServerBanner)
	switch {
	case strings.Contains(joined, "_ipp.") || strings.Contains(joined, "_printer.") || strings.Contains(joined, "printer"):
		return "printer"
	case strings.Contains(joined, "_smb.") || strings.Contains(joined, "_afpovertcp.") || strings.Contains(joined, "synology") || strings.Contains(joined, "qnap"):
		return "nas"
	case strings.Contains(joined, "_airplay.") || strings.Contains(joined, "_googlecast.") || strings.Contains(joined, "mediarenderer"):
		return "media"
	case strings.Contains(joined, "_hap.") || strings.Contains(joined, "_esphomelib.") || strings.Contains(joined, "_matter."):
		return "iot"
	case strings.Contains(joined, "netbios") || strings.Contains(joined, "_workstation."):
		return "workstation"
	default:
		return ""
	}
}

// FormatLocalServiceSummary formats discovered local service hints for DetectInput / Node description.
func FormatLocalServiceSummary(info *LocalServiceInfo) string {
	if info == nil {
		return ""
	}
	parts := []string{}
	if info.ServerBanner != "" {
		parts = append(parts, info.ServerBanner)
	}
	if len(info.Services) > 0 {
		maxS := len(info.Services)
		if maxS > 4 {
			maxS = 4
		}
		parts = append(parts, fmt.Sprintf("svc:%s", strings.Join(info.Services[:maxS], ",")))
	}
	return strings.Join(parts, " ")
}
