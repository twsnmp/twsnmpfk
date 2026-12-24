package logger

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"runtime"
	"strings"
	"time"

	"github.com/twsnmp/twsnmpfk/cmd"
	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/i18n"
	"github.com/twsnmp/twsnmpfk/ping"
)

var arpTable = make(map[string]string)
var macToIPTable = make(map[string]string)
var localCheckAddrs []string

var ResetArpWatch = false

func resetArpTable() {
	arpTable = make(map[string]string)
	macToIPTable = make(map[string]string)
	localCheckAddrs = []string{}
}

func UpdateArpTable(ip, mac string) {
	updateArpTable(ip, mac)
}

func arpWatch(stopCh chan bool) {
	log.Println("start arp")
	setLocalSegment()
	SetReceiverStatus("arp", ReceiverStatus{
		Status: "running",
	})
	defer ClearReceiverStatus("arp")
	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "system",
		Level: "info",
		Event: i18n.Trans("Start ARP watch"),
	})
	datastore.ForEachArp(func(a *datastore.ArpEnt) bool {
		arpTable[a.IP] = a.MAC
		return true
	})
	lastArpWatchRange := ""
	checkArpTable()
	timer := time.NewTicker(time.Second * 300)
	pinger := time.NewTicker(time.Millisecond * 200)
	defer timer.Stop()
	defer pinger.Stop()
	for {
		select {
		case <-stopCh:
			log.Println("stop arp")
			datastore.AddEventLog(&datastore.EventLogEnt{
				Type:  "system",
				Level: "info",
				Event: i18n.Trans("Stop ARP watch"),
			})
			return
		case <-pinger.C:
			if ResetArpWatch {
				resetArpTable()
				checkArpTable()
				ResetArpWatch = false
			}
			if lastArpWatchRange != datastore.MapConf.ArpWatchRange {
				// 変更されたら更新する
				localCheckAddrs = []string{}
				lastArpWatchRange = datastore.MapConf.ArpWatchRange
				makeLoacalCheckAddrs()
			}
			if len(localCheckAddrs) > 0 {
				a := localCheckAddrs[0]
				localCheckAddrs[0] = ""
				localCheckAddrs = localCheckAddrs[1:]
				ping.SendPing(a, 64, 0)
			}
		case <-timer.C:
			checkArpTable()
			if len(localCheckAddrs) < 1 {
				makeLoacalCheckAddrs()
			} else {
				log.Printf("arp watch wait ip count=%d", len(localCheckAddrs))
			}
		}
	}
}

var localSegment = []*net.IPNet{}

func setLocalSegment() {
	localSegment = []*net.IPNet{}
	ifs, err := net.Interfaces()
	if err != nil {
		log.Printf("setLocalSegment err=%v", err)
		return
	}
	for _, i := range ifs {
		if (i.Flags&net.FlagLoopback) == net.FlagLoopback ||
			(i.Flags&net.FlagPointToPoint) == net.FlagPointToPoint ||
			len(i.HardwareAddr) != 6 {
			continue
		}
		addrs, err := i.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			cidr := a.String()
			_, ipnet, err := net.ParseCIDR(cidr)
			if err != nil {
				continue
			}
			localSegment = append(localSegment, ipnet)
			log.Printf("add local segment net=%v", ipnet)
		}
	}
}

func isOnLocalSegment(ip net.IP) bool {
	for _, n := range localSegment {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

var lastAddressUsage = make(map[string]float64)

func makeLoacalCheckAddrs() {
	ipMap := make(map[string]bool)
	for _, r := range strings.Split(datastore.MapConf.ArpWatchRange, ",") {
		a := strings.SplitN(r, "-", 2)
		var sIP uint32
		var eIP uint32
		if len(a) == 1 {
			// CIDR
			ip, ipnet, err := net.ParseCIDR(r)
			if err != nil {
				continue
			}
			ipv4 := ip.To4()
			if ipv4 == nil {
				continue
			}
			sIP = ip2int(ipv4)
			for eIP = sIP; ipnet.Contains(int2ip(eIP)); eIP++ {
			}
			eIP--
		} else {
			sIP = ip2int(net.ParseIP(a[0]))
			eIP = ip2int(net.ParseIP(a[1]))
		}
		if sIP >= eIP {
			continue
		}
		localIPCount := 0
		localHitCount := 0
		for nIP := sIP; nIP <= eIP; nIP++ {
			ip := int2ip(nIP)
			if !ip.IsGlobalUnicast() || ip.IsMulticast() || !isOnLocalSegment(ip) {
				continue
			}
			sa := ip.String()
			localIPCount++
			if e := datastore.GetArpEnt(sa); e != nil {
				// ARPテーブルに存在する
				localHitCount++
				ipMap[sa] = true
				continue
			}
			if _, ok := ipMap[sa]; ok {
				// 同じIPアドレスを追加しない。
				continue
			}
			ipMap[sa] = true
			localCheckAddrs = append(localCheckAddrs, sa)
		}
		lau := 0.0
		if localIPCount > 0 {
			lau = 100.0 * float64(localHitCount) / float64(localIPCount)
		} else {
			continue
		}
		if au, ok := lastAddressUsage[r]; ok && au == lau {
			continue
		}
		lastAddressUsage[r] = lau
		datastore.AddEventLog(&datastore.EventLogEnt{
			Type:  "arpwatch",
			Level: "info",
			Event: fmt.Sprintf(i18n.Trans("ARP Watch range %s usage:%d/%d %.2f%%"), r, localHitCount, localIPCount, lau),
		})
	}
}

func ip2int(ip net.IP) uint32 {
	if len(ip) == 16 {
		return binary.BigEndian.Uint32(ip[12:16])
	}
	return binary.BigEndian.Uint32(ip)
}

func int2ip(nIP uint32) net.IP {
	ip := make(net.IP, 4)
	binary.BigEndian.PutUint32(ip, nIP)
	return ip
}

func checkArpTable() {
	if runtime.GOOS == "windows" {
		checkArpTableWindows()
	} else {
		checkArpTableUnix()
	}
	checkNodeMAC()
}

func checkArpTableWindows() {
	out, err := cmd.GetCmd("arp", []string{"-a"}).Output()
	if err != nil {
		log.Printf("check arp table err=%v", err)
		return
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		updateArpTable(fields[0], fields[1])
	}
}

func checkArpTableUnix() {
	out, err := cmd.GetCmd("arp", []string{"-an"}).Output()
	if err != nil {
		log.Printf("check arp table err=%v", err)
		return
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		// strip brackets around IP
		ip := strings.Replace(fields[1], "(", "", -1)
		ip = strings.Replace(ip, ")", "", -1)
		updateArpTable(ip, fields[3])
	}
}

func updateArpTable(ip, mac string) {
	if !strings.Contains(ip, ".") || !strings.ContainsAny(mac, ":-") {
		return
	}
	mac = normMACAddr(mac)
	if strings.HasPrefix(mac, "FF") || strings.HasPrefix(mac, "01") {
		return
	}
	datastore.UpdateArpEnt(ip, mac)
	m, ok := arpTable[ip]
	if !ok {
		// New
		arpTable[ip] = mac
		logCh <- &datastore.LogEnt{
			Time: time.Now().UnixNano(),
			Type: "arplog",
			Log:  fmt.Sprintf("New,%s,%s", ip, mac),
		}
		log.Printf("New %s %s", ip, mac)
		return
	}
	if mac != m {
		// Change
		arpTable[ip] = mac
		logCh <- &datastore.LogEnt{
			Time: time.Now().UnixNano(),
			Type: "arplog",
			Log:  fmt.Sprintf("Change,%s,%s,%s", ip, mac, m),
		}
		log.Printf("Change %s %s -> %s", ip, m, mac)
		return
	}
	// No Change
	// Check MAC to IP Table
	ipot, ok := macToIPTable[mac]
	if !ok {
		macToIPTable[mac] = ip
	} else if ip != ipot {
		macToIPTable[mac] = ip
	}
}

func normMACAddr(m string) string {
	m = strings.Replace(m, "-", ":", -1)
	a := strings.Split(m, ":")
	r := ""
	for _, e := range a {
		if r != "" {
			r += ":"
		}
		if len(e) == 1 {
			r += "0"
		}
		r += e
	}
	return strings.ToUpper(r)
}

// ノードリストのMACアドレスをチェックする
func checkNodeMAC() {
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		if n.AddrMode == "host" {
			// ホスト名固定ノードはARP監視とは独立した fixHostWatch で定期解決する
			return true
		}
		CheckNodeAddr(n)
		return true
	})
}

// fixHostWatch : ARP監視の有効/無効に関わらず、ホスト名固定ノードの名前解決を定期実行する
func fixHostWatch(ctx context.Context) {
	checkFixHostNodes(ctx)
	timer := time.NewTicker(time.Second * 300)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			checkFixHostNodes(ctx)
		}
	}
}

// checkFixHostNodes : ホスト名固定ノードのIPアドレスを名前解決して更新する
func checkFixHostNodes(ctx context.Context) {
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		if ctx.Err() != nil {
			return false
		}
		if n.AddrMode == "host" {
			checkFixHostModeWithContext(ctx, n)
		}
		return true
	})
}

// CheckNodeAddr : 単一ノードに対してアドレスモードに応じたIP/MACアドレスの検索・補完処理を実行する
func CheckNodeAddr(n *datastore.NodeEnt) {
	if n == nil {
		return
	}
	if n.AddrMode == "mac" {
		checkFixMACMode(n)
		return
	}
	if n.AddrMode == "host" {
		checkFixHostMode(n)
		return
	}
	checkFixIPMode(n)
}

func checkFixIPMode(n *datastore.NodeEnt) {
	if n.IP == "" {
		return
	}
	if mac, ok := arpTable[n.IP]; ok {
		if n.MAC != mac {
			v := datastore.FindVendor(mac)
			if v != "" {
				n.Vendor = v
			}
			if n.MAC == "" {
				datastore.AddEventLog(&datastore.EventLogEnt{
					Type:     "arpwatch",
					Level:    "info",
					NodeID:   n.ID,
					NodeName: n.Name,
					Event:    fmt.Sprintf(i18n.Trans("Set MAC Address %s"), mac),
				})
			} else {
				datastore.AddEventLog(&datastore.EventLogEnt{
					Type:     "arpwatch",
					Level:    "warn",
					NodeID:   n.ID,
					NodeName: n.Name,
					Event:    fmt.Sprintf(i18n.Trans("Change MAC Address %s -> %s"), n.MAC, mac),
				})
			}
			n.MAC = mac
		}
	}
}

func checkFixMACMode(n *datastore.NodeEnt) {
	if n.MAC == "" {
		if mac, ok := arpTable[n.IP]; ok {
			v := datastore.FindVendor(mac)
			if v != "" {
				mac += fmt.Sprintf("(%s)", v)
			}
			n.MAC = mac
			datastore.AddEventLog(&datastore.EventLogEnt{
				Type:     "system",
				Level:    "warn",
				NodeID:   n.ID,
				NodeName: n.Name,
				Event:    fmt.Sprintf(i18n.Trans("Fixed MAC address node MAC is %s"), n.MAC),
			})
		}
		return
	}
	a := strings.Split(n.MAC, "(")
	if len(a) < 1 {
		return
	}
	key := strings.TrimSpace(a[0])
	if ip, ok := macToIPTable[key]; ok {
		if ip != n.IP {
			oldIP := n.IP
			n.IP = ip
			datastore.AddEventLog(&datastore.EventLogEnt{
				Type:     "system",
				Level:    "warn",
				NodeID:   n.ID,
				NodeName: n.Name,
				Event:    fmt.Sprintf(i18n.Trans("Fixed MAC address node '%s' Change IP address from '%s' to '%s'"), n.MAC, oldIP, ip),
			})
		}
	}
}

func checkFixHostMode(n *datastore.NodeEnt) {
	checkFixHostModeWithContext(context.Background(), n)
}

func checkFixHostModeWithContext(parentCtx context.Context, n *datastore.NodeEnt) {
	r := &net.Resolver{}
	ctx, cancel := context.WithTimeout(parentCtx, time.Second*3)
	defer cancel()
	ips, err := r.LookupHost(ctx, n.Name)
	if err != nil {
		log.Printf("check fixed host err=%v", err)
		return
	}
	hitIP := ""
	for _, ip := range ips {
		if n.IP == ip {
			return
		}
		if strings.Contains(ip, ":") || hitIP != "" {
			continue
		}
		nIP := net.ParseIP(ip)
		if nIP.IsGlobalUnicast() {
			hitIP = ip
		}
	}
	if hitIP == "" {
		log.Printf("check fixed host no ip address")
		return
	}
	oldIP := n.IP
	n.IP = hitIP
	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:     "system",
		Level:    "warn",
		NodeID:   n.ID,
		NodeName: n.Name,
		Event:    fmt.Sprintf(i18n.Trans("Fixed host name node '%s' Change IP from '%s' to '%s'"), n.Name, oldIP, hitIP),
	})
}
