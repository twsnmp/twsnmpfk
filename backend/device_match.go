package backend

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gosnmp/gosnmp"
	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/topology"
)

// DeviceMatchResult represents the outcome of identifying a network node's device model.
type DeviceMatchResult struct {
	ModelID   string `json:"ModelID"`
	ModelName string `json:"ModelName"`
	Vendor    string `json:"Vendor"`
	Score     int    `json:"Score"`
	MatchedBy string `json:"MatchedBy"` // "snmp" | "descr" | "gnmi" | "ssh" | ""
	Error     string `json:"Error,omitempty"`
}

// DeviceMatchInput holds raw signatures used to match a device against the catalog.
type DeviceMatchInput struct {
	SysObjectID          string
	SysDescr             string
	EntPhysicalModelName []string
	GNMIPartNo           []string
	SSHOutput            string
	PhysicalPortCount    int
}

func normalizeOIDStr(oid string) string {
	s := strings.TrimSpace(oid)
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(s, ".") {
		s = "." + s
	}
	return strings.TrimRight(s, ".")
}

// countPhysicalPorts estimates the physical port count from NetworkEnt.Ports,
// excluding obvious logical interfaces (LAG/Port-Channel, subinterfaces, VLANs).
func countPhysicalPorts(ports []datastore.PortEnt) int {
	count := 0
	for _, p := range ports {
		if p.IsLAG {
			continue
		}
		norm := topology.NormalizePortName(p.Name)
		if norm == "" {
			continue
		}
		if strings.HasPrefix(norm, "po") ||
			strings.HasPrefix(norm, "vlan") ||
			strings.HasPrefix(norm, "trunk") ||
			strings.HasPrefix(norm, "bagg") ||
			strings.HasPrefix(norm, "ragg") ||
			strings.HasPrefix(norm, "ae") ||
			strings.HasPrefix(norm, "bond") {
			continue
		}
		// Skip subinterfaces like gi0/2.10 (note: Yamaha port1.1 / lan1.1 use dots as physical port numbers)
		if strings.Contains(norm, ".") && !strings.HasPrefix(norm, "port") && !strings.HasPrefix(norm, "lan") {
			continue
		}
		count++
	}
	return count
}

// MatchDeviceAgainstCatalog scores all catalog models against the given input and returns the best match.
func MatchDeviceAgainstCatalog(input *DeviceMatchInput) *DeviceMatchResult {
	if input == nil {
		return &DeviceMatchResult{}
	}
	catalog := datastore.GetDeviceCatalog()
	normOID := normalizeOIDStr(input.SysObjectID)

	var best *datastore.DeviceCatalogEnt
	bestScore := 0
	bestBy := ""

	for _, def := range catalog {
		score := 0
		matchedBy := ""

		// 1. ENTITY-MIB entPhysicalModelName (highest specificity)
		if len(input.EntPhysicalModelName) > 0 && len(def.Match.SNMP.EntPhysicalModelName) > 0 {
			for _, pat := range def.Match.SNMP.EntPhysicalModelName {
				re, err := regexp.Compile(pat)
				if err != nil {
					continue
				}
				matched := false
				for _, val := range input.EntPhysicalModelName {
					if re.MatchString(val) {
						score += 300
						matchedBy = "snmp"
						matched = true
						break
					}
				}
				if matched {
					break
				}
			}
		}

		// 2. gNMI part-no
		if len(input.GNMIPartNo) > 0 && len(def.Match.GNMI.PartNo) > 0 {
			for _, pat := range def.Match.GNMI.PartNo {
				re, err := regexp.Compile(pat)
				if err != nil {
					continue
				}
				matched := false
				for _, val := range input.GNMIPartNo {
					if re.MatchString(val) {
						score += 280
						if matchedBy == "" {
							matchedBy = "gnmi"
						}
						matched = true
						break
					}
				}
				if matched {
					break
				}
			}
		}

		// 3. sysDescr regex
		if input.SysDescr != "" && len(def.Match.SNMP.SysDescr) > 0 {
			for _, pat := range def.Match.SNMP.SysDescr {
				re, err := regexp.Compile(pat)
				if err != nil {
					continue
				}
				if re.MatchString(input.SysDescr) {
					score += 200
					if matchedBy == "" {
						matchedBy = "descr"
					}
					break
				}
			}
		}

		// 4. sysObjectID match
		if normOID != "" && len(def.Match.SNMP.SysObjectIDs) > 0 {
			for _, target := range def.Match.SNMP.SysObjectIDs {
				normTarget := normalizeOIDStr(target)
				if normTarget == "" {
					continue
				}
				if normOID == normTarget {
					score += 150 + len(normTarget)
					if matchedBy == "" {
						matchedBy = "snmp"
					}
					break
				}
				if strings.HasPrefix(normOID, normTarget+".") {
					score += 100 + len(normTarget)
					if matchedBy == "" {
						matchedBy = "snmp"
					}
					break
				}
			}
		}

		// 5. SSH output regex
		if input.SSHOutput != "" && def.Match.SSH.Pattern != "" {
			if re, err := regexp.Compile(def.Match.SSH.Pattern); err == nil && re.MatchString(input.SSHOutput) {
				score += 220
				if matchedBy == "" {
					matchedBy = "ssh"
				}
			}
		}

		if score == 0 {
			continue
		}

		// Port count range bonus / penalty (differentiates e.g. IOSvL2 4p vs 8p)
		if input.PhysicalPortCount > 0 && (def.Match.SNMP.MinPorts > 0 || def.Match.SNMP.MaxPorts > 0) {
			inMin := def.Match.SNMP.MinPorts <= 0 || input.PhysicalPortCount >= def.Match.SNMP.MinPorts
			inMax := def.Match.SNMP.MaxPorts <= 0 || input.PhysicalPortCount <= def.Match.SNMP.MaxPorts
			if inMin && inMax {
				score += 60
			} else {
				score -= 80
			}
		}

		// Prefer user overrides slightly on tie
		if def.Source == "user" {
			score += 5
		}

		if score > bestScore {
			bestScore = score
			best = def
			bestBy = matchedBy
		}
	}

	if best == nil || bestScore < 100 {
		return &DeviceMatchResult{}
	}
	return &DeviceMatchResult{
		ModelID:   best.ID,
		ModelName: best.Model,
		Vendor:    best.Vendor,
		Score:     bestScore,
		MatchedBy: bestBy,
	}
}

// MatchDeviceLocal identifies a device using only locally stored NetworkEnt metadata (no network I/O).
func MatchDeviceLocal(n *datastore.NetworkEnt) *DeviceMatchResult {
	if n == nil {
		return &DeviceMatchResult{}
	}
	return MatchDeviceAgainstCatalog(&DeviceMatchInput{
		SysDescr:          n.Descr,
		PhysicalPortCount: countPhysicalPorts(n.Ports),
	})
}

// DetectDeviceModelForNetwork queries SNMP (if enabled) and combines with stored metadata
// to identify the best matching device model for the given network node.
func DetectDeviceModelForNetwork(n *datastore.NetworkEnt) *DeviceMatchResult {
	if n == nil {
		return &DeviceMatchResult{Error: "network not found"}
	}
	input := &DeviceMatchInput{
		SysDescr:          n.Descr,
		PhysicalPortCount: countPhysicalPorts(n.Ports),
	}

	if !n.Unmanaged && n.SnmpMode != "" && n.SnmpMode != "none" {
		if agent := getSNMPAgentForNetwork(n); agent != nil {
			if err := agent.Connect(); err == nil {
				defer agent.Conn.Close()
				// sysDescr (.1.3.6.1.2.1.1.1.0) & sysObjectID (.1.3.6.1.2.1.1.2.0)
				if res, err := agent.Get([]string{".1.3.6.1.2.1.1.1.0", ".1.3.6.1.2.1.1.2.0"}); err == nil && res != nil {
					for _, v := range res.Variables {
						oid := normalizeOIDStr(v.Name)
						switch oid {
						case ".1.3.6.1.2.1.1.1.0":
							if s := snmpValueToString(v); s != "" {
								input.SysDescr = s
							}
						case ".1.3.6.1.2.1.1.2.0":
							if s := snmpValueToString(v); s != "" {
								input.SysObjectID = s
							}
						}
					}
				}
				// ENTITY-MIB entPhysicalModelName (.1.3.6.1.2.1.47.1.1.1.1.13)
				models := []string{}
				_ = agent.Walk(".1.3.6.1.2.1.47.1.1.1.1.13", func(v gosnmp.SnmpPDU) error {
					if s := strings.TrimSpace(snmpValueToString(v)); s != "" {
						models = append(models, s)
					}
					if len(models) >= 16 {
						return fmt.Errorf("limit")
					}
					return nil
				})
				input.EntPhysicalModelName = models
			}
		}
	}

	return MatchDeviceAgainstCatalog(input)
}

func snmpValueToString(v gosnmp.SnmpPDU) string {
	switch val := v.Value.(type) {
	case string:
		return strings.TrimSpace(val)
	case []byte:
		return strings.TrimSpace(string(val))
	default:
		if val == nil {
			return ""
		}
		return strings.TrimSpace(fmt.Sprintf("%v", val))
	}
}

// MatchPortToDeviceDef finds the matching physical port definition for an observed port name.
func MatchPortToDeviceDef(portName string, def *datastore.DeviceCatalogEnt) *datastore.DevicePortDefEnt {
	if def == nil || strings.TrimSpace(portName) == "" {
		return nil
	}
	rawLower := strings.ToLower(strings.TrimSpace(portName))
	norm := topology.NormalizePortName(portName)

	for i := range def.Ports {
		p := &def.Ports[i]
		if strings.ToLower(strings.TrimSpace(p.ID)) == rawLower || topology.NormalizePortName(p.ID) == norm {
			return p
		}
		for _, alias := range p.Aliases {
			if strings.ToLower(strings.TrimSpace(alias)) == rawLower || topology.NormalizePortName(alias) == norm {
				return p
			}
		}
	}
	return nil
}
