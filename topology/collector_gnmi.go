package topology

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/openconfig/gnmic/pkg/api"
)

// GNMICollector gathers structured OpenConfig LLDP and Interface/LAG topology over gNMI.
type GNMICollector struct {
	Timeout time.Duration
	Cache   *ObservationCache
}

// NewGNMICollector constructs a GNMICollector using the existing openconfig/gnmic client library.
func NewGNMICollector(cache *ObservationCache) *GNMICollector {
	return &GNMICollector{
		Timeout: 10 * time.Second,
		Cache:   cache,
	}
}

func (c *GNMICollector) Name() string { return "gnmi" }

func (c *GNMICollector) CanCollect(target TargetDevice) bool {
	return target.IP != "" && target.GNMIUser != "" && !target.Unmanaged
}

func (c *GNMICollector) Collect(ctx context.Context, target TargetDevice) (*DeviceObservation, error) {
	if !c.CanCollect(target) {
		return nil, fmt.Errorf("gnmi collector: target %s lacks gNMI credentials", target.IP)
	}
	cacheKey := fmt.Sprintf("gnmi:%s:%s:%s", target.IP, target.GNMIPort, target.ID)
	if obs, ok := c.Cache.Get(cacheKey); ok {
		return obs, nil
	}

	port := target.GNMIPort
	if port == "" {
		port = "57400"
	}
	addr := fmt.Sprintf("%s:%s", target.IP, port)
	enc := target.GNMIEncoding
	if enc == "" {
		enc = "json_ietf"
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	gCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	tg, err := api.NewTarget(
		api.Name(target.Name),
		api.Address(addr),
		api.Username(target.GNMIUser),
		api.Password(target.GNMIPassword),
		api.SkipVerify(true),
		api.Timeout(timeout),
	)
	if err != nil {
		return nil, err
	}
	if err := tg.CreateGNMIClient(gCtx); err != nil {
		return nil, err
	}
	defer tg.Close()

	// Check Capabilities so we only request OpenConfig models supported by the device.
	hasLLDP, hasInterfaces := true, true
	var lastErr error
	capResp, capErr := tg.Capabilities(gCtx)
	if capErr != nil {
		lastErr = capErr
		if isFatalGNMIError(capErr) {
			return nil, fmt.Errorf("gnmi %s: %w", addr, capErr)
		}
	} else if capResp != nil && len(capResp.GetSupportedModels()) > 0 {
		hasLLDP, hasInterfaces = false, false
		for _, m := range capResp.GetSupportedModels() {
			mn := strings.ToLower(m.GetName())
			if strings.Contains(mn, "openconfig-lldp") {
				hasLLDP = true
			}
			if strings.Contains(mn, "openconfig-interfaces") {
				hasInterfaces = true
			}
		}
	}

	targetID := target.ID
	if target.IsNetwork && targetID != "" && !strings.HasPrefix(targetID, "NET:") {
		targetID = "NET:" + targetID
	}
	obs := &DeviceObservation{
		TargetID:    targetID,
		TargetIP:    target.IP,
		Source:      "gnmi",
		CollectedAt: time.Now().Unix(),
		LAGMembers:  make(map[int]int),
	}

	fetchJSON := func(path string) ([]byte, error) {
		req, err := api.NewGetRequest(api.Path(path), api.Encoding(enc))
		if err != nil {
			return nil, err
		}
		resp, err := tg.Get(gCtx, req)
		if err != nil {
			return nil, err
		}
		if resp == nil {
			return nil, nil
		}
		for _, n := range resp.GetNotification() {
			for _, u := range n.GetUpdate() {
				if j := u.GetVal().GetJsonIetfVal(); len(j) > 0 {
					return j, nil
				}
				if j := u.GetVal().GetJsonVal(); len(j) > 0 {
					return j, nil
				}
			}
		}
		return nil, nil
	}

	gotAny := false
	if hasInterfaces {
		raw, err := fetchJSON("/interfaces")
		if err != nil {
			lastErr = err
			if isFatalGNMIError(err) {
				return nil, fmt.Errorf("gnmi %s: %w", addr, err)
			}
		} else if len(raw) > 0 {
			gotAny = true
			_ = ParseOpenConfigInterfacesJSON(raw, obs)
		}
	}
	if hasLLDP {
		raw, err := fetchJSON("/lldp")
		if err != nil {
			lastErr = err
			if isFatalGNMIError(err) {
				return nil, fmt.Errorf("gnmi %s: %w", addr, err)
			}
		} else if len(raw) > 0 {
			gotAny = true
			_ = ParseOpenConfigLLDPJSON(raw, obs)
		}
	}

	if !gotAny && lastErr != nil {
		return nil, fmt.Errorf("gnmi %s: %w", addr, lastErr)
	}

	c.Cache.Set(cacheKey, obs)
	return obs, nil
}

func isFatalGNMIError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, pat := range []string{
		"unauthenticated",
		"permissiondenied",
		"permission denied",
		"unavailable",
		"connection refused",
		"deadline exceeded",
		"context deadline",
		"handshake",
		"tls",
		"no route to host",
		"i/o timeout",
	} {
		if strings.Contains(msg, pat) {
			return true
		}
	}
	return false
}

// ParseOpenConfigLLDPJSON parses OpenConfig /lldp JSON (json_ietf or json) into DeviceObservation.
func ParseOpenConfigLLDPJSON(raw []byte, obs *DeviceObservation) error {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return err
	}
	// Unwrap optional "openconfig-lldp:lldp" or "lldp" container
	lldpObj := unwrapOCContainer(root, "openconfig-lldp:lldp", "lldp")
	if lldpObj == nil {
		lldpObj = root
	}
	if st := unwrapOCContainer(lldpObj, "openconfig-lldp:state", "state", "openconfig-lldp:config", "config"); st != nil {
		if sysName := getString(st, "system-name"); sysName != "" && obs.SysName == "" {
			obs.SysName = sysName
		}
		if ch := getString(st, "chassis-id"); ch != "" {
			if m := NormalizeMAC(ch); m != "" {
				obs.ChassisID = m
				obs.MACAddresses = appendUnique(obs.MACAddresses, m)
			} else if obs.ChassisID == "" {
				obs.ChassisID = ch
			}
		}
	}

	ifacesObj := unwrapOCContainer(lldpObj, "openconfig-lldp:interfaces", "interfaces")
	if ifacesObj == nil {
		return nil
	}
	for _, ifItem := range getSliceAny(ifacesObj, "openconfig-lldp:interface", "interface") {
		ifMap, ok := ifItem.(map[string]any)
		if !ok {
			continue
		}
		localName := getString(ifMap, "name")
		neighborsObj := getMap(ifMap, "neighbors")
		if neighborsObj == nil {
			continue
		}
		for _, nbItem := range getSlice(neighborsObj, "neighbor") {
			nbMap, ok := nbItem.(map[string]any)
			if !ok {
				continue
			}
			st := getMap(nbMap, "state")
			if st == nil {
				st = nbMap
			}
			chassis := getString(st, "chassis-id")
			if m := NormalizeMAC(chassis); m != "" {
				chassis = m
			}
			remIP := getString(st, "management-address")
			remPortID := getString(st, "port-id")
			remPortDesc := getString(st, "port-description")
			if remPortDesc == "" {
				remPortDesc = remPortID
			}
			nb := NeighborObs{
				Protocol:       "gNMI-LLDP",
				LocalPortID:    localName,
				LocalPortName:  localName,
				RemoteSysName:  getString(st, "system-name"),
				RemoteChassis:  chassis,
				RemoteIP:       remIP,
				RemotePortID:   remPortID,
				RemotePortName: remPortDesc,
				RemoteDescr:    getString(st, "system-description"),
			}
			if nb.RemoteChassis != "" || nb.RemoteIP != "" || nb.RemoteSysName != "" {
				obs.LLDPNeighbors = append(obs.LLDPNeighbors, nb)
				if remIP != "" && isUsableDeviceIP(remIP) {
					obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, remIP)
				}
			}
		}
	}
	return nil
}

// ParseOpenConfigInterfacesJSON parses OpenConfig /interfaces JSON into InterfaceObs and LAG memberships.
func ParseOpenConfigInterfacesJSON(raw []byte, obs *DeviceObservation) error {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return err
	}
	ifacesObj := unwrapOCContainer(root, "openconfig-interfaces:interfaces", "interfaces")
	if ifacesObj == nil {
		ifacesObj = root
	}
	ifList := getSliceAny(ifacesObj, "openconfig-interfaces:interface", "interface")
	if len(ifList) == 0 {
		return nil
	}

	nameToIdx := make(map[string]int)
	type pendingAgg struct {
		memberIdx int
		aggName   string
	}
	var pendingAggs []pendingAgg
	nextSyntheticIdx := 10000

	for _, item := range ifList {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name := getString(m, "name")
		if name == "" {
			continue
		}
		st := getMap(m, "state")
		ifIdx := getInt(st, "ifindex")
		if ifIdx <= 0 {
			nextSyntheticIdx++
			ifIdx = nextSyntheticIdx
		}
		nameToIdx[name] = ifIdx

		ifTypeStr := strings.ToLower(getString(st, "type"))
		isLAG := strings.Contains(ifTypeStr, "ieee8023adlag") || strings.HasPrefix(NormalizePortName(name), "po") || strings.HasPrefix(NormalizePortName(name), "ae")
		operUp := strings.EqualFold(getString(st, "oper-status"), "UP")

		ifc := InterfaceObs{
			IfIndex: ifIdx,
			Name:    name,
			Descr:   getString(st, "description"),
			OperUp:  operUp,
			IsLAG:   isLAG,
		}

		// Ethernet MAC & aggregate-id (LAG parent)
		eth := unwrapOCContainer(m, "openconfig-if-ethernet:ethernet", "ethernet")
		if eth != nil {
			ethSt := getMap(eth, "state")
			if ethSt == nil {
				ethSt = getMap(eth, "config")
			}
			if ethSt != nil {
				if mac := NormalizeMAC(getString(ethSt, "mac-address")); mac != "" {
					ifc.MAC = mac
					obs.MACAddresses = appendUnique(obs.MACAddresses, mac)
				}
				if aggID := getString(ethSt, "openconfig-if-aggregate:aggregate-id"); aggID != "" {
					pendingAggs = append(pendingAggs, pendingAgg{memberIdx: ifIdx, aggName: aggID})
				} else if aggID := getString(ethSt, "aggregate-id"); aggID != "" {
					pendingAggs = append(pendingAggs, pendingAgg{memberIdx: ifIdx, aggName: aggID})
				}
			}
		}

		extractIPs := func(container map[string]any) {
			if container == nil {
				return
			}
			for _, ipKey := range []string{"openconfig-if-ip:ipv4", "ipv4", "openconfig-if-ip:ipv6", "ipv6"} {
				ipObj := getMap(container, ipKey)
				if ipObj == nil {
					continue
				}
				addrsObj := getMap(ipObj, "addresses")
				if addrsObj == nil {
					continue
				}
				for _, aItem := range getSlice(addrsObj, "address") {
					aMap, ok := aItem.(map[string]any)
					if !ok {
						continue
					}
					ip := getString(aMap, "ip")
					if ip == "" {
						ip = getString(getMap(aMap, "state"), "ip")
					}
					if isUsableDeviceIP(ip) {
						ifc.IPs = appendUnique(ifc.IPs, ip)
						obs.IPAddresses = appendUnique(obs.IPAddresses, ip)
					}
				}
			}
		}

		// Subinterface IPv4/IPv6 addresses
		if subs := getMap(m, "subinterfaces"); subs != nil {
			for _, subItem := range getSlice(subs, "subinterface") {
				if subMap, ok := subItem.(map[string]any); ok {
					extractIPs(subMap)
				}
			}
		}

		// Routed VLAN (SVI) IPv4/IPv6 addresses (e.g., Arista EOS / Cisco NX-OS openconfig-vlan:routed-vlan)
		if rv := unwrapOCContainer(m, "openconfig-vlan:routed-vlan", "routed-vlan"); rv != nil {
			extractIPs(rv)
		}

		obs.Interfaces = append(obs.Interfaces, ifc)
	}

	if obs.LAGMembers == nil {
		obs.LAGMembers = make(map[int]int)
	}
	for _, pa := range pendingAggs {
		if lagIdx, ok := nameToIdx[pa.aggName]; ok && lagIdx > 0 {
			obs.LAGMembers[pa.memberIdx] = lagIdx
			for i := range obs.Interfaces {
				if obs.Interfaces[i].IfIndex == pa.memberIdx {
					obs.Interfaces[i].LAGParent = lagIdx
				}
				if obs.Interfaces[i].IfIndex == lagIdx {
					obs.Interfaces[i].IsLAG = true
				}
			}
		}
	}
	return nil
}

func unwrapOCContainer(m map[string]any, keys ...string) map[string]any {
	for _, k := range keys {
		if sub := getMap(m, k); sub != nil {
			return sub
		}
	}
	return nil
}

func getMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	out, _ := v.(map[string]any)
	return out
}

func getSlice(m map[string]any, key string) []any {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	out, _ := v.([]any)
	return out
}

func getSliceAny(m map[string]any, keys ...string) []any {
	for _, k := range keys {
		if s := getSlice(m, k); len(s) > 0 {
			return s
		}
	}
	return nil
}

func getString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return strings.TrimSpace(s)
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", s))
	}
}

func getInt(m map[string]any, key string) int {
	if m == nil {
		return 0
	}
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return 0
	}
}
