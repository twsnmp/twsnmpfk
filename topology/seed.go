package topology

import (
	"context"
	"log"
	"net"
	"strings"
)

// SeedProgress reports real-time BFS traversal progress during ExploreFromSeeds.
type SeedProgress struct {
	Queued    int    // Number of remaining IPs in the BFS queue
	Processed int    // Number of IPs popped for probing so far
	Found     int    // Number of reachable nodes added to results
	Depth     int    // Current hop depth being probed
	CurrentIP string // Current IP being probed
}

// SeedConfig configures recursive BFS discovery starting from seed IPs.
type SeedConfig struct {
	SeedIPs      []string
	MaxDepth     int
	MaxNodes     int
	AllowedCIDRs []string // empty defaults to RFC1918 private ranges + link-local
	OnProgress   func(SeedProgress)
}

// SeedHopResult represents one discovered host during seed traversal.
type SeedHopResult struct {
	IP          string
	Depth       int
	ParentIP    string
	Observation *DeviceObservation
}

// DefaultAllowedCIDRs returns RFC1918 private IPv4 ranges to prevent accidental internet crawling.
func DefaultAllowedCIDRs() []*net.IPNet {
	defaults := []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}
	out := make([]*net.IPNet, 0, len(defaults))
	for _, s := range defaults {
		if _, ipnet, err := net.ParseCIDR(s); err == nil {
			out = append(out, ipnet)
		}
	}
	return out
}

// ParseAllowedCIDRs parses comma-separated CIDR strings, falling back to RFC1918 when empty.
func ParseAllowedCIDRs(raw string) []*net.IPNet {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultAllowedCIDRs()
	}
	var out []*net.IPNet
	for _, tok := range strings.Split(raw, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if _, ipnet, err := net.ParseCIDR(tok); err == nil {
			out = append(out, ipnet)
		} else {
			log.Printf("topology seed: invalid AllowedCIDR %q ignored: %v", tok, err)
		}
	}
	if len(out) == 0 {
		return DefaultAllowedCIDRs()
	}
	return out
}

// FindInvalidCIDRs returns any non-empty CIDR entries that fail net.ParseCIDR.
func FindInvalidCIDRs(cidrs []string) []string {
	var invalid []string
	for _, raw := range cidrs {
		tok := strings.TrimSpace(raw)
		if tok == "" {
			continue
		}
		if _, _, err := net.ParseCIDR(tok); err != nil {
			invalid = append(invalid, tok)
		}
	}
	return invalid
}

// IPAllowed checks whether an IP string falls inside any allowed CIDR.
func IPAllowed(ipStr string, allowed []*net.IPNet) bool {
	ip := net.ParseIP(strings.TrimSpace(ipStr))
	if ip == nil || ip.IsLoopback() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	for _, n := range allowed {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// SeedProbeFunc probes a single IP and returns its observation and discovered neighbor IPs.
type SeedProbeFunc func(ctx context.Context, ip string, depth int) (*DeviceObservation, []string, error)

// ExploreFromSeeds performs a bounded BFS traversal starting from cfg.SeedIPs,
// following LLDP/CDP/OSPF/BGP/Route/ARP neighbor IPs while staying inside AllowedCIDRs.
func ExploreFromSeeds(ctx context.Context, cfg SeedConfig, probe SeedProbeFunc) []SeedHopResult {
	if len(cfg.SeedIPs) == 0 || probe == nil {
		return nil
	}
	maxDepth := cfg.MaxDepth
	if maxDepth <= 0 {
		maxDepth = 3
	}
	maxNodes := cfg.MaxNodes
	if maxNodes <= 0 {
		maxNodes = 500
	}

	var allowed []*net.IPNet
	if len(cfg.AllowedCIDRs) == 0 {
		allowed = DefaultAllowedCIDRs()
	} else {
		for _, c := range cfg.AllowedCIDRs {
			tok := strings.TrimSpace(c)
			if tok == "" {
				continue
			}
			if _, ipnet, err := net.ParseCIDR(tok); err == nil {
				allowed = append(allowed, ipnet)
			} else {
				log.Printf("topology seed: invalid AllowedCIDR %q ignored: %v", tok, err)
			}
		}
		if len(allowed) == 0 {
			allowed = DefaultAllowedCIDRs()
		}
	}

	type queueItem struct {
		ip       string
		depth    int
		parentIP string
	}

	visited := make(map[string]bool)
	var queue []queueItem

	for _, rawIP := range cfg.SeedIPs {
		ip := strings.TrimSpace(rawIP)
		if ip == "" || net.ParseIP(ip) == nil || visited[ip] {
			continue
		}
		visited[ip] = true
		queue = append(queue, queueItem{ip: ip, depth: 0})
	}

	var results []SeedHopResult
	processed := 0
	emitProgress := func(depth int, currentIP string) {
		if cfg.OnProgress != nil {
			cfg.OnProgress(SeedProgress{
				Queued:    len(queue),
				Processed: processed,
				Found:     len(results),
				Depth:     depth,
				CurrentIP: currentIP,
			})
		}
	}
	emitProgress(0, "")

	for len(queue) > 0 && len(results) < maxNodes {
		if ctx != nil && ctx.Err() != nil {
			break
		}
		curr := queue[0]
		queue = queue[1:]
		processed++
		emitProgress(curr.depth, curr.ip)

		obs, extraNext, err := probe(ctx, curr.ip, curr.depth)
		if err != nil && obs == nil {
			continue
		}
		results = append(results, SeedHopResult{
			IP:          curr.ip,
			Depth:       curr.depth,
			ParentIP:    curr.parentIP,
			Observation: obs,
		})

		// Mark all secondary/interface IPs of this discovered device as visited
		// to prevent redundant probing of multi-homed routers/switches.
		if obs != nil {
			for _, selfIP := range obs.IPAddresses {
				selfIP = strings.TrimSpace(selfIP)
				if selfIP != "" {
					visited[selfIP] = true
				}
			}
		}

		if curr.depth >= maxDepth {
			emitProgress(curr.depth, curr.ip)
			continue
		}

		// Collect next-hop candidate IPs from observation + probe return list
		candidates := append([]string(nil), extraNext...)
		if obs != nil {
			candidates = append(candidates, obs.NextHopSeeds...)
			for _, nb := range obs.LLDPNeighbors {
				if nb.RemoteIP != "" {
					candidates = append(candidates, nb.RemoteIP)
				}
			}
			for _, nb := range obs.CDPNeighbors {
				if nb.RemoteIP != "" {
					candidates = append(candidates, nb.RemoteIP)
				}
			}
			for _, l3 := range obs.L3Neighbors {
				if l3.RemoteIP != "" {
					candidates = append(candidates, l3.RemoteIP)
				}
			}
			for _, a := range obs.ARPNDPNeighbors {
				if !a.IsIPv6 && a.IP != "" {
					candidates = append(candidates, a.IP)
				}
			}
		}

		for _, nextIP := range candidates {
			nextIP = strings.TrimSpace(nextIP)
			if nextIP == "" || visited[nextIP] {
				continue
			}
			if !IPAllowed(nextIP, allowed) {
				continue
			}
			visited[nextIP] = true
			queue = append(queue, queueItem{
				ip:       nextIP,
				depth:    curr.depth + 1,
				parentIP: curr.ip,
			})
		}
		emitProgress(curr.depth, curr.ip)
	}

	return results
}
