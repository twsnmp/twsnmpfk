package topology

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gosnmp/gosnmp"
	"github.com/twsnmp/twsnmpfk/datastore"
)

// Circuit-breaker limits to protect target devices from SNMP overload.
const (
	MaxFDBEntriesPerDevice   = 10000
	MaxRouteEntriesPerDevice = 2000
	MaxCiscoVLANsPerDevice   = 64
	SNMPBulkMaxRepetitions   = 16
)

var errWalkLimitReached = errors.New("walk entry limit reached")

// Well-known numeric OID constants used as fallback if MIBDB has not loaded a symbol.
const (
	oidSysDescr                = ".1.3.6.1.2.1.1.1.0"
	oidSysObjectID             = ".1.3.6.1.2.1.1.2.0"
	oidSysName                 = ".1.3.6.1.2.1.1.5.0"
	oidIPForwarding            = ".1.3.6.1.2.1.4.1.0"
	oidIfTable                 = ".1.3.6.1.2.1.2.2"
	oidIfXTable                = ".1.3.6.1.2.1.31.1.1"
	oidIfStackStatus           = ".1.3.6.1.2.1.31.1.2.1.3"
	oidIPAddrTable             = ".1.3.6.1.2.1.4.20"
	oidIPNetToMediaPhysAddress = ".1.3.6.1.2.1.4.22.1.2"
	oidAtPhysAddress           = ".1.3.6.1.2.1.3.1.1.2"
	oidIPNetToPhysicalPhysAddr = ".1.3.6.1.2.1.4.35.1.4"
	oidIPCidrRouteNextHop      = ".1.3.6.1.2.1.4.24.4.1.4"
	oidIPCidrRouteIfIndex      = ".1.3.6.1.2.1.4.24.4.1.5"
	oidInetCidrRouteIfIndex    = ".1.3.6.1.2.1.4.24.7.1.7"
	oidOSPFNbrTable            = ".1.3.6.1.2.1.14.10"
	oidBGPPeerTable            = ".1.3.6.1.2.1.15.3"
	oidDot1dBaseBridgeAddress  = ".1.3.6.1.2.1.17.1.1.0"
	oidDot1dBasePortIfIndex    = ".1.3.6.1.2.1.17.1.4.1.2"
	oidDot1dStpDesignatedRoot  = ".1.3.6.1.2.1.17.2.5.0"
	oidDot1dStpPortTable       = ".1.3.6.1.2.1.17.2.15"
	oidDot1dTpFdbPort          = ".1.3.6.1.2.1.17.4.3.1.2"
	oidDot1qTpFdbPort          = ".1.3.6.1.2.1.17.7.1.2.2.1.2"
	oidEntPhysicalSerialNum    = ".1.3.6.1.2.1.47.1.1.1.1.11"
	oidDot3adAggPortAttached   = ".1.2.840.10006.300.43.1.2.1.1.13"
	oidDot3adAggPortSelected   = ".1.2.840.10006.300.43.1.2.1.1.12"
	oidLLDPLocalSystemData     = ".1.0.8802.1.1.2.1.3"
	oidLLDPRemoteSystemsData   = ".1.0.8802.1.1.2.1.4"
	oidCDPCacheEntry           = ".1.3.6.1.4.1.9.9.23.1.2.1.1"
	oidCiscoVtpVlanState       = ".1.3.6.1.4.1.9.9.46.1.3.1.1.2"
)

// ObservationCache caches per-device observations within a topology collection run
// to prevent duplicate SNMP walks against the same device.
type ObservationCache struct {
	mu      sync.RWMutex
	ttl     time.Duration
	entries map[string]cachedObs
}

type cachedObs struct {
	obs *DeviceObservation
	at  time.Time
}

// NewObservationCache creates an observation cache with the given TTL.
func NewObservationCache(ttl time.Duration) *ObservationCache {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return &ObservationCache{
		ttl:     ttl,
		entries: make(map[string]cachedObs),
	}
}

// Get retrieves a fresh cached observation by key.
func (c *ObservationCache) Get(key string) (*DeviceObservation, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	ent, ok := c.entries[key]
	if !ok || time.Since(ent.at) > c.ttl {
		return nil, false
	}
	return ent.obs, true
}

// Set stores an observation in the cache.
func (c *ObservationCache) Set(key string, obs *DeviceObservation) {
	if c == nil || obs == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cachedObs{obs: obs, at: time.Now()}
}

// SNMPCollector gathers rich L2/L3/Entity/LAG/VLAN topology observations over SNMP.
type SNMPCollector struct {
	TimeoutSec      int
	Retry           int
	MaxFDB          int
	MaxRoutes       int
	MaxCiscoVLANs   int
	EnableCiscoVLAN bool
	EnableL3Routing bool
	Cache           *ObservationCache
}

// NewSNMPCollector creates an SNMPCollector with safe default rate limits.
func NewSNMPCollector(cache *ObservationCache) *SNMPCollector {
	timeout := datastore.MapConf.Timeout
	if timeout <= 0 {
		timeout = 2
	}
	retry := datastore.MapConf.Retry
	if retry < 0 {
		retry = 1
	}
	return &SNMPCollector{
		TimeoutSec:      timeout,
		Retry:           retry,
		MaxFDB:          MaxFDBEntriesPerDevice,
		MaxRoutes:       MaxRouteEntriesPerDevice,
		MaxCiscoVLANs:   MaxCiscoVLANsPerDevice,
		EnableCiscoVLAN: true,
		EnableL3Routing: true,
		Cache:           cache,
	}
}

func (c *SNMPCollector) Name() string { return "snmp" }

func (c *SNMPCollector) CanCollect(target TargetDevice) bool {
	if target.IP == "" || target.Unmanaged || target.SnmpMode == "none" {
		return false
	}
	if strings.HasPrefix(target.SnmpMode, "v3") {
		return target.User != ""
	}
	return target.Community != ""
}

func (c *SNMPCollector) buildAgent(target TargetDevice, communityOverride, contextName string) *gosnmp.GoSNMP {
	port := uint16(target.SnmpPort)
	if port == 0 {
		port = 161
	}
	comm := target.Community
	if communityOverride != "" {
		comm = communityOverride
	}
	timeout := c.TimeoutSec
	if timeout <= 0 {
		timeout = 2
	}
	agent := &gosnmp.GoSNMP{
		Target:         target.IP,
		Port:           port,
		Transport:      "udp",
		Community:      comm,
		Version:        gosnmp.Version2c,
		Timeout:        time.Duration(timeout) * time.Second,
		Retries:        c.Retry,
		MaxOids:        gosnmp.MaxOids,
		MaxRepetitions: SNMPBulkMaxRepetitions,
		ContextName:    contextName,
	}
	switch target.SnmpMode {
	case "v1":
		agent.Version = gosnmp.Version1
	case "v3auth":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthNoPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 target.User,
			AuthenticationProtocol:   gosnmp.SHA,
			AuthenticationPassphrase: target.Password,
		}
	case "v3authpriv":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 target.User,
			AuthenticationProtocol:   gosnmp.SHA,
			AuthenticationPassphrase: target.Password,
			PrivacyProtocol:          gosnmp.AES,
			PrivacyPassphrase:        target.Password,
		}
	case "v3authprivex":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 target.User,
			AuthenticationProtocol:   gosnmp.SHA256,
			AuthenticationPassphrase: target.Password,
			PrivacyProtocol:          gosnmp.AES256,
			PrivacyPassphrase:        target.Password,
		}
	case "v3sha256aes128":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 target.User,
			AuthenticationProtocol:   gosnmp.SHA256,
			AuthenticationPassphrase: target.Password,
			PrivacyProtocol:          gosnmp.AES,
			PrivacyPassphrase:        target.Password,
		}
	case "v3sha512aes256":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 target.User,
			AuthenticationProtocol:   gosnmp.SHA512,
			AuthenticationPassphrase: target.Password,
			PrivacyProtocol:          gosnmp.AES256,
			PrivacyPassphrase:        target.Password,
		}
	}
	return agent
}

func snmpWalkCompat(ctx context.Context, agent *gosnmp.GoSNMP, rootOID string, fn gosnmp.WalkFunc) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	wrapped := func(pdu gosnmp.SnmpPDU) error {
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		return fn(pdu)
	}
	if agent.Version == gosnmp.Version1 {
		return agent.Walk(rootOID, wrapped)
	}
	return agent.BulkWalk(rootOID, wrapped)
}

// Collect gathers full topology observations from a single SNMP-enabled target in one session.
func (c *SNMPCollector) Collect(ctx context.Context, target TargetDevice) (*DeviceObservation, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if !c.CanCollect(target) {
		return nil, fmt.Errorf("snmp collector: target %s lacks SNMP config", target.IP)
	}
	cacheKey := fmt.Sprintf("snmp:%s:%d:%s", target.IP, target.SnmpPort, target.ID)
	if obs, ok := c.Cache.Get(cacheKey); ok {
		return obs, nil
	}

	agent := c.buildAgent(target, "", "")
	if err := agent.Connect(); err != nil {
		return nil, err
	}
	defer agent.Conn.Close()

	targetID := target.ID
	if target.IsNetwork && targetID != "" && !strings.HasPrefix(targetID, "NET:") {
		targetID = "NET:" + targetID
	}

	obs := &DeviceObservation{
		TargetID:    targetID,
		TargetIP:    target.IP,
		Source:      "snmp",
		CollectedAt: time.Now().Unix(),
		LAGMembers:  make(map[int]int),
	}

	// 1. Basic system scalars (sysName, sysObjectID, sysDescr, ipForwarding, dot1dBaseBridgeAddress, dot1dStpDesignatedRoot)
	if err := c.collectSystemScalars(ctx, agent, obs); err != nil {
		return nil, err
	}

	// 2. ENTITY-MIB serial numbers
	c.collectEntitySerials(ctx, agent, obs)

	// 3. Interfaces (ifTable + ifXTable) and IP addresses (ipAddrTable)
	ifMap := c.collectInterfacesAndIPs(ctx, agent, obs)

	// 4. LAG membership (ifStackTable + IEEE8023-LAG-MIB)
	c.collectLAGMembership(ctx, agent, obs, ifMap)

	// 5. Bridge port -> ifIndex mapping
	portToIFIndex := c.collectBridgePortMap(ctx, agent)

	// 6. LLDP local & remote data
	c.collectLLDP(ctx, agent, obs, ifMap)

	// 7. Cisco CDP
	c.collectCDP(ctx, agent, obs)

	// 8. Spanning Tree (STP)
	c.collectSTP(ctx, agent, obs, portToIFIndex)

	// 9. FDB (Q-BRIDGE-MIB -> BRIDGE-MIB -> Cisco VLAN Indexing)
	c.collectFDB(ctx, agent, target, obs, portToIFIndex)

	// 10. ARP & IPv6 NDP (ipNetToPhysicalTable -> ipNetToMediaTable -> atTable)
	c.collectARPAndNDP(ctx, agent, obs)

	// 11. L3 dynamic routing (OSPF, BGP, Route NextHop)
	if c.EnableL3Routing {
		c.collectL3Routing(ctx, agent, obs)
	}

	// Finalize Interfaces slice from ifMap
	for _, ifc := range ifMap {
		obs.Interfaces = append(obs.Interfaces, *ifc)
	}

	c.Cache.Set(cacheKey, obs)
	return obs, nil
}

func (c *SNMPCollector) collectSystemScalars(ctx context.Context, agent *gosnmp.GoSNMP, obs *DeviceObservation) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	oids := []string{
		oidSysDescr,
		oidSysObjectID,
		oidSysName,
		oidIPForwarding,
		oidDot1dBaseBridgeAddress,
		oidDot1dStpDesignatedRoot,
	}
	res, err := agent.Get(oids)
	if err != nil {
		return err
	}
	if res == nil {
		return fmt.Errorf("snmp get returned nil response")
	}
	for _, v := range res.Variables {
		if v.Type == gosnmp.NoSuchObject || v.Type == gosnmp.NoSuchInstance || v.Value == nil {
			continue
		}
		switch normalizeOID(v.Name) {
		case oidSysDescr:
			obs.SysDescr = pduToString(v.Value)
		case oidSysObjectID:
			obs.SysObjectID = pduToString(v.Value)
		case oidSysName:
			obs.SysName = pduToString(v.Value)
		case oidIPForwarding:
			if gosnmp.ToBigInt(v.Value).Int64() == 1 {
				obs.IPForwarding = true
			}
		case oidDot1dBaseBridgeAddress:
			if m := pduToMAC(v.Value); m != "" {
				if obs.ChassisID == "" {
					obs.ChassisID = m
				}
				obs.MACAddresses = appendUnique(obs.MACAddresses, m)
			}
		case oidDot1dStpDesignatedRoot:
			if rootMAC := ParseSTPBridgeID(v.Value); rootMAC != "" {
				obs.STPRootBridge = rootMAC
			}
		}
	}
	return nil
}

func (c *SNMPCollector) collectEntitySerials(ctx context.Context, agent *gosnmp.GoSNMP, obs *DeviceObservation) {
	count := 0
	_ = snmpWalkCompat(ctx, agent, oidEntPhysicalSerialNum, func(v gosnmp.SnmpPDU) error {
		count++
		if count > 64 {
			return errWalkLimitReached
		}
		sn := strings.TrimSpace(pduToString(v.Value))
		if isMeaningfulSerial(strings.ToUpper(sn)) {
			obs.SerialNumbers = appendUnique(obs.SerialNumbers, strings.ToUpper(sn))
		}
		return nil
	})
}

func (c *SNMPCollector) collectInterfacesAndIPs(ctx context.Context, agent *gosnmp.GoSNMP, obs *DeviceObservation) map[int]*InterfaceObs {
	ifMap := make(map[int]*InterfaceObs)
	getIf := func(idx int) *InterfaceObs {
		if ifc, ok := ifMap[idx]; ok {
			return ifc
		}
		ifc := &InterfaceObs{IfIndex: idx}
		ifMap[idx] = ifc
		return ifc
	}

	// ifDescr (.1.3.6.1.2.1.2.2.1.2), ifType (.3), ifPhysAddress (.6), ifAdminStatus (.7), ifOperStatus (.8)
	_ = snmpWalkCompat(ctx, agent, oidIfTable+".1.2", func(v gosnmp.SnmpPDU) error {
		if idx, ok := lastOIDInt(v.Name); ok {
			getIf(idx).Descr = pduToString(v.Value)
		}
		return nil
	})
	_ = snmpWalkCompat(ctx, agent, oidIfTable+".1.3", func(v gosnmp.SnmpPDU) error {
		if idx, ok := lastOIDInt(v.Name); ok {
			t := gosnmp.ToBigInt(v.Value).Int64()
			ifc := getIf(idx)
			ifc.IfType = t
			if t == 161 { // ieee8023adLag
				ifc.IsLAG = true
			}
		}
		return nil
	})
	_ = snmpWalkCompat(ctx, agent, oidIfTable+".1.6", func(v gosnmp.SnmpPDU) error {
		if idx, ok := lastOIDInt(v.Name); ok {
			if m := pduToMAC(v.Value); m != "" {
				getIf(idx).MAC = m
				obs.MACAddresses = appendUnique(obs.MACAddresses, m)
			}
		}
		return nil
	})
	_ = snmpWalkCompat(ctx, agent, oidIfTable+".1.8", func(v gosnmp.SnmpPDU) error {
		if idx, ok := lastOIDInt(v.Name); ok {
			getIf(idx).OperUp = gosnmp.ToBigInt(v.Value).Int64() == 1
		}
		return nil
	})
	// ifName (.1.3.6.1.2.1.31.1.1.1.1) and ifHighSpeed (.15)
	_ = snmpWalkCompat(ctx, agent, oidIfXTable+".1.1", func(v gosnmp.SnmpPDU) error {
		if idx, ok := lastOIDInt(v.Name); ok {
			getIf(idx).Name = pduToString(v.Value)
		}
		return nil
	})
	_ = snmpWalkCompat(ctx, agent, oidIfXTable+".1.15", func(v gosnmp.SnmpPDU) error {
		if idx, ok := lastOIDInt(v.Name); ok {
			getIf(idx).SpeedMbps = gosnmp.ToBigInt(v.Value).Int64()
		}
		return nil
	})

	// ipAdEntIfIndex (.1.3.6.1.2.1.4.20.1.2.<ip>) gives both IPv4 addresses and their interface index
	_ = snmpWalkCompat(ctx, agent, oidIPAddrTable+".1.2", func(v gosnmp.SnmpPDU) error {
		suffix := trimOIDPrefix(v.Name, oidIPAddrTable+".1.2")
		parts := strings.Split(suffix, ".")
		if len(parts) == 4 {
			ip := strings.Join(parts, ".")
			if isUsableDeviceIP(ip) {
				obs.IPAddresses = appendUnique(obs.IPAddresses, ip)
				ifIdx := int(gosnmp.ToBigInt(v.Value).Int64())
				if ifIdx > 0 {
					ifc := getIf(ifIdx)
					ifc.IPs = appendUnique(ifc.IPs, ip)
				}
			}
		}
		return nil
	})

	return ifMap
}

func (c *SNMPCollector) collectLAGMembership(ctx context.Context, agent *gosnmp.GoSNMP, obs *DeviceObservation, ifMap map[int]*InterfaceObs) {
	// 1. IEEE8023-LAG-MIB: dot3adAggPortAttachedAggID.<memberIfIndex> = <lagIfIndex>
	_ = snmpWalkCompat(ctx, agent, oidDot3adAggPortAttached, func(v gosnmp.SnmpPDU) error {
		memberIdx, ok := lastOIDInt(v.Name)
		if !ok || memberIdx <= 0 {
			return nil
		}
		lagIdx := int(gosnmp.ToBigInt(v.Value).Int64())
		if lagIdx > 0 && lagIdx != memberIdx {
			obs.LAGMembers[memberIdx] = lagIdx
			if ifc, ok := ifMap[memberIdx]; ok {
				ifc.LAGParent = lagIdx
			}
			if lagIf, ok := ifMap[lagIdx]; ok {
				lagIf.IsLAG = true
			}
		}
		return nil
	})
	if len(obs.LAGMembers) == 0 {
		_ = snmpWalkCompat(ctx, agent, oidDot3adAggPortSelected, func(v gosnmp.SnmpPDU) error {
			memberIdx, ok := lastOIDInt(v.Name)
			if !ok || memberIdx <= 0 {
				return nil
			}
			lagIdx := int(gosnmp.ToBigInt(v.Value).Int64())
			if lagIdx > 0 && lagIdx != memberIdx {
				obs.LAGMembers[memberIdx] = lagIdx
				if ifc, ok := ifMap[memberIdx]; ok {
					ifc.LAGParent = lagIdx
				}
				if lagIf, ok := ifMap[lagIdx]; ok {
					lagIf.IsLAG = true
				}
			}
			return nil
		})
	}

	// 2. IF-MIB ifStackStatus.<higherLayer>.<lowerLayer> = active(1)
	// When higherLayer is a LAG (ifType == 161, IsLAG, or propVirtual(53) Port-channel/AE/Bond)
	// and lowerLayer is physical ethernet (ifType == 6)
	_ = snmpWalkCompat(ctx, agent, oidIfStackStatus, func(v gosnmp.SnmpPDU) error {
		if gosnmp.ToBigInt(v.Value).Int64() != 1 { // active
			return nil
		}
		suffix := trimOIDPrefix(v.Name, oidIfStackStatus)
		parts := strings.Split(suffix, ".")
		if len(parts) != 2 {
			return nil
		}
		higher, err1 := strconv.Atoi(parts[0])
		lower, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil || higher <= 0 || lower <= 0 || higher == lower {
			return nil
		}
		hiIf := ifMap[higher]
		loIf := ifMap[lower]
		if hiIf != nil && loIf != nil && isLAGInterface(hiIf) && loIf.IfType == 6 {
			obs.LAGMembers[lower] = higher
			loIf.LAGParent = higher
			hiIf.IsLAG = true
		}
		return nil
	})
}

func isLAGInterface(ifc *InterfaceObs) bool {
	if ifc == nil {
		return false
	}
	if ifc.IsLAG || ifc.IfType == 161 {
		return true
	}
	// Cisco IOS/IOS-XE/vIOS-L2 reports Port-channel as propVirtual(53)
	if ifc.IfType == 53 || ifc.IfType == 0 {
		return isLAGInterfaceName(ifc.Name) || isLAGInterfaceName(ifc.Descr)
	}
	return false
}

func isLAGInterfaceName(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return false
	}
	prefixes := []string{
		"port-channel", "portchannel", "etherchannel",
		"bridge-aggregation", "route-aggregation",
		"eth-trunk", "bond", "lag",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	// Short prefixes that must be followed by a digit (e.g., "po1", "ae0")
	for _, p := range []string{"po", "ae"} {
		if strings.HasPrefix(s, p) && len(s) > len(p) && s[len(p)] >= '0' && s[len(p)] <= '9' {
			return true
		}
	}
	return false
}

func (c *SNMPCollector) collectBridgePortMap(ctx context.Context, agent *gosnmp.GoSNMP) map[int]int {
	portToIF := make(map[int]int)
	_ = snmpWalkCompat(ctx, agent, oidDot1dBasePortIfIndex, func(v gosnmp.SnmpPDU) error {
		if bp, ok := lastOIDInt(v.Name); ok && bp > 0 {
			portToIF[bp] = int(gosnmp.ToBigInt(v.Value).Int64())
		}
		return nil
	})
	return portToIF
}

func (c *SNMPCollector) collectLLDP(ctx context.Context, agent *gosnmp.GoSNMP, obs *DeviceObservation, ifMap map[int]*InterfaceObs) {
	// Local LLDP info: lldpLocChassisId (.3.2.0), lldpLocSysName (.3.3.0), lldpLocSysCapEnabled (.3.6.0),
	// lldpLocPortId (.3.7.1.3.<locPortNum>), lldpLocPortDesc (.3.7.1.4.<locPortNum>)
	locPortID := make(map[int]string)
	locPortDesc := make(map[int]string)
	_ = snmpWalkCompat(ctx, agent, oidLLDPLocalSystemData, func(v gosnmp.SnmpPDU) error {
		oid := normalizeOID(v.Name)
		switch {
		case strings.HasPrefix(oid, oidLLDPLocalSystemData+".2."): // lldpLocChassisId
			if m := pduToMAC(v.Value); m != "" {
				obs.ChassisID = m
				obs.MACAddresses = appendUnique(obs.MACAddresses, m)
			} else if s := pduToString(v.Value); s != "" {
				obs.ChassisID = s
			}
		case strings.HasPrefix(oid, oidLLDPLocalSystemData+".3."): // lldpLocSysName
			if obs.SysName == "" {
				obs.SysName = pduToString(v.Value)
			}
		case strings.HasPrefix(oid, oidLLDPLocalSystemData+".6."): // lldpLocSysCapEnabled
			obs.Capabilities = append(obs.Capabilities, parseLLDPCapabilities(v.Value)...)
		case strings.HasPrefix(oid, oidLLDPLocalSystemData+".7.1.3."): // lldpLocPortId
			if lp, ok := lastOIDInt(oid); ok {
				pid := pduToPortIDString(v.Value)
				locPortID[lp] = pid
				if ifc, ok := ifMap[lp]; ok {
					ifc.LLDPPortID = pid
				}
			}
		case strings.HasPrefix(oid, oidLLDPLocalSystemData+".7.1.4."): // lldpLocPortDesc
			if lp, ok := lastOIDInt(oid); ok {
				locPortDesc[lp] = pduToString(v.Value)
			}
		}
		return nil
	})

	// Build localPortNum -> actual ifIndex resolver (handles switches where lldpLocPortNum != ifIndex)
	locPortToIfIndex := make(map[int]int)
	for lp, pid := range locPortID {
		normPID := NormalizePortName(pid)
		normDesc := NormalizePortName(locPortDesc[lp])
		matched := 0
		for idx, ifc := range ifMap {
			if normPID != "" && (NormalizePortName(ifc.Name) == normPID || NormalizePortName(ifc.Descr) == normPID) {
				matched = idx
				break
			}
			if normDesc != "" && (NormalizePortName(ifc.Name) == normDesc || NormalizePortName(ifc.Descr) == normDesc) {
				matched = idx
				break
			}
		}
		if matched > 0 {
			locPortToIfIndex[lp] = matched
			ifMap[matched].LLDPPortID = pid
		} else if _, ok := ifMap[lp]; ok {
			locPortToIfIndex[lp] = lp
		}
	}

	// Remote LLDP table:
	// lldpRemEntry (.1.0.8802.1.1.2.1.4.1.1.<col>.<timeMark>.<locPortNum>.<remIndex>)
	// lldpRemManAddrEntry (.1.0.8802.1.1.2.1.4.2.1.<col>.<timeMark>.<locPortNum>.<remIndex>.<addrSubtype>.<addrLen>.<addr...>)
	remMap := make(map[string]*NeighborObs)
	getRem := func(key string, locPortNum int) *NeighborObs {
		if nb, ok := remMap[key]; ok {
			return nb
		}
		ifIdx := locPortNum
		if mapped, ok := locPortToIfIndex[locPortNum]; ok {
			ifIdx = mapped
		}
		nb := &NeighborObs{
			Protocol:      "LLDP",
			LocalIfIndex:  ifIdx,
			LocalPortID:   locPortID[locPortNum],
			LocalPortName: locPortDesc[locPortNum],
		}
		remMap[key] = nb
		return nb
	}

	remEntryPrefix := oidLLDPRemoteSystemsData + ".1.1."
	remManPrefix := oidLLDPRemoteSystemsData + ".2.1."
	_ = snmpWalkCompat(ctx, agent, oidLLDPRemoteSystemsData, func(v gosnmp.SnmpPDU) error {
		oid := normalizeOID(v.Name)
		if strings.HasPrefix(oid, remEntryPrefix) {
			rest := strings.TrimPrefix(oid, remEntryPrefix)
			parts := strings.Split(rest, ".")
			if len(parts) < 4 {
				return nil
			}
			col := parts[0]
			key := strings.Join(parts[1:4], ".") // timeMark.locPortNum.remIndex
			locPortNum, _ := strconv.Atoi(parts[2])
			nb := getRem(key, locPortNum)
			switch col {
			case "5": // lldpRemChassisId
				if m := pduToMAC(v.Value); m != "" {
					nb.RemoteChassis = m
				} else {
					nb.RemoteChassis = pduToString(v.Value)
				}
			case "7": // lldpRemPortId
				nb.RemotePortID = pduToPortIDString(v.Value)
			case "8": // lldpRemPortDesc
				nb.RemotePortName = pduToString(v.Value)
			case "9": // lldpRemSysName
				nb.RemoteSysName = pduToString(v.Value)
			case "10": // lldpRemSysDesc
				nb.RemoteDescr = pduToString(v.Value)
			case "12": // lldpRemSysCapEnabled
				nb.Capabilities = parseLLDPCapabilities(v.Value)
			}
		} else if strings.HasPrefix(oid, remManPrefix) {
			rest := strings.TrimPrefix(oid, remManPrefix)
			parts := strings.Split(rest, ".")
			if len(parts) < 6 {
				return nil
			}
			key, ip := ParseLLDPManAddrSuffix(parts[1:])
			if key != "" && ip != "" {
				if nb, ok := remMap[key]; ok {
					// Prefer IPv4 management address if not yet set
					if nb.RemoteIP == "" || (strings.Contains(nb.RemoteIP, ":") && !strings.Contains(ip, ":")) {
						nb.RemoteIP = ip
					}
				}
				obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, ip)
			}
		}
		return nil
	})

	for _, nb := range remMap {
		if nb.RemoteChassis != "" || nb.RemoteIP != "" || nb.RemoteSysName != "" {
			obs.LLDPNeighbors = append(obs.LLDPNeighbors, *nb)
		}
	}
}

func (c *SNMPCollector) collectCDP(ctx context.Context, agent *gosnmp.GoSNMP, obs *DeviceObservation) {
	cdpMap := make(map[string]*NeighborObs)
	prefix := oidCDPCacheEntry + "."
	_ = snmpWalkCompat(ctx, agent, oidCDPCacheEntry, func(v gosnmp.SnmpPDU) error {
		oid := normalizeOID(v.Name)
		if !strings.HasPrefix(oid, prefix) {
			return nil
		}
		rest := strings.TrimPrefix(oid, prefix)
		parts := strings.Split(rest, ".")
		if len(parts) < 3 {
			return nil
		}
		col := parts[0]
		ifIdx, _ := strconv.Atoi(parts[1])
		key := strings.Join(parts[1:], ".")
		nb, ok := cdpMap[key]
		if !ok {
			nb = &NeighborObs{
				Protocol:     "CDP",
				LocalIfIndex: ifIdx,
			}
			cdpMap[key] = nb
		}
		switch col {
		case "4": // cdpCacheAddress
			if ip := parseRawIPBytes(v.Value); ip != "" {
				nb.RemoteIP = ip
				obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, ip)
			}
		case "6": // cdpCacheDeviceId
			nb.RemoteSysName = pduToString(v.Value)
		case "7": // cdpCacheDevicePort
			nb.RemotePortName = pduToString(v.Value)
			nb.RemotePortID = nb.RemotePortName
		case "8": // cdpCachePlatform
			nb.RemotePlatform = pduToString(v.Value)
		}
		return nil
	})
	for _, nb := range cdpMap {
		if nb.RemoteSysName != "" || nb.RemoteIP != "" {
			obs.CDPNeighbors = append(obs.CDPNeighbors, *nb)
		}
	}
}

func (c *SNMPCollector) collectSTP(ctx context.Context, agent *gosnmp.GoSNMP, obs *DeviceObservation, portToIF map[int]int) {
	// dot1dStpPortTable: .1.3.6.1.2.1.17.2.15.1.<col>.<portNum>
	// col 3 = dot1dStpPortState, col 8 = dot1dStpPortDesignatedBridge, col 9 = dot1dStpPortDesignatedPort
	stpMap := make(map[int]*STPNeighborObs)
	prefix := oidDot1dStpPortTable + ".1."
	_ = snmpWalkCompat(ctx, agent, oidDot1dStpPortTable, func(v gosnmp.SnmpPDU) error {
		oid := normalizeOID(v.Name)
		if !strings.HasPrefix(oid, prefix) {
			return nil
		}
		rest := strings.TrimPrefix(oid, prefix)
		parts := strings.Split(rest, ".")
		if len(parts) != 2 {
			return nil
		}
		col := parts[0]
		portNum, err := strconv.Atoi(parts[1])
		if err != nil || portNum <= 0 {
			return nil
		}
		ifIdx := portNum
		if mapped, ok := portToIF[portNum]; ok && mapped > 0 {
			ifIdx = mapped
		}
		ent, ok := stpMap[portNum]
		if !ok {
			ent = &STPNeighborObs{LocalIfIndex: ifIdx}
			stpMap[portNum] = ent
		}
		switch col {
		case "3":
			ent.PortState = int(gosnmp.ToBigInt(v.Value).Int64())
		case "8":
			ent.DesignatedBridge = ParseSTPBridgeID(v.Value)
		case "9":
			if b, ok := v.Value.([]byte); ok && len(b) >= 2 {
				ent.DesignatedPort = int(b[len(b)-1])
			}
		}
		return nil
	})
	for _, stp := range stpMap {
		if stp.DesignatedBridge != "" {
			obs.STPNeighbors = append(obs.STPNeighbors, *stp)
		}
	}
}

func (c *SNMPCollector) collectFDB(ctx context.Context, agent *gosnmp.GoSNMP, target TargetDevice, obs *DeviceObservation, portToIF map[int]int) {
	maxEntries := c.MaxFDB
	if maxEntries <= 0 {
		maxEntries = MaxFDBEntriesPerDevice
	}

	// 1. Try Q-BRIDGE-MIB (dot1qTpFdbPort.<vlan>.<6 MAC octets>)
	_ = snmpWalkCompat(ctx, agent, oidDot1qTpFdbPort, func(v gosnmp.SnmpPDU) error {
		if len(obs.FDBEntries) >= maxEntries {
			return errWalkLimitReached
		}
		suffix := trimOIDPrefix(v.Name, oidDot1qTpFdbPort)
		parts := strings.Split(suffix, ".")
		if len(parts) != 7 {
			return nil
		}
		vlan, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil
		}
		mac := oidOctetsToMAC(parts[1:7])
		port := int(gosnmp.ToBigInt(v.Value).Int64())
		if mac == "" || port <= 0 {
			return nil
		}
		ifIdx := port
		if mapped, ok := portToIF[port]; ok && mapped > 0 {
			ifIdx = mapped
		}
		obs.FDBEntries = append(obs.FDBEntries, FDBObs{
			VLAN:    vlan,
			MAC:     mac,
			Port:    port,
			IfIndex: ifIdx,
		})
		return nil
	})

	if len(obs.FDBEntries) > 0 {
		return
	}

	// 2. Fallback to standard BRIDGE-MIB (dot1dTpFdbPort.<6 MAC octets>)
	c.walkDot1dFDB(ctx, agent, 0, portToIF, obs, maxEntries)

	// 3. Cisco VLAN Community / SNMPv3 Context Indexing when Cisco OID detected
	if c.EnableCiscoVLAN && isCiscoSysObjectID(obs.SysObjectID) {
		vlans := c.collectCiscoActiveVLANs(ctx, agent)
		seen := make(map[string]bool, len(obs.FDBEntries))
		for _, e := range obs.FDBEntries {
			seen[fmt.Sprintf("%d|%s|%d", e.VLAN, e.MAC, e.IfIndex)] = true
		}
		maxV := c.MaxCiscoVLANs
		if maxV <= 0 {
			maxV = MaxCiscoVLANsPerDevice
		}
		scanned := 0
		consecutiveErrors := 0
		for _, vlan := range vlans {
			if vlan <= 1 || (vlan >= 1002 && vlan <= 1005) { // Skip default VLAN 1 (already walked) and legacy FDDI/TR VLANs
				continue
			}
			if scanned >= maxV || len(obs.FDBEntries) >= maxEntries || consecutiveErrors >= 2 {
				break
			}
			if ctx != nil && ctx.Err() != nil {
				break
			}
			scanned++
			var vlanAgent *gosnmp.GoSNMP
			if strings.HasPrefix(target.SnmpMode, "v3") {
				vlanAgent = c.buildAgent(target, "", fmt.Sprintf("vlan-%d", vlan))
			} else {
				vlanAgent = c.buildAgent(target, fmt.Sprintf("%s@%d", target.Community, vlan), "")
			}
			if err := vlanAgent.Connect(); err != nil {
				consecutiveErrors++
				continue
			}
			vPortMap := c.collectBridgePortMap(ctx, vlanAgent)
			effectivePortMap := vPortMap
			if len(effectivePortMap) == 0 {
				effectivePortMap = portToIF
			}
			before := len(obs.FDBEntries)
			walkErr := c.walkDot1dFDB(ctx, vlanAgent, vlan, effectivePortMap, obs, maxEntries)
			_ = vlanAgent.Conn.Close()
			if len(vPortMap) == 0 && walkErr != nil && !errors.Is(walkErr, errWalkLimitReached) {
				consecutiveErrors++
				continue
			}
			consecutiveErrors = 0
			// Deduplicate newly added entries
			if len(obs.FDBEntries) > before {
				dedup := obs.FDBEntries[:before]
				for _, e := range obs.FDBEntries[before:] {
					k := fmt.Sprintf("%d|%s|%d", e.VLAN, e.MAC, e.IfIndex)
					if !seen[k] {
						seen[k] = true
						dedup = append(dedup, e)
					}
				}
				obs.FDBEntries = dedup
			}
		}
	}
}

func (c *SNMPCollector) walkDot1dFDB(ctx context.Context, agent *gosnmp.GoSNMP, vlan int, portToIF map[int]int, obs *DeviceObservation, maxEntries int) error {
	return snmpWalkCompat(ctx, agent, oidDot1dTpFdbPort, func(v gosnmp.SnmpPDU) error {
		if len(obs.FDBEntries) >= maxEntries {
			return errWalkLimitReached
		}
		suffix := trimOIDPrefix(v.Name, oidDot1dTpFdbPort)
		parts := strings.Split(suffix, ".")
		if len(parts) != 6 {
			return nil
		}
		mac := oidOctetsToMAC(parts)
		port := int(gosnmp.ToBigInt(v.Value).Int64())
		if mac == "" || port <= 0 {
			return nil
		}
		ifIdx := port
		if mapped, ok := portToIF[port]; ok && mapped > 0 {
			ifIdx = mapped
		}
		obs.FDBEntries = append(obs.FDBEntries, FDBObs{
			VLAN:    vlan,
			MAC:     mac,
			Port:    port,
			IfIndex: ifIdx,
		})
		return nil
	})
}

func (c *SNMPCollector) collectCiscoActiveVLANs(ctx context.Context, agent *gosnmp.GoSNMP) []int {
	var vlans []int
	_ = snmpWalkCompat(ctx, agent, oidCiscoVtpVlanState, func(v gosnmp.SnmpPDU) error {
		if gosnmp.ToBigInt(v.Value).Int64() != 1 { // operational(1)
			return nil
		}
		if vlanID, ok := lastOIDInt(v.Name); ok && vlanID > 0 && vlanID < 4095 {
			vlans = append(vlans, vlanID)
		}
		return nil
	})
	return vlans
}

func (c *SNMPCollector) collectARPAndNDP(ctx context.Context, agent *gosnmp.GoSNMP, obs *DeviceObservation) {
	seen := make(map[string]bool)
	addEntry := func(ifIdx int, ip, mac string, isV6 bool) {
		if ip == "" || mac == "" || !isUsableDeviceIP(ip) {
			return
		}
		k := fmt.Sprintf("%d|%s|%s", ifIdx, ip, mac)
		if seen[k] {
			return
		}
		seen[k] = true
		obs.ARPNDPNeighbors = append(obs.ARPNDPNeighbors, ARPNDPObs{
			IfIndex: ifIdx,
			IP:      ip,
			MAC:     mac,
			IsIPv6:  isV6,
		})
		if !isV6 {
			obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, ip)
		}
	}

	// 1. IP-MIB ipNetToPhysicalPhysAddress (supports both IPv4 and IPv6 NDP!)
	_ = snmpWalkCompat(ctx, agent, oidIPNetToPhysicalPhysAddr, func(v gosnmp.SnmpPDU) error {
		suffix := trimOIDPrefix(v.Name, oidIPNetToPhysicalPhysAddr)
		ifIdx, ip, isV6, ok := ParseIPNetToPhysicalSuffix(suffix)
		if !ok {
			return nil
		}
		mac := pduToMAC(v.Value)
		addEntry(ifIdx, ip, mac, isV6)
		return nil
	})

	if len(obs.ARPNDPNeighbors) > 0 {
		return
	}

	// 2. Fallback to IPv4 ipNetToMediaPhysAddress (.ifIndex.a.b.c.d)
	_ = snmpWalkCompat(ctx, agent, oidIPNetToMediaPhysAddress, func(v gosnmp.SnmpPDU) error {
		suffix := trimOIDPrefix(v.Name, oidIPNetToMediaPhysAddress)
		parts := strings.Split(suffix, ".")
		if len(parts) >= 5 {
			ifIdx, _ := strconv.Atoi(parts[0])
			ip := strings.Join(parts[len(parts)-4:], ".")
			mac := pduToMAC(v.Value)
			addEntry(ifIdx, ip, mac, false)
		}
		return nil
	})

	if len(obs.ARPNDPNeighbors) > 0 {
		return
	}

	// 3. Legacy RFC1213 atPhysAddress
	_ = snmpWalkCompat(ctx, agent, oidAtPhysAddress, func(v gosnmp.SnmpPDU) error {
		suffix := trimOIDPrefix(v.Name, oidAtPhysAddress)
		parts := strings.Split(suffix, ".")
		if len(parts) >= 5 {
			ifIdx, _ := strconv.Atoi(parts[0])
			ip := strings.Join(parts[len(parts)-4:], ".")
			mac := pduToMAC(v.Value)
			addEntry(ifIdx, ip, mac, false)
		}
		return nil
	})
}

func (c *SNMPCollector) collectL3Routing(ctx context.Context, agent *gosnmp.GoSNMP, obs *DeviceObservation) {
	// 1. OSPF-MIB ospfNbrTable (.1.3.6.1.2.1.14.10.1.<col>.<ip>.<addrLessIf>)
	ospfMap := make(map[string]*L3NeighborObs)
	ospfPrefix := oidOSPFNbrTable + ".1."
	_ = snmpWalkCompat(ctx, agent, oidOSPFNbrTable, func(v gosnmp.SnmpPDU) error {
		oid := normalizeOID(v.Name)
		if !strings.HasPrefix(oid, ospfPrefix) {
			return nil
		}
		rest := strings.TrimPrefix(oid, ospfPrefix)
		parts := strings.Split(rest, ".")
		if len(parts) < 6 {
			return nil
		}
		col := parts[0]
		key := strings.Join(parts[1:], ".")
		nb, ok := ospfMap[key]
		if !ok {
			nb = &L3NeighborObs{
				Protocol: "OSPF",
				RemoteIP: strings.Join(parts[1:5], "."),
			}
			ospfMap[key] = nb
		}
		switch col {
		case "1": // ospfNbrIpAddr
			if ip := parseRawIPBytes(v.Value); ip != "" {
				nb.RemoteIP = ip
			}
		case "3": // ospfNbrRtrId
			if rid := parseRawIPBytes(v.Value); rid != "" {
				nb.RemoteRtrID = rid
			}
		case "6": // ospfNbrState (8 == full)
			st := gosnmp.ToBigInt(v.Value).Int64()
			if st == 8 {
				nb.State = "full"
			} else {
				nb.State = strconv.FormatInt(st, 10)
			}
		}
		return nil
	})
	for _, nb := range ospfMap {
		if nb.RemoteIP != "" && isUsableDeviceIP(nb.RemoteIP) {
			obs.L3Neighbors = append(obs.L3Neighbors, *nb)
			obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, nb.RemoteIP)
		}
	}

	// 2. BGP4-MIB bgpPeerTable (.1.3.6.1.2.1.15.3.1.<col>.<peerIP>)
	bgpMap := make(map[string]*L3NeighborObs)
	bgpPrefix := oidBGPPeerTable + ".1."
	_ = snmpWalkCompat(ctx, agent, oidBGPPeerTable, func(v gosnmp.SnmpPDU) error {
		oid := normalizeOID(v.Name)
		if !strings.HasPrefix(oid, bgpPrefix) {
			return nil
		}
		rest := strings.TrimPrefix(oid, bgpPrefix)
		parts := strings.Split(rest, ".")
		if len(parts) < 5 {
			return nil
		}
		col := parts[0]
		key := strings.Join(parts[1:], ".")
		nb, ok := bgpMap[key]
		if !ok {
			nb = &L3NeighborObs{
				Protocol: "BGP",
				RemoteIP: strings.Join(parts[1:5], "."),
			}
			bgpMap[key] = nb
		}
		switch col {
		case "2": // bgpPeerState (6 == established)
			st := gosnmp.ToBigInt(v.Value).Int64()
			if st == 6 {
				nb.State = "established"
			} else {
				nb.State = strconv.FormatInt(st, 10)
			}
		case "7": // bgpPeerRemoteAddr
			if ip := parseRawIPBytes(v.Value); ip != "" {
				nb.RemoteIP = ip
			}
		case "9": // bgpPeerRemoteAs
			nb.RemoteAS = gosnmp.ToBigInt(v.Value).Int64()
		}
		return nil
	})
	for _, nb := range bgpMap {
		if nb.RemoteIP != "" && isUsableDeviceIP(nb.RemoteIP) && nb.State == "established" {
			obs.L3Neighbors = append(obs.L3Neighbors, *nb)
			obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, nb.RemoteIP)
		}
	}

	// 3. Routing NextHops (IP-FORWARD-MIB inetCidrRouteIfIndex -> fallback ipCidrRouteIfIndex)
	// Protected with circuit breaker MaxRoutes to survive full-BGP-table routers.
	maxRoutes := c.MaxRoutes
	if maxRoutes <= 0 {
		maxRoutes = MaxRouteEntriesPerDevice
	}
	seenNextHop := make(map[string]bool)
	routeCount := 0
	_ = snmpWalkCompat(ctx, agent, oidInetCidrRouteIfIndex, func(v gosnmp.SnmpPDU) error {
		routeCount++
		if routeCount > maxRoutes {
			return errWalkLimitReached
		}
		suffix := trimOIDPrefix(v.Name, oidInetCidrRouteIfIndex)
		nhIP, prefixLen, ok := ParseInetCidrRouteSuffix(suffix)
		if !ok || !isUsableDeviceIP(nhIP) || seenNextHop[nhIP] {
			return nil
		}
		seenNextHop[nhIP] = true
		ifIdx := int(gosnmp.ToBigInt(v.Value).Int64())
		obs.L3Neighbors = append(obs.L3Neighbors, L3NeighborObs{
			Protocol:     "Route",
			LocalIfIndex: ifIdx,
			RemoteIP:     nhIP,
			PrefixLen:    prefixLen,
			State:        "active",
		})
		obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, nhIP)
		return nil
	})

	if len(seenNextHop) == 0 {
		routeCount = 0
		_ = snmpWalkCompat(ctx, agent, oidIPCidrRouteIfIndex, func(v gosnmp.SnmpPDU) error {
			routeCount++
			if routeCount > maxRoutes {
				return errWalkLimitReached
			}
			// Index: dest(4).mask(4).tos(1).nextHop(4) = 13 sub-ids
			suffix := trimOIDPrefix(v.Name, oidIPCidrRouteIfIndex)
			parts := strings.Split(suffix, ".")
			if len(parts) != 13 {
				return nil
			}
			nhIP := strings.Join(parts[9:13], ".")
			if !isUsableDeviceIP(nhIP) || seenNextHop[nhIP] {
				return nil
			}
			seenNextHop[nhIP] = true
			ifIdx := int(gosnmp.ToBigInt(v.Value).Int64())
			obs.L3Neighbors = append(obs.L3Neighbors, L3NeighborObs{
				Protocol:     "Route",
				LocalIfIndex: ifIdx,
				RemoteIP:     nhIP,
				State:        "active",
			})
			obs.NextHopSeeds = appendUnique(obs.NextHopSeeds, nhIP)
			return nil
		})
	}
}

// -----------------------------------------------------------------------------
// Exported Pure Parsing Helpers (for deterministic unit tests)
// -----------------------------------------------------------------------------

// ParseIPNetToPhysicalSuffix parses the OID suffix of ipNetToPhysicalPhysAddress:
// <ifIndex>.<addrType(1=ipv4,2=ipv6)>.<addrLen>.<addr octets...>
// (Some agents omit addrLen when the address is fixed-length; both forms are handled.)
func ParseIPNetToPhysicalSuffix(suffix string) (ifIndex int, ip string, isIPv6 bool, ok bool) {
	parts := strings.Split(strings.Trim(suffix, "."), ".")
	if len(parts) < 6 {
		return 0, "", false, false
	}
	idx, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", false, false
	}
	addrType, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, "", false, false
	}
	switch addrType {
	case 1: // IPv4
		if len(parts) >= 7 && parts[2] == "4" {
			ip = strings.Join(parts[3:7], ".")
			return idx, ip, false, net.ParseIP(ip) != nil
		}
		if len(parts) == 6 {
			ip = strings.Join(parts[2:6], ".")
			return idx, ip, false, net.ParseIP(ip) != nil
		}
	case 2: // IPv6
		var octets []string
		if len(parts) >= 19 && parts[2] == "16" {
			octets = parts[3:19]
		} else if len(parts) == 18 {
			octets = parts[2:18]
		}
		if len(octets) == 16 {
			b := make([]byte, 16)
			for i, s := range octets {
				v, err := strconv.Atoi(s)
				if err != nil || v < 0 || v > 255 {
					return 0, "", true, false
				}
				b[i] = byte(v)
			}
			parsed := net.IP(b)
			return idx, parsed.String(), true, true
		}
	}
	return 0, "", false, false
}

// ParseLLDPManAddrSuffix parses parts after column in lldpRemManAddrEntry:
// <timeMark>.<locPortNum>.<remIndex>.<addrSubtype>.<addrLen>.<addr...>
func ParseLLDPManAddrSuffix(parts []string) (remKey string, ip string) {
	if len(parts) < 5 {
		return "", ""
	}
	remKey = strings.Join(parts[0:3], ".")
	// Search for IPv4 (subtype=1, len=4) or IPv6 (subtype=2, len=16) starting from index 3
	for i := 3; i+2 <= len(parts); i++ {
		if parts[i] == "1" && parts[i+1] == "4" && i+6 <= len(parts) {
			cand := strings.Join(parts[i+2:i+6], ".")
			if net.ParseIP(cand) != nil {
				return remKey, cand
			}
		}
		if parts[i] == "2" && parts[i+1] == "16" && i+18 <= len(parts) {
			b := make([]byte, 16)
			valid := true
			for k := 0; k < 16; k++ {
				v, err := strconv.Atoi(parts[i+2+k])
				if err != nil || v < 0 || v > 255 {
					valid = false
					break
				}
				b[k] = byte(v)
			}
			if valid {
				return remKey, net.IP(b).String()
			}
		}
	}
	return remKey, ""
}

// ParseInetCidrRouteSuffix extracts nextHop IP and destination prefix length from
// inetCidrRouteEntry index:
// <destType>.<destLen>.<dest...>.<pfxLen>.<policyLen>.<policy...>.<nhType>.<nhLen>.<nh...>
func ParseInetCidrRouteSuffix(suffix string) (nextHopIP string, prefixLen int, ok bool) {
	parts := strings.Split(strings.Trim(suffix, "."), ".")
	if len(parts) < 10 {
		return "", 0, false
	}
	pos := 0
	// destType
	destType, err := strconv.Atoi(parts[pos])
	if err != nil {
		return "", 0, false
	}
	pos++
	// destLen
	destLen, err := strconv.Atoi(parts[pos])
	if err != nil || destLen < 0 || pos+1+destLen >= len(parts) {
		return "", 0, false
	}
	pos += 1 + destLen
	// pfxLen
	if pos >= len(parts) {
		return "", 0, false
	}
	prefixLen, err = strconv.Atoi(parts[pos])
	if err != nil {
		return "", 0, false
	}
	pos++
	// policy OID (length-prefixed)
	if pos >= len(parts) {
		return "", 0, false
	}
	polLen, err := strconv.Atoi(parts[pos])
	if err != nil || polLen < 0 || pos+1+polLen >= len(parts) {
		return "", 0, false
	}
	pos += 1 + polLen
	// nextHopType, nextHopLen, nextHop octets
	if pos+2 > len(parts) {
		return "", 0, false
	}
	nhType, err1 := strconv.Atoi(parts[pos])
	nhLen, err2 := strconv.Atoi(parts[pos+1])
	if err1 != nil || err2 != nil || pos+2+nhLen > len(parts) {
		return "", 0, false
	}
	nhOctets := parts[pos+2 : pos+2+nhLen]
	_ = destType
	if nhType == 1 && nhLen == 4 {
		ip := strings.Join(nhOctets, ".")
		if net.ParseIP(ip) != nil {
			return ip, prefixLen, true
		}
	}
	if nhType == 2 && nhLen == 16 {
		b := make([]byte, 16)
		for i, s := range nhOctets {
			v, err := strconv.Atoi(s)
			if err != nil || v < 0 || v > 255 {
				return "", 0, false
			}
			b[i] = byte(v)
		}
		return net.IP(b).String(), prefixLen, true
	}
	return "", 0, false
}

// ParseSTPBridgeID extracts the 6-byte bridge MAC address from an 8-byte STP BridgeId (2-byte priority + 6-byte MAC).
func ParseSTPBridgeID(val interface{}) string {
	var b []byte
	switch v := val.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return ""
	}
	if len(b) >= 8 {
		return NormalizeMAC(fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", b[2], b[3], b[4], b[5], b[6], b[7]))
	}
	if len(b) == 6 {
		return NormalizeMAC(fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", b[0], b[1], b[2], b[3], b[4], b[5]))
	}
	return ""
}

func parseLLDPCapabilities(val interface{}) []string {
	var b []byte
	switch v := val.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	}
	if len(b) == 0 {
		return nil
	}
	// LLDP SystemCapabilitiesMap bits (RFC 4836 / IEEE 802.1AB, MSB-first bit numbering):
	// bit 0: other, bit 1: repeater, bit 2: bridge, bit 3: wlanAccessPoint, bit 4: router, bit 5: telephone, bit 6: docsis, bit 7: stationOnly
	bits := b[0]
	var caps []string
	if bits&(1<<5) != 0 {
		caps = append(caps, "bridge")
	}
	if bits&(1<<4) != 0 {
		caps = append(caps, "wlan")
	}
	if bits&(1<<3) != 0 {
		caps = append(caps, "router")
	}
	if bits&(1<<0) != 0 {
		caps = append(caps, "station")
	}
	return caps
}

func isCiscoSysObjectID(sysOID string) bool {
	s := strings.TrimPrefix(strings.TrimSpace(sysOID), ".")
	return strings.HasPrefix(s, "1.3.6.1.4.1.9.") || s == "1.3.6.1.4.1.9"
}

func normalizeOID(oid string) string {
	if oid == "" {
		return ""
	}
	if !strings.HasPrefix(oid, ".") {
		return "." + oid
	}
	return oid
}

func trimOIDPrefix(oid, prefix string) string {
	n := normalizeOID(oid)
	p := normalizeOID(prefix)
	n = strings.TrimPrefix(n, p)
	return strings.TrimPrefix(n, ".")
}

func lastOIDInt(oid string) (int, bool) {
	idx := strings.LastIndex(oid, ".")
	if idx < 0 || idx+1 >= len(oid) {
		return 0, false
	}
	v, err := strconv.Atoi(oid[idx+1:])
	if err != nil {
		return 0, false
	}
	return v, true
}

func oidOctetsToMAC(parts []string) string {
	if len(parts) != 6 {
		return ""
	}
	hexParts := make([]string, 6)
	for i, s := range parts {
		v, err := strconv.Atoi(s)
		if err != nil || v < 0 || v > 255 {
			return ""
		}
		hexParts[i] = fmt.Sprintf("%02X", v)
	}
	return NormalizeMAC(strings.Join(hexParts, ":"))
}

func pduToString(val interface{}) string {
	switch v := val.(type) {
	case string:
		return strings.TrimSpace(v)
	case []byte:
		return strings.TrimSpace(string(v))
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", v))
	}
}

func pduToPortIDString(val interface{}) string {
	if b, ok := val.([]byte); ok && len(b) == 6 {
		// Check if bytes are non-printable (binary MAC address)
		printable := true
		for _, ch := range b {
			if ch < 0x20 || ch > 0x7e {
				printable = false
				break
			}
		}
		if !printable {
			return NormalizeMAC(hex.EncodeToString(b))
		}
	}
	return pduToString(val)
}

func pduToMAC(val interface{}) string {
	switch v := val.(type) {
	case []byte:
		if len(v) == 6 {
			return NormalizeMAC(fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", v[0], v[1], v[2], v[3], v[4], v[5]))
		}
		return NormalizeMAC(string(v))
	case string:
		if len(v) == 6 {
			b := []byte(v)
			return NormalizeMAC(fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", b[0], b[1], b[2], b[3], b[4], b[5]))
		}
		return NormalizeMAC(v)
	}
	return ""
}

func parseRawIPBytes(val interface{}) string {
	switch v := val.(type) {
	case []byte:
		if len(v) == 4 || len(v) == 16 {
			return net.IP(v).String()
		}
		s := strings.TrimSpace(string(v))
		if net.ParseIP(s) != nil {
			return s
		}
	case string:
		if len(v) == 4 {
			return net.IP([]byte(v)).String()
		}
		s := strings.TrimSpace(v)
		if net.ParseIP(s) != nil {
			return s
		}
	}
	return ""
}
