package topology

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/twsnmp/twsnmpfk/datastore"
)

var (
	macHexRe = regexp.MustCompile(`[0-9a-fA-F]{2}`)
)

// NormalizeMAC converts common MAC address notations (colon, hyphen, Cisco dotted, bare hex)
// into uppercase colon-separated "AA:BB:CC:DD:EE:FF". Returns "" if invalid.
func NormalizeMAC(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	// Strip optional "0x" prefix
	s = strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X")
	// Handle pure 12-hex or dotted/hyphenated forms
	clean := strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
			return r
		}
		return -1
	}, s)
	if len(clean) == 12 {
		parts := make([]string, 6)
		for i := 0; i < 6; i++ {
			parts[i] = strings.ToUpper(clean[i*2 : i*2+2])
		}
		res := strings.Join(parts, ":")
		if res == "00:00:00:00:00:00" || res == "FF:FF:FF:FF:FF:FF" {
			return ""
		}
		return res
	}
	// Handle colon/hyphen separated short octets like "0:1a:2b:3:4:5"
	var tokens []string
	if strings.Contains(s, ":") {
		tokens = strings.Split(s, ":")
	} else if strings.Contains(s, "-") {
		tokens = strings.Split(s, "-")
	}
	if len(tokens) == 6 {
		parts := make([]string, 6)
		for i, tok := range tokens {
			v, err := strconv.ParseUint(strings.TrimSpace(tok), 16, 8)
			if err != nil {
				return ""
			}
			parts[i] = fmt.Sprintf("%02X", v)
		}
		res := strings.Join(parts, ":")
		if res == "00:00:00:00:00:00" || res == "FF:FF:FF:FF:FF:FF" {
			return ""
		}
		return res
	}
	return ""
}

// portPrefixRule maps vendor-specific long interface prefixes to canonical short forms.
type portPrefixRule struct {
	prefix string
	canon  string
}

var portPrefixRules = []portPrefixRule{
	// Order longest prefix first
	{"twentyfivegigabitethernet", "twe"},
	{"twentyfivegige", "twe"},
	{"hundredgigabitethernet", "hu"},
	{"hundredgige", "hu"},
	{"fortygigabitethernet", "fo"},
	{"fortygige", "fo"},
	{"tengigabitethernet", "te"},
	{"tengige", "te"},
	{"xgigabitethernet", "te"},
	{"gigabitethernet", "gi"},
	{"fastethernet", "fa"},
	{"bridge-aggregation", "bagg"},
	{"route-aggregation", "ragg"},
	{"port-channel", "po"},
	{"portchannel", "po"},
	{"etherchannel", "po"},
	{"eth-trunk", "trunk"},
	{"ethernet", "eth"},
	{"xge", "te"},
	{"ge-", "gi"},
	{"xe-", "te"},
	{"et-", "eth"},
	{"ge", "gi"},
	{"fe", "fa"},
	{"gi", "gi"},
	{"te", "te"},
	{"fa", "fa"},
	{"po", "po"},
	{"ae", "ae"},
	{"bond", "bond"},
	{"eth", "eth"},
	{"lan", "lan"},
	{"wan", "wan"},
	{"vlan", "vlan"},
	{"swp", "swp"},
	{"enp", "enp"},
	{"ens", "ens"},
	{"eno", "eno"},
}

// NormalizePortName normalizes vendor-specific interface names for cross-vendor matching.
// Examples:
//
//	"GigabitEthernet0/1" -> "gi0/1"
//	"Gi 0/1"             -> "gi0/1"
//	"TenGigabitEthernet1/0/24" -> "te1/0/24"
//	"Port-channel1"      -> "po1"
//	"LAN1.1"             -> "lan1.1"
func NormalizePortName(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	// Strip surrounding quotes if any
	s = strings.Trim(s, `"'`)
	// Collapse spaces around separators and between prefix and number
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "_", "-")

	// Strip common Cisco/Juniper unit suffix if only ".0"
	if strings.HasSuffix(s, ".0") && !strings.HasPrefix(s, "vlan") {
		s = strings.TrimSuffix(s, ".0")
	}

	for _, rule := range portPrefixRules {
		if strings.HasPrefix(s, rule.prefix) {
			rest := strings.TrimPrefix(s, rule.prefix)
			// Only replace when followed by a digit (or separator+digit) so e.g. "general" is untouched
			restTrim := strings.TrimLeft(rest, "-/:")
			if len(restTrim) > 0 && restTrim[0] >= '0' && restTrim[0] <= '9' {
				return rule.canon + restTrim
			}
		}
	}
	return s
}

// ResolveLAGIfIndex returns the logical LAG parent ifIndex if memberIfIndex belongs to a LAG,
// otherwise returns memberIfIndex unchanged.
func ResolveLAGIfIndex(e *Entity, ifIndex int) (resolvedIdx int, isLAG bool, members []string) {
	if e == nil || ifIndex <= 0 {
		return ifIndex, false, nil
	}
	if lagIdx, ok := e.LAGMembers[ifIndex]; ok && lagIdx > 0 {
		return lagIdx, true, e.LAGMemberNames[lagIdx]
	}
	if m, ok := e.LAGMemberNames[ifIndex]; ok && len(m) > 0 {
		return ifIndex, true, m
	}
	return ifIndex, false, nil
}

// ResolvePortOnEntity resolves an observed ifIndex, portID, or portName to the entity's
// canonical PortEnt.ID and display name, automatically collapsing LAG members to their parent LAG port.
func ResolvePortOnEntity(e *Entity, ifIndex int, portID, portName string) (resolvedPortID, resolvedPortName string, isLAG bool, lagMembers []string) {
	if e == nil {
		return portID, portName, false, nil
	}

	// Step 1: If ifIndex is not provided, try to deduce it from portID/portName via observed interfaces or Ports.
	if ifIndex <= 0 {
		if idx, err := strconv.Atoi(strings.TrimSpace(portID)); err == nil && idx > 0 {
			ifIndex = idx
		}
	}
	normID := NormalizePortName(portID)
	normName := NormalizePortName(portName)
	normMAC := NormalizeMAC(portID)
	if normMAC == "" {
		normMAC = NormalizeMAC(portName)
	}

	if ifIndex <= 0 {
		for _, ifc := range e.Interfaces {
			if matchInterface(ifc, portID, portName, normID, normName, normMAC) {
				ifIndex = ifc.IfIndex
				break
			}
		}
	}
	if ifIndex <= 0 {
		for _, p := range e.Ports {
			if matchPortEnt(p, portID, portName, normID, normName) {
				if idx, err := strconv.Atoi(p.Index); err == nil && idx > 0 {
					ifIndex = idx
				}
				break
			}
		}
	}

	// Step 2: Collapse physical LAG member port into logical LAG parent port if applicable.
	if ifIndex > 0 {
		var lagIdx int
		lagIdx, isLAG, lagMembers = ResolveLAGIfIndex(e, ifIndex)
		if isLAG {
			ifIndex = lagIdx
			// Update portName/portID hints to the LAG interface
			for _, ifc := range e.Interfaces {
				if ifc.IfIndex == lagIdx {
					if ifc.Name != "" {
						portName = ifc.Name
						normName = NormalizePortName(ifc.Name)
					}
					break
				}
			}
		}
	}

	// Step 3: Match against entity's Ports slice (preferring exact ifIndex, then ID/normalized name).
	if ifIndex > 0 {
		idxStr := strconv.Itoa(ifIndex)
		for _, p := range e.Ports {
			if p.Index == idxStr {
				name := p.Name
				if name == "" {
					name = p.ID
				}
				return p.ID, name, isLAG || p.IsLAG, mergeStringSlices(lagMembers, p.LAGMembers)
			}
		}
	}
	for _, p := range e.Ports {
		if matchPortEnt(p, portID, portName, normID, normName) {
			name := p.Name
			if name == "" {
				name = p.ID
			}
			return p.ID, name, isLAG || p.IsLAG, mergeStringSlices(lagMembers, p.LAGMembers)
		}
	}

	// Step 4: Try matching by InterfaceObs MAC or LLDPPortID -> PortEnt.Index
	if normMAC != "" || portID != "" {
		for _, ifc := range e.Interfaces {
			if matchInterface(ifc, portID, portName, normID, normName, normMAC) {
				idxStr := strconv.Itoa(ifc.IfIndex)
				for _, p := range e.Ports {
					if p.Index == idxStr || NormalizePortName(p.Name) == NormalizePortName(ifc.Name) {
						name := p.Name
						if name == "" {
							name = ifc.Name
						}
						return p.ID, name, isLAG || p.IsLAG, mergeStringSlices(lagMembers, p.LAGMembers)
					}
				}
				if ifc.Name != "" {
					return idxStr, ifc.Name, isLAG || ifc.IsLAG, lagMembers
				}
			}
		}
	}

	// Fallback: return best available identifier (never blindly map to Ports[0]!)
	if portID != "" {
		if portName == "" {
			portName = portID
		}
		return portID, portName, isLAG, lagMembers
	}
	if ifIndex > 0 {
		idxStr := strconv.Itoa(ifIndex)
		if portName == "" {
			portName = "#" + idxStr
		}
		return idxStr, portName, isLAG, lagMembers
	}
	return "", portName, isLAG, lagMembers
}

func matchInterface(ifc InterfaceObs, portID, portName, normID, normName, normMAC string) bool {
	if normMAC != "" && ifc.MAC != "" && strings.EqualFold(NormalizeMAC(ifc.MAC), normMAC) {
		return true
	}
	if portID != "" && ifc.LLDPPortID != "" && strings.EqualFold(ifc.LLDPPortID, portID) {
		return true
	}
	ifcNormName := NormalizePortName(ifc.Name)
	ifcNormDescr := NormalizePortName(ifc.Descr)
	if normID != "" && (ifcNormName == normID || ifcNormDescr == normID) {
		return true
	}
	if normName != "" && (ifcNormName == normName || ifcNormDescr == normName) {
		return true
	}
	return false
}

func matchPortEnt(p datastore.PortEnt, portID, portName, normID, normName string) bool {
	if portID != "" && (p.ID == portID || p.Index == portID || strings.EqualFold(p.Name, portID)) {
		return true
	}
	if portName != "" && (strings.EqualFold(p.Name, portName) || strings.EqualFold(p.ID, portName)) {
		return true
	}
	pNormID := NormalizePortName(p.ID)
	pNormName := NormalizePortName(p.Name)
	if normID != "" && (pNormID == normID || pNormName == normID) {
		return true
	}
	if normName != "" && (pNormID == normName || pNormName == normName) {
		return true
	}
	return false
}

func mergeStringSlices(a, b []string) []string {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, s := range a {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, s := range b {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
