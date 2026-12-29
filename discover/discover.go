// Package discover : 自動発見
package discover

/* discover.go: 自動発見の処理
自動発見は、PINGを実行して、応答があるノードに関してSNMPの応答があるか確認する
*/

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/gosnmp/gosnmp"
	"github.com/signalsciences/ipv4"
	"github.com/twsnmp/twsnmpfk/backend"
	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/i18n"
	"github.com/twsnmp/twsnmpfk/ping"
	"github.com/twsnmp/twsnmpfk/topology"
)

// GRID : 自動発見時にノードを配置する間隔
const GRID = 90

var (
	statMu         sync.RWMutex
	Stat           DiscoverStat
	stopFlag       atomic.Bool
	discoverCancel context.CancelFunc
	X              int
	Y              int
)

type DiscoverStat struct {
	Running   bool   `json:"Running"`
	Mode      string `json:"Mode"`
	Phase     string `json:"Phase"`
	Total     uint32 `json:"Total"`
	Sent      uint32 `json:"Sent"`
	Found     uint32 `json:"Found"`
	Snmp      uint32 `json:"Snmp"`
	Web       uint32 `json:"Web"`
	Mail      uint32 `json:"Mail"`
	SSH       uint32 `json:"SSH"`
	File      uint32 `json:"File"`
	RDP       uint32 `json:"RDP"`
	LDAP      uint32 `json:"LDAP"`
	Wait      int    `json:"Wait"`
	Depth     int    `json:"Depth"`
	MaxDepth  int    `json:"MaxDepth"`
	MaxNodes  int    `json:"MaxNodes"`
	StartTime int64  `json:"StartTime"`
	Now       int64  `json:"Now"`
}

func updateStat(fn func(*DiscoverStat)) {
	statMu.Lock()
	fn(&Stat)
	statMu.Unlock()
}

// GetStat returns a thread-safe snapshot of the current discovery status.
func GetStat() DiscoverStat {
	statMu.RLock()
	s := Stat
	statMu.RUnlock()
	if s.Running {
		s.Now = time.Now().Unix()
	}
	return s
}

func isRunning() bool {
	statMu.RLock()
	r := Stat.Running
	statMu.RUnlock()
	return r
}

func setDiscoverCancel(cancel context.CancelFunc) {
	statMu.Lock()
	discoverCancel = cancel
	statMu.Unlock()
}

func isStopped() bool {
	return stopFlag.Load()
}

func setStopped(v bool) {
	stopFlag.Store(v)
}

type discoverInfoEnt struct {
	IP           string
	HostName     string
	SysName      string
	SysObjectID  string
	SysDescr     string
	MAC          string
	Vendor       string
	HTTPTitle    string
	HTTPServer   string
	HTTPBody     string
	IfMap        map[string]string
	ServerList   map[string]bool
	AltIPs       []string
	SerialNumber string
	LocalService *topology.LocalServiceInfo
	X            int
	Y            int
	SnmpConf     *datastore.SnmpConfEnt
}

// StopDiscover : 自動発見を停止する
func StopDiscover() {
	setStopped(true)
	statMu.Lock()
	cancel := discoverCancel
	statMu.Unlock()
	if cancel != nil {
		cancel()
	}
	st := time.Now()
	for isRunning() {
		time.Sleep(time.Millisecond * 100)
		if time.Since(st) > 3*time.Second {
			log.Println("StopDiscover timeout waiting for discover to stop")
			break
		}
	}
}

func StartDiscover() error {
	if isRunning() {
		return fmt.Errorf("discover already runnning")
	}
	return Discover()
}

func Discover() error {
	if datastore.DiscoverConf.Mode == "seed" {
		return discoverFromSeeds()
	}
	sip, err := ipv4.FromDots(datastore.DiscoverConf.StartIP)
	if err != nil {
		return fmt.Errorf("discover start ip err=%v", err)
	}
	eip, err := ipv4.FromDots(datastore.DiscoverConf.EndIP)
	if err != nil {
		return fmt.Errorf("discover end ip err=%v", err)
	}
	if sip > eip {
		return fmt.Errorf("discover start ip > end ip")
	}
	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "system",
		Level: "info",
		Event: fmt.Sprintf(i18n.Trans("Start discover %s - %s"), datastore.DiscoverConf.StartIP, datastore.DiscoverConf.EndIP),
	})
	setStopped(false)
	now := time.Now().Unix()
	updateStat(func(s *DiscoverStat) {
		*s = DiscoverStat{
			Running:   true,
			Mode:      "range",
			Phase:     "scanning",
			Total:     eip - sip + 1,
			StartTime: now,
			Now:       now,
		}
	})
	X = (1 + datastore.DiscoverConf.X/GRID) * GRID
	Y = (1 + datastore.DiscoverConf.Y/GRID) * GRID
	var mu sync.Mutex
	sem := make(chan bool, 16)
	portScanSem := make(chan bool, 2)
	pacer := time.NewTicker(time.Millisecond * 80)
	ctx, cancel := context.WithCancel(context.Background())
	setDiscoverCancel(cancel)
	go func() {
		defer pacer.Stop()
		defer cancel()
		var localServices map[string]*topology.LocalServiceInfo
		if datastore.DiscoverConf.UseActiveProbe && !isStopped() {
			updateStat(func(s *DiscoverStat) {
				s.Phase = "probing"
				s.Now = time.Now().Unix()
			})
			probeCtx, probeCancel := context.WithTimeout(ctx, 2*time.Second)
			localServices = topology.ProbeLocalServices(probeCtx, nil, 1500*time.Millisecond)
			probeCancel()
			updateStat(func(s *DiscoverStat) {
				s.Phase = "scanning"
				s.Now = time.Now().Unix()
			})
		}
		for ; sip <= eip && !isStopped(); sip++ {
			select {
			case <-ctx.Done():
			case <-pacer.C:
			}
			if isStopped() || ctx.Err() != nil {
				break
			}
			select {
			case sem <- true:
			case <-ctx.Done():
				break
			}
			if isStopped() || ctx.Err() != nil {
				<-sem
				break
			}
			updateStat(func(s *DiscoverStat) {
				s.Sent++
				s.Wait = len(sem)
				s.Now = time.Now().Unix()
			})
			go func(ip uint32) {
				defer func() {
					<-sem
					updateStat(func(s *DiscoverStat) {
						s.Wait = len(sem)
					})
				}()
				if isStopped() || ctx.Err() != nil {
					return
				}
				ipstr := ipv4.ToDots(ip)
				probeAndRegisterIP(ctx, ipstr, localServices, portScanSem, &mu)
			}(sip)
		}
		if len(sem) > 0 {
			updateStat(func(s *DiscoverStat) {
				s.Phase = "waiting"
				s.Wait = len(sem)
				s.Now = time.Now().Unix()
			})
		}
		for len(sem) > 0 {
			time.Sleep(time.Millisecond * 10)
			updateStat(func(s *DiscoverStat) {
				s.Now = time.Now().Unix()
				s.Wait = len(sem)
			})
		}
		updateStat(func(s *DiscoverStat) {
			s.Wait = 0
			s.Now = time.Now().Unix()
		})
		finalizeDiscovery(ctx, fmt.Sprintf("%s - %s", datastore.DiscoverConf.StartIP, datastore.DiscoverConf.EndIP))
	}()
	return nil
}

func discoverFromSeeds() error {
	var seeds []string
	for _, s := range strings.Split(datastore.DiscoverConf.SeedIPs, ",") {
		s = strings.TrimSpace(s)
		if s != "" && net.ParseIP(s) != nil {
			seeds = append(seeds, s)
		}
	}
	if len(seeds) == 0 && net.ParseIP(datastore.DiscoverConf.StartIP) != nil {
		seeds = append(seeds, datastore.DiscoverConf.StartIP)
	}
	if len(seeds) == 0 {
		return fmt.Errorf("discover seed ips are empty")
	}

	maxDepth := datastore.DiscoverConf.MaxDepth
	if maxDepth <= 0 {
		maxDepth = 3
	}
	maxNodes := datastore.DiscoverConf.MaxNodes
	if maxNodes <= 0 {
		maxNodes = 500
	}
	var allowedCIDRs []string
	for _, c := range strings.Split(datastore.DiscoverConf.AllowedCIDRs, ",") {
		c = strings.TrimSpace(c)
		if c != "" {
			allowedCIDRs = append(allowedCIDRs, c)
		}
	}
	if invalid := topology.FindInvalidCIDRs(allowedCIDRs); len(invalid) > 0 {
		msg := fmt.Sprintf("invalid AllowedCIDRs: %s", strings.Join(invalid, ", "))
		log.Printf("discover: %s", msg)
		datastore.AddEventLog(&datastore.EventLogEnt{
			Type:  "system",
			Level: "warn",
			Event: msg,
		})
	}

	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "system",
		Level: "info",
		Event: fmt.Sprintf(i18n.Trans("Start seed discover %s (depth=%d)"), strings.Join(seeds, ","), maxDepth),
	})

	setStopped(false)
	now := time.Now().Unix()
	updateStat(func(s *DiscoverStat) {
		*s = DiscoverStat{
			Running:   true,
			Mode:      "seed",
			Phase:     "scanning",
			Total:     uint32(len(seeds)),
			Wait:      len(seeds),
			MaxDepth:  maxDepth,
			MaxNodes:  maxNodes,
			StartTime: now,
			Now:       now,
		}
	})
	X = (1 + datastore.DiscoverConf.X/GRID) * GRID
	Y = (1 + datastore.DiscoverConf.Y/GRID) * GRID

	ctx, cancel := context.WithCancel(context.Background())
	setDiscoverCancel(cancel)

	go func() {
		defer cancel()
		var mu sync.Mutex
		portScanSem := make(chan bool, 2)
		var localServices map[string]*topology.LocalServiceInfo
		if datastore.DiscoverConf.UseActiveProbe && !isStopped() {
			updateStat(func(s *DiscoverStat) {
				s.Phase = "probing"
				s.Now = time.Now().Unix()
			})
			probeCtx, probeCancel := context.WithTimeout(ctx, 2*time.Second)
			localServices = topology.ProbeLocalServices(probeCtx, nil, 1500*time.Millisecond)
			probeCancel()
			updateStat(func(s *DiscoverStat) {
				s.Phase = "scanning"
				s.Now = time.Now().Unix()
			})
		}

		snmpCol := topology.NewSNMPCollector(topology.NewObservationCache(60 * time.Second))
		if datastore.DiscoverConf.Timeout > 0 {
			snmpCol.TimeoutSec = datastore.DiscoverConf.Timeout
		}
		if datastore.DiscoverConf.Retry >= 0 {
			snmpCol.Retry = datastore.DiscoverConf.Retry
		}
		topology.ExploreFromSeeds(ctx, topology.SeedConfig{
			SeedIPs:      seeds,
			MaxDepth:     maxDepth,
			MaxNodes:     maxNodes,
			AllowedCIDRs: allowedCIDRs,
			OnProgress: func(p topology.SeedProgress) {
				updateStat(func(s *DiscoverStat) {
					s.Wait = p.Queued
					s.Sent = uint32(p.Processed)
					s.Total = uint32(p.Processed + p.Queued)
					s.Depth = p.Depth
					s.Now = time.Now().Unix()
				})
			},
		}, func(pCtx context.Context, ip string, depth int) (*topology.DeviceObservation, []string, error) {
			if isStopped() || pCtx.Err() != nil {
				return nil, nil, fmt.Errorf("stopped")
			}
			dent, ok := probeAndRegisterIP(pCtx, ip, localServices, portScanSem, &mu)
			if !ok {
				log.Printf("seed discover ip=%s depth=%d unreachable (ping failed)", ip, depth)
				return nil, nil, fmt.Errorf("unreachable")
			}
			var target topology.TargetDevice
			hasSNMP := false
			if dent != nil && dent.SnmpConf != nil {
				target = topology.TargetDevice{
					IP:        ip,
					SnmpMode:  dent.SnmpConf.SnmpMode,
					Community: dent.SnmpConf.Community,
					User:      dent.SnmpConf.SnmpUser,
					Password:  dent.SnmpConf.SnmpPassword,
				}
				hasSNMP = true
			} else if existing := datastore.FindNodeFromIP(ip); existing != nil && existing.SnmpMode != "" && existing.SnmpMode != "none" {
				// Continue BFS traversal even when ReCheck=false skips re-probing an existing node.
				target = topology.TargetDevice{
					ID:        existing.ID,
					IP:        ip,
					SnmpMode:  existing.SnmpMode,
					SnmpPort:  existing.SnmpPort,
					Community: existing.Community,
					User:      existing.User,
					Password:  existing.Password,
				}
				hasSNMP = true
			}
			var obs *topology.DeviceObservation
			if hasSNMP {
				o, err := snmpCol.Collect(pCtx, target)
				if err != nil {
					log.Printf("seed discover snmp collect ip=%s depth=%d err=%v", ip, depth, err)
				} else if o != nil {
					obs = o
					log.Printf("seed discover ip=%s depth=%d sys=%s lldp=%d cdp=%d l3=%d arp=%d",
						ip, depth, o.SysName, len(o.LLDPNeighbors), len(o.CDPNeighbors), len(o.L3Neighbors), len(o.ARPNDPNeighbors))
				}
			} else {
				log.Printf("seed discover ip=%s depth=%d no snmp config", ip, depth)
			}
			return obs, nil, nil
		})

		updateStat(func(s *DiscoverStat) {
			s.Wait = 0
			s.Total = s.Sent
			s.Now = time.Now().Unix()
		})
		finalizeDiscovery(ctx, "seed:"+strings.Join(seeds, ","))
	}()
	return nil
}

func finalizeDiscovery(ctx context.Context, label string) {
	if !isStopped() && (ctx == nil || ctx.Err() == nil) {
		if datastore.DiscoverConf.AutoLine > datastore.AutoLineNone {
			updateStat(func(s *DiscoverStat) {
				s.Phase = "connecting"
				s.Now = time.Now().Unix()
			})
			if _, _, err := backend.AutoConnectLinesContext(ctx, datastore.DiscoverConf.AutoLine); err != nil {
				log.Printf("auto connect lines err=%v", err)
			}
		}
		if !isStopped() && (ctx == nil || ctx.Err() == nil) && datastore.DiscoverConf.AutoLayout > datastore.AutoLayoutNone {
			updateStat(func(s *DiscoverStat) {
				s.Phase = "layouting"
				s.Now = time.Now().Unix()
			})
			if _, err := backend.OptimizeLayout(datastore.DiscoverConf.AutoLayout); err != nil {
				log.Printf("auto layout err=%v", err)
			}
		}
	}
	setDiscoverCancel(nil)
	updateStat(func(s *DiscoverStat) {
		s.Phase = "done"
		s.Wait = 0
		s.Running = false
		s.Now = time.Now().Unix()
	})
	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "system",
		Level: "info",
		Event: fmt.Sprintf(i18n.Trans("End discover %s"), label),
	})
}

func probeAndRegisterIP(ctx context.Context, ipstr string, localServices map[string]*topology.LocalServiceInfo, portScanSem chan bool, mu *sync.Mutex) (*discoverInfoEnt, bool) {
	if ctx == nil {
		ctx = context.Background()
	}
	if isStopped() || ctx.Err() != nil {
		return nil, false
	}
	node := datastore.FindNodeFromIP(ipstr)
	if node != nil && !datastore.DiscoverConf.ReCheck {
		log.Printf("discover skip ip=%s", ipstr)
		return nil, true
	}
	r := ping.DoPing(ipstr, datastore.DiscoverConf.Timeout, datastore.DiscoverConf.Retry, 64, 0)
	if r.Stat != ping.PingOK {
		return nil, false
	}
	dent := discoverInfoEnt{
		IP:         ipstr,
		IfMap:      make(map[string]string),
		ServerList: make(map[string]bool),
	}
	if arp := datastore.GetArpEnt(ipstr); arp != nil {
		dent.MAC = arp.MAC
		dent.Vendor = arp.Vendor
		if dent.Vendor == "" && dent.MAC != "" {
			dent.Vendor = datastore.FindVendor(dent.MAC)
		}
	}
	if node != nil {
		if dent.MAC == "" && node.MAC != "" {
			dent.MAC = node.MAC
		}
		if (dent.Vendor == "" || dent.Vendor == "Unknown") && node.Vendor != "" {
			dent.Vendor = node.Vendor
		}
	}
	res := &net.Resolver{}
	lookupCtx, cancel := context.WithTimeout(ctx, time.Second*2)
	defer cancel()
	if names, err := res.LookupAddr(lookupCtx, ipstr); err == nil && len(names) > 0 {
		dent.HostName = names[0]
	}
	if localServices != nil {
		if ls, ok := localServices[ipstr]; ok && ls != nil {
			dent.LocalService = ls
			if dent.HostName == "" && ls.HostName != "" {
				dent.HostName = ls.HostName
			}
			if summary := topology.FormatLocalServiceSummary(ls); summary != "" {
				if dent.HTTPServer == "" {
					dent.HTTPServer = summary
				} else {
					dent.HTTPServer += " " + summary
				}
			}
		}
	}
	if isStopped() || ctx.Err() != nil {
		return nil, false
	}
	getSnmpInfo(ipstr, &dent)
	if datastore.DiscoverConf.PortScan && !isStopped() && ctx.Err() == nil {
		select {
		case portScanSem <- true:
			checkServer(ctx, &dent)
			<-portScanSem
		case <-ctx.Done():
			return nil, false
		}
	}

	mu.Lock()
	defer mu.Unlock()

	// Multi-homed chassis deduplication: check if this IP belongs to an already-discovered node
	// via ENTITY-MIB serial number or shared ipAddrTable / MAC identity.
	if node == nil {
		if existing := findExistingMultiHomedNode(&dent); existing != nil {
			node = existing
			addAltIPToNode(node, ipstr)
			for _, aip := range dent.AltIPs {
				addAltIPToNode(node, aip)
			}
			if dent.SerialNumber != "" && node.SerialNumber == "" {
				node.SerialNumber = dent.SerialNumber
			}
		}
	}

	dent.X = X
	dent.Y = Y
	if node == nil {
		X += GRID
		if X > GRID*10 {
			X = GRID
			Y += GRID
		}
	}
	if datastore.DiscoverConf.AddNetwork {
		if dent.ServerList["lldp"] || dent.ServerList["bridge"] {
			if datastore.FindNetworkByIP(ipstr) == nil {
				X = GRID
				Y += GRID
			}
		}
	}
	updateStat(func(s *DiscoverStat) {
		s.Found++
		if dent.SysName != "" {
			s.Snmp++
		}
		if dent.ServerList["http"] || dent.ServerList["https"] {
			s.Web++
		}
		if dent.ServerList["cifs"] || dent.ServerList["nfs"] {
			s.File++
		}
		if dent.ServerList["rdp"] || dent.ServerList["vnc"] {
			s.RDP++
		}
		if dent.ServerList["ldap"] || dent.ServerList["ldaps"] || dent.ServerList["kerberos"] {
			s.LDAP++
		}
		if dent.ServerList["smtp"] || dent.ServerList["imap"] || dent.ServerList["pop3"] {
			s.Mail++
		}
		if dent.ServerList["ssh"] {
			s.SSH++
		}
	})
	if node == nil {
		addFoundNode(&dent)
	} else {
		updateNode(node, &dent)
	}
	return &dent, true
}

func findExistingMultiHomedNode(dent *discoverInfoEnt) *datastore.NodeEnt {
	if dent == nil {
		return nil
	}
	if dent.SerialNumber != "" {
		if n := datastore.FindNodeFromSerial(dent.SerialNumber); n != nil {
			return n
		}
	}
	for _, aip := range dent.AltIPs {
		if aip != "" && aip != dent.IP {
			if n := datastore.FindNodeFromIP(aip); n != nil {
				return n
			}
		}
	}
	return nil
}

func addAltIPToNode(n *datastore.NodeEnt, ip string) {
	if n == nil || ip == "" || ip == n.IP {
		return
	}
	for _, existing := range n.AltIPs {
		if existing == ip {
			return
		}
	}
	n.AltIPs = append(n.AltIPs, ip)
}

func ClearStat() {
	if isRunning() {
		return
	}
	updateStat(func(s *DiscoverStat) {
		*s = DiscoverStat{}
	})
}

func trySnmp(t string, snmpConf *datastore.SnmpConfEnt, dent *discoverInfoEnt) bool {
	agent := &gosnmp.GoSNMP{
		Target:    t,
		Port:      161,
		Transport: "udp",
		Community: snmpConf.Community,
		Version:   gosnmp.Version2c,
		Timeout:   time.Duration(datastore.DiscoverConf.Timeout) * time.Second,
		Retries:   datastore.DiscoverConf.Retry,
		MaxOids:   gosnmp.MaxOids,
	}
	switch snmpConf.SnmpMode {
	case "v3auth":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthNoPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 snmpConf.SnmpUser,
			AuthenticationProtocol:   gosnmp.SHA,
			AuthenticationPassphrase: snmpConf.SnmpPassword,
		}
	case "v3authpriv":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 snmpConf.SnmpUser,
			AuthenticationProtocol:   gosnmp.SHA,
			AuthenticationPassphrase: snmpConf.SnmpPassword,
			PrivacyProtocol:          gosnmp.AES,
			PrivacyPassphrase:        snmpConf.SnmpPassword,
		}
	case "v3authprivex":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 snmpConf.SnmpUser,
			AuthenticationProtocol:   gosnmp.SHA256,
			AuthenticationPassphrase: snmpConf.SnmpPassword,
			PrivacyProtocol:          gosnmp.AES256,
			PrivacyPassphrase:        snmpConf.SnmpPassword,
		}
	case "v3sha256aes128":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 snmpConf.SnmpUser,
			AuthenticationProtocol:   gosnmp.SHA256,
			AuthenticationPassphrase: snmpConf.SnmpPassword,
			PrivacyProtocol:          gosnmp.AES,
			PrivacyPassphrase:        snmpConf.SnmpPassword,
		}
	case "v3sha512aes256":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 snmpConf.SnmpUser,
			AuthenticationProtocol:   gosnmp.SHA512,
			AuthenticationPassphrase: snmpConf.SnmpPassword,
			PrivacyProtocol:          gosnmp.AES256,
			PrivacyPassphrase:        snmpConf.SnmpPassword,
		}
	}
	err := agent.Connect()
	if err != nil {
		log.Printf("discover snmp connect err=%v", err)
		return false
	}
	defer agent.Conn.Close()
	oids := []string{
		datastore.MIBDB.NameToOID("sysName"),
		datastore.MIBDB.NameToOID("sysObjectID"),
		datastore.MIBDB.NameToOID("sysDescr"),
	}
	result, err := agent.GetNext(oids)
	if err != nil {
		return false
	}
	hasInfo := false
	for _, variable := range result.Variables {
		name := datastore.MIBDB.OIDToName(variable.Name)
		if name == "sysName.0" {
			dent.SysName = getMIBStringVal(variable.Value)
			hasInfo = true
		} else if name == "sysObjectID.0" {
			dent.SysObjectID = getMIBStringVal(variable.Value)
			hasInfo = true
		} else if name == "sysDescr.0" {
			dent.SysDescr = getMIBStringVal(variable.Value)
			hasInfo = true
		}
	}
	if !hasInfo {
		return false
	}
	dent.SnmpConf = snmpConf
	agent.Walk(datastore.MIBDB.NameToOID("ifType"), func(variable gosnmp.SnmpPDU) error {
		a := strings.Split(datastore.MIBDB.OIDToName(variable.Name), ".")
		if len(a) == 2 &&
			a[0] == "ifType" &&
			gosnmp.ToBigInt(variable.Value).Int64() == 6 {
			dent.IfMap[a[1]] = fmt.Sprintf("#%s", a[1])
		}
		return nil
	})
	agent.Walk(datastore.MIBDB.NameToOID("ifName"), func(variable gosnmp.SnmpPDU) error {
		a := strings.Split(datastore.MIBDB.OIDToName(variable.Name), ".")
		if len(a) == 2 {
			if _, ok := dent.IfMap[a[1]]; ok {
				dent.IfMap[a[1]] = datastore.GetMIBValueString(a[0], &variable, false)
			}
		}
		return nil
	})
	agent.Walk(datastore.MIBDB.NameToOID("lldpLocalSystemData"), func(variable gosnmp.SnmpPDU) error {
		dent.ServerList["lldp"] = true
		return fmt.Errorf("checkend")
	})
	if !dent.ServerList["lldp"] {
		agent.Walk(datastore.MIBDB.NameToOID("dot1dBaseBridgeAddress"), func(variable gosnmp.SnmpPDU) error {
			dent.ServerList["bridge"] = true
			return fmt.Errorf("checkend")
		})
	}
	// Collect secondary IPs (ipAdEntAddr) and ENTITY-MIB serial number for multi-homed deduplication
	ipCount := 0
	_ = agent.Walk(".1.3.6.1.2.1.4.20.1.1", func(variable gosnmp.SnmpPDU) error {
		ipCount++
		if ipCount > 32 {
			return fmt.Errorf("limit")
		}
		ip := strings.TrimSpace(getMIBStringVal(variable.Value))
		if parsed := net.ParseIP(ip); parsed != nil && !parsed.IsLoopback() && !parsed.IsUnspecified() && ip != dent.IP {
			dent.AltIPs = append(dent.AltIPs, ip)
		}
		return nil
	})
	snCount := 0
	_ = agent.Walk(".1.3.6.1.2.1.47.1.1.1.1.11", func(variable gosnmp.SnmpPDU) error {
		snCount++
		if snCount > 16 {
			return fmt.Errorf("limit")
		}
		sn := strings.TrimSpace(getMIBStringVal(variable.Value))
		if len(sn) >= 4 && !strings.EqualFold(sn, "none") && !strings.EqualFold(sn, "unknown") {
			dent.SerialNumber = strings.ToUpper(sn)
			return fmt.Errorf("found")
		}
		return nil
	})
	return true
}

func getSnmpInfo(t string, dent *discoverInfoEnt) {
	for _, sc := range datastore.GetDiscoverSnmpConfigs() {
		confCopy := sc
		if trySnmp(t, &confCopy, dent) {
			break
		}
	}
}

func addFoundNode(dent *discoverInfoEnt) {
	funcList := []string{}
	if (dent.Vendor == "" || dent.Vendor == "Unknown") && dent.MAC != "" {
		dent.Vendor = datastore.FindVendor(dent.MAC)
	}
	n := datastore.NodeEnt{
		Name:         dent.HostName,
		IP:           dent.IP,
		MAC:          dent.MAC,
		Vendor:       dent.Vendor,
		AltIPs:       dent.AltIPs,
		SerialNumber: dent.SerialNumber,
		Icon:         "desktop",
		X:            dent.X,
		Y:            dent.Y,
		Descr:        fmt.Sprintf(i18n.Trans("Found at %s"), time.Now().Format("2006/01/02")),
	}
	if n.Name == "" {
		if dent.SysName != "" {
			n.Name = dent.SysName
		} else {
			n.Name = dent.IP
		}
	}
	if dent.SysObjectID != "" {
		if dent.SnmpConf != nil {
			n.SnmpMode = dent.SnmpConf.SnmpMode
			n.User = dent.SnmpConf.SnmpUser
			n.Password = dent.SnmpConf.SnmpPassword
			n.Community = dent.SnmpConf.Community
		} else {
			n.SnmpMode = datastore.MapConf.SnmpMode
			n.User = datastore.MapConf.SnmpUser
			n.Password = datastore.MapConf.SnmpPassword
			n.Community = datastore.MapConf.Community
		}
		n.Icon = "hdd"
		funcList = append(funcList, "snmp")
	}
	var detectRes *datastore.DetectResult
	if datastore.DiscoverConf.AutoDetect {
		if dent.HTTPTitle == "" && dent.HTTPServer == "" && dent.HTTPBody == "" {
			dent.HTTPTitle, dent.HTTPServer, dent.HTTPBody = backend.FetchWebSignatures(dent.IP, "")
		}
		input := &datastore.DetectInput{
			IP:          dent.IP,
			Name:        dent.SysName,
			HostName:    dent.HostName,
			SysObjectID: dent.SysObjectID,
			SysDescr:    dent.SysDescr,
			HTTPTitle:   dent.HTTPTitle,
			HTTPServer:  dent.HTTPServer,
			HTTPBody:    dent.HTTPBody,
			Vendor:      dent.Vendor,
		}
		detectRes = datastore.DetectNode(input)
		if detectRes != nil && detectRes.Icon != "" && detectRes.RuleID != "unknown" {
			n.Icon = detectRes.Icon
			if detectRes.Name != "" {
				n.Descr += fmt.Sprintf(" [%s]", detectRes.Name)
			}
		}
	}
	if len(dent.ServerList) > 0 {
		for _, s := range []string{
			"http", "https", "pop3", "imap", "smtp", "ssh", "cifs", "nfs",
			"vnc", "rdp", "ldap", "ldaps", "kerberos", "lldp",
		} {
			if dent.ServerList[s] {
				funcList = append(funcList, s)
			}
		}
	}
	if dent.LocalService != nil && n.Icon == "desktop" {
		switch dent.LocalService.CategoryHint {
		case "printer":
			n.Icon = "printer"
		case "nas":
			n.Icon = "nas"
		case "media", "iot":
			n.Icon = "iot"
		}
	}
	if len(funcList) > 0 {
		n.Descr += " "
		n.Descr += i18n.Trans("Protocol:") + strings.Join(funcList, ",")
	}
	if err := datastore.AddNode(&n); err != nil {
		log.Printf("discover err=%v", err)
		return
	}
	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:     "discover",
		Level:    "info",
		NodeID:   n.ID,
		NodeName: n.Name,
		Event:    i18n.Trans("Add by discover"),
	})
	hasSnmp := dent.SysObjectID != ""
	isNetwork := hasSnmp && (dent.ServerList["lldp"] || dent.ServerList["bridge"] ||
		(detectRes != nil && (detectRes.Category == "switch" || detectRes.Icon == "switch")))
	if datastore.DiscoverConf.AddNetwork && isNetwork && datastore.FindNetworkByIP(n.IP) == nil {
		net := &datastore.NetworkEnt{
			Name:      n.Name,
			IP:        n.IP,
			X:         n.X + GRID,
			Y:         n.Y,
			SnmpMode:  n.SnmpMode,
			Community: n.Community,
			User:      n.User,
			Password:  n.Password,
			HPorts:    24,
			Ports:     []datastore.PortEnt{},
		}
		if dent.SnmpConf != nil {
			net.SnmpMode = dent.SnmpConf.SnmpMode
			net.Community = dent.SnmpConf.Community
			net.User = dent.SnmpConf.SnmpUser
			net.Password = dent.SnmpConf.SnmpPassword
		}
		datastore.AddNetwork(net)
	}
	if !datastore.DiscoverConf.AddPolling {
		return
	}
	addPolling(dent, &n, detectRes)
}

func updateNode(n *datastore.NodeEnt, dent *discoverInfoEnt) {
	if n.Name == n.IP {
		if dent.SysName != "" {
			n.Name = dent.SysName
		}
	}
	// Synchronize MAC
	if n.MAC == "" && dent.MAC != "" {
		n.MAC = dent.MAC
	} else if dent.MAC == "" && n.MAC != "" {
		dent.MAC = n.MAC
	}
	// Synchronize Vendor
	if dent.Vendor == "" || dent.Vendor == "Unknown" {
		if n.Vendor != "" && n.Vendor != "Unknown" {
			dent.Vendor = n.Vendor
		} else if dent.MAC != "" {
			dent.Vendor = datastore.FindVendor(dent.MAC)
		} else if arp := datastore.GetArpEnt(n.IP); arp != nil {
			if arp.Vendor != "" && arp.Vendor != "Unknown" {
				dent.Vendor = arp.Vendor
			} else if arp.MAC != "" {
				dent.Vendor = datastore.FindVendor(arp.MAC)
			}
		}
	}
	if n.Vendor == "" || n.Vendor == "Unknown" {
		n.Vendor = dent.Vendor
	}

	if dent.SysObjectID != "" {
		if dent.SnmpConf != nil {
			n.SnmpMode = dent.SnmpConf.SnmpMode
			n.User = dent.SnmpConf.SnmpUser
			n.Password = dent.SnmpConf.SnmpPassword
			n.Community = dent.SnmpConf.Community
			if n.Icon == "desktop" {
				n.Icon = "hdd"
				n.Descr += " / snmp対応"
			}
		} else if n.User == "" && n.Community == "" {
			n.SnmpMode = datastore.MapConf.SnmpMode
			n.User = datastore.MapConf.SnmpUser
			n.Password = datastore.MapConf.SnmpPassword
			n.Community = datastore.MapConf.Community
			if n.Icon == "desktop" {
				n.Icon = "hdd"
				n.Descr += " / snmp対応"
			}
		}
	}

	// If SNMP info was not captured in dent, try existing node's SNMP config
	if dent.SysObjectID == "" && n.SnmpMode != "" && n.SnmpMode != "none" {
		agent := backend.GetSNMPAgent(n)
		if agent != nil {
			if err := agent.Connect(); err == nil {
				defer agent.Conn.Close()
				oids := []string{
					datastore.MIBDB.NameToOID("sysObjectID"),
					datastore.MIBDB.NameToOID("sysDescr"),
					datastore.MIBDB.NameToOID("sysName"),
				}
				if res, err := agent.GetNext(oids); err == nil {
					for _, v := range res.Variables {
						name := datastore.MIBDB.OIDToName(v.Name)
						if strings.HasPrefix(name, "sysObjectID") {
							dent.SysObjectID = fmt.Sprintf("%v", v.Value)
						} else if strings.HasPrefix(name, "sysDescr") {
							switch val := v.Value.(type) {
							case string:
								dent.SysDescr = val
							case []byte:
								dent.SysDescr = string(val)
							}
						} else if strings.HasPrefix(name, "sysName") {
							dent.SysName = getMIBStringVal(v.Value)
						}
					}
				}
			}
		}
	}

	// If HTTP info was not captured in dent, try fetching web signatures
	if dent.HTTPTitle == "" && dent.HTTPServer == "" && dent.HTTPBody == "" {
		dent.HTTPTitle, dent.HTTPServer, dent.HTTPBody = backend.FetchWebSignatures(n.IP, n.URL)
	}

	var detectRes *datastore.DetectResult
	if datastore.DiscoverConf.AutoDetect {
		input := &datastore.DetectInput{
			IP:          dent.IP,
			Name:        n.Name,
			HostName:    dent.HostName,
			SysObjectID: dent.SysObjectID,
			SysDescr:    dent.SysDescr,
			HTTPTitle:   dent.HTTPTitle,
			HTTPServer:  dent.HTTPServer,
			HTTPBody:    dent.HTTPBody,
			Vendor:      dent.Vendor,
		}
		detectRes = datastore.DetectNode(input)
		if detectRes != nil && detectRes.Icon != "" && detectRes.RuleID != "unknown" {
			isAutoTagged := strings.Contains(n.Descr, "[") && strings.Contains(n.Descr, "]")
			if n.Icon == "desktop" || n.Icon == "hdd" || n.Icon == "" || datastore.DiscoverConf.ReCheck || isAutoTagged {
				n.Icon = detectRes.Icon
			}
			if detectRes.Name != "" {
				reTag := regexp.MustCompile(`\s*\[[^\]]+\]`)
				cleanDescr := strings.TrimSpace(reTag.ReplaceAllString(n.Descr, ""))
				if cleanDescr != "" {
					n.Descr = cleanDescr + fmt.Sprintf(" [%s]", detectRes.Name)
				} else {
					n.Descr = fmt.Sprintf("[%s]", detectRes.Name)
				}
			}
		}
	}
	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:     "discover",
		Level:    "info",
		NodeID:   n.ID,
		NodeName: n.Name,
		Event:    i18n.Trans("Update by discover"),
	})
	hasSnmp := dent.SysObjectID != ""
	isNetwork := hasSnmp && (dent.ServerList["lldp"] || dent.ServerList["bridge"] ||
		(detectRes != nil && (detectRes.Category == "switch" || detectRes.Icon == "switch")))
	if datastore.DiscoverConf.AddNetwork && isNetwork {
		net := datastore.FindNetworkByIP(n.IP)
		if net == nil {
			newNet := &datastore.NetworkEnt{
				Name:      n.Name,
				IP:        n.IP,
				X:         n.X + GRID,
				Y:         n.Y,
				SnmpMode:  n.SnmpMode,
				Community: n.Community,
				User:      n.User,
				Password:  n.Password,
				HPorts:    24,
				Ports:     []datastore.PortEnt{},
			}
			if dent.SnmpConf != nil {
				newNet.SnmpMode = dent.SnmpConf.SnmpMode
				newNet.Community = dent.SnmpConf.Community
				newNet.User = dent.SnmpConf.SnmpUser
				newNet.Password = dent.SnmpConf.SnmpPassword
			}
			datastore.AddNetwork(newNet)
		} else if dent.SnmpConf != nil && (len(net.Ports) < 1 || net.Error != "") {
			net.SnmpMode = dent.SnmpConf.SnmpMode
			net.Community = dent.SnmpConf.Community
			net.User = dent.SnmpConf.SnmpUser
			net.Password = dent.SnmpConf.SnmpPassword
			net.Error = ""
			_ = datastore.UpdateNetwork(net)
		}
	}
	if err := datastore.UpdateNode(n); err != nil {
		log.Printf("discover updateNode save err=%v", err)
	}
	if !datastore.DiscoverConf.AddPolling {
		return
	}
	addPolling(dent, n, detectRes)
}

func getStaggeredNextTime(pollInt int) int64 {
	if pollInt < 10 {
		pollInt = 10
	}
	offset := 5 + rand.Intn(pollInt-4)
	return time.Now().UnixNano() + int64(offset)*1e9
}

func addPolling(dent *discoverInfoEnt, n *datastore.NodeEnt, detectRes *datastore.DetectResult) {
	p := &datastore.PollingEnt{
		NodeID:   n.ID,
		Name:     "PING",
		Type:     "ping",
		Level:    "low",
		State:    "unknown",
		PollInt:  datastore.MapConf.PollInt,
		Timeout:  datastore.MapConf.Timeout,
		Retry:    datastore.MapConf.Retry,
		NextTime: getStaggeredNextTime(datastore.MapConf.PollInt),
	}
	if err := datastore.AddPollingWithDupCheck(p); err != nil {
		log.Printf("discover err=%v", err)
		return
	}
	for s := range dent.ServerList {
		name := ""
		ptype := ""
		params := ""
		mode := ""
		level := "off"
		switch s {
		case "http":
			name = "HTTP Server"
			ptype = "http"
			params = "http://" + n.IP
		case "https":
			name = "HTTPS Server"
			ptype = "http"
			mode = "https"
			params = "https://" + n.IP
		case "smtp":
			name = "SMTP Server"
			ptype = "tcp"
			params = "25"
			level = "low"
		case "pop3":
			name = "POP3 Server"
			ptype = "tcp"
			params = "110"
		case "imap":
			name = "IMAP Server"
			ptype = "tcp"
			params = "143"
			level = "low"
		case "ssh":
			name = "SSH Server"
			ptype = "tcp"
			params = "22"
		case "cifs":
			name = "CIFS Server"
			ptype = "tcp"
			params = "445"
		case "nfs":
			name = "NFS Server"
			ptype = "tcp"
			params = "2049"
		case "vnc":
			name = "VNC Server"
			ptype = "tcp"
			params = "5900"
		case "rdp":
			name = "RDP Server"
			ptype = "tcp"
			params = "3389"
		case "kerberos":
			name = "AD(kerberos) Server"
			ptype = "tcp"
			params = "88"
		case "ldap":
			name = "LDAP Server"
			ptype = "tcp"
			params = "389"
		case "ldaps":
			name = "LDAPS Server"
			ptype = "tcp"
			params = "636"
		default:
			continue
		}
		p = &datastore.PollingEnt{
			NodeID:   n.ID,
			Name:     name,
			Type:     ptype,
			Mode:     mode,
			Params:   params,
			Level:    level,
			State:    "unknown",
			PollInt:  datastore.MapConf.PollInt,
			Timeout:  datastore.MapConf.Timeout,
			Retry:    datastore.MapConf.Retry,
			NextTime: getStaggeredNextTime(datastore.MapConf.PollInt),
		}
		if err := datastore.AddPollingWithDupCheck(p); err != nil {
			log.Printf("discover err=%v", err)
			return
		}
	}
	if dent.SysObjectID == "" {
		return
	}
	p = &datastore.PollingEnt{
		NodeID:   n.ID,
		Name:     "sysUptime",
		Type:     "snmp",
		Mode:     "sysUpTime",
		Level:    "off",
		State:    "unknown",
		PollInt:  datastore.MapConf.PollInt,
		Timeout:  datastore.MapConf.Timeout,
		Retry:    datastore.MapConf.Retry,
		NextTime: getStaggeredNextTime(datastore.MapConf.PollInt),
	}
	if err := datastore.AddPollingWithDupCheck(p); err != nil {
		log.Printf("discover err=%v", err)
		return
	}
	for i, name := range dent.IfMap {
		p = &datastore.PollingEnt{
			NodeID:   n.ID,
			Type:     "snmp",
			Name:     fmt.Sprintf("%s(%s)", name, i),
			Mode:     "ifOperStatus",
			Params:   i,
			Level:    "off",
			State:    "unknown",
			PollInt:  datastore.MapConf.PollInt,
			Timeout:  datastore.MapConf.Timeout,
			Retry:    datastore.MapConf.Retry,
			NextTime: getStaggeredNextTime(datastore.MapConf.PollInt),
		}
		if err := datastore.AddPollingWithDupCheck(p); err != nil {
			log.Printf("discover err=%v", err)
			return
		}
	}
	if detectRes != nil && len(detectRes.SensorPollings) > 0 {
		agent := backend.GetSNMPAgent(n)
		if agent != nil {
			if err := agent.Connect(); err == nil {
				defer agent.Conn.Close()
				for _, sp := range detectRes.SensorPollings {
					if datastore.CheckSensorSupport(agent, sp.Params) {
						level := sp.Level
						if level == "" {
							level = "off"
						}
						mode := sp.Mode
						if mode == "" {
							mode = "get"
						}
						p := &datastore.PollingEnt{
							NodeID:   n.ID,
							Name:     sp.Name,
							Type:     sp.Type,
							Mode:     mode,
							Params:   sp.Params,
							Script:   sp.Script,
							Level:    level,
							State:    "unknown",
							PollInt:  datastore.MapConf.PollInt,
							Timeout:  datastore.MapConf.Timeout,
							Retry:    datastore.MapConf.Retry,
							NextTime: getStaggeredNextTime(datastore.MapConf.PollInt),
						}
						if err := datastore.AddPollingWithDupCheck(p); err != nil {
							log.Printf("discover add sensor polling err=%v", err)
						}
					}
				}
			}
		}
	}
}

// サーバーの確認
func checkServer(ctx context.Context, dent *discoverInfoEnt) {
	if ctx == nil {
		ctx = context.Background()
	}
	checkList := map[string]string{
		"http":     "80",
		"https":    "443",
		"pop3":     "110",
		"imap":     "143",
		"smtp":     "25",
		"ssh":      "22",
		"cifs":     "445",
		"nfs":      "2049",
		"vnc":      "5900",
		"rdp":      "3389",
		"ldap":     "389",
		"ldaps":    "636",
		"kerberos": "88",
	}
	for s, p := range checkList {
		if isStopped() || ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Millisecond * 100):
		}
		if doTCPConnect(ctx, dent.IP+":"+p) {
			dent.ServerList[s] = true
		}
	}
	if !isStopped() && ctx.Err() == nil && (dent.ServerList["http"] || dent.ServerList["https"]) {
		checkWebInfo(ctx, dent)
	}
}

func checkWebInfo(ctx context.Context, dent *discoverInfoEnt) {
	if ctx == nil {
		ctx = context.Background()
	}
	schemes := []string{}
	if dent.ServerList["http"] {
		schemes = append(schemes, "http")
	}
	if dent.ServerList["https"] {
		schemes = append(schemes, "https")
	}
	if len(schemes) == 0 {
		return
	}
	client := &http.Client{
		Timeout: time.Duration(datastore.DiscoverConf.Timeout) * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
	for _, scheme := range schemes {
		if isStopped() || ctx.Err() != nil {
			return
		}
		url := fmt.Sprintf("%s://%s", scheme, dent.IP)
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; TWSNMP-FK/1.0)")
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		rawBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		_ = resp.Body.Close()
		rawStr := string(rawBytes)
		dent.HTTPServer = resp.Header.Get("Server")
		if realm := resp.Header.Get("WWW-Authenticate"); realm != "" {
			if dent.HTTPServer != "" {
				dent.HTTPServer += " " + realm
			} else {
				dent.HTTPServer = realm
			}
		}
		if doc, err := goquery.NewDocumentFromReader(strings.NewReader(rawStr)); err == nil {
			dent.HTTPTitle = strings.TrimSpace(doc.Find("title").First().Text())
		}
		cleanText := strings.Join(strings.Fields(rawStr), " ")
		if len(cleanText) > 8192 {
			cleanText = cleanText[:8192]
		}
		dent.HTTPBody = cleanText
		if dent.HTTPTitle != "" || dent.HTTPServer != "" || dent.HTTPBody != "" {
			break
		}
	}
}

func doTCPConnect(ctx context.Context, dst string) bool {
	if ctx == nil {
		ctx = context.Background()
	}
	timeout := time.Duration(datastore.DiscoverConf.Timeout) * time.Second
	if timeout <= 0 || timeout > time.Second {
		timeout = time.Second
	}
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "tcp", dst)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func getMIBStringVal(i interface{}) string {
	switch v := i.(type) {
	case string:
		return v
	case []uint8:
		return string(v)
	case int, int64, uint, uint64:
		return fmt.Sprintf("%d", v)
	}
	return ""
}

