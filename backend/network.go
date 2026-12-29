package backend

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gosnmp/gosnmp"
	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/logger"
	"github.com/twsnmp/twsnmpfk/ping"
	"github.com/twsnmp/twsnmpfk/topology"
)

var checkNetworkCh = make(chan string, 32)

func networkBackend(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	log.Println("start network backend")
	checkNetworkMap := make(map[string]int64)
	now := time.Now().Unix()
	j := 0
	datastore.ForEachNetworks(func(n *datastore.NetworkEnt) bool {
		n.Error = ""
		if len(n.Ports) > 0 {
			checkNetworkMap[n.ID] = now + int64(j)
			j++
			for i := range n.Ports {
				n.Ports[i].State = "unknown"
			}
		}
		return true
	})
	timer := time.NewTicker(time.Second * 10)
	for {
		select {
		case <-ctx.Done():
			timer.Stop()
			log.Println("stop network backend")
			return
		case id := <-checkNetworkCh:
			delete(checkNetworkMap, id)
		case <-timer.C:
			now = time.Now().Unix()
			j = 0
			datastore.ForEachNetworks(func(n *datastore.NetworkEnt) bool {
				if n.Error != "" && len(n.Ports) < 1 {
					return true
				}
				if len(n.Ports) < 1 {
					log.Printf("get network port=%s", n.IP)
					go getNetworkPorts(n)
				} else if _, ok := checkNetworkMap[n.ID]; !ok {
					checkNetworkMap[n.ID] = now + int64(j)
					j++
				}
				return true
			})
			for id, t := range checkNetworkMap {
				n := datastore.GetNetwork(id)
				if n == nil {
					delete(checkNetworkMap, id)
					continue
				}
				if t < now {
					if n.Unmanaged {
						go checkUnmanagedNetworkPortState(n)
					} else {
						go checkNetworkPortState(n)
					}
					checkNetworkMap[id] = now + 60
				}
			}
		}
	}
}

func getNetworkPorts(n *datastore.NetworkEnt) {
	if n.SnmpMode != "none" {
		if getNetworkPortsFromSNMP(n) {
			return
		}
	}
	target := BuildTargetDeviceFromNetwork(n)
	if target.GNMIUser != "" && getNetworkPortsFromGNMI(n, target) {
		return
	}
	if target.SSHUser != "" && getNetworkPortsFromSSH(n, target) {
		return
	}
	if n.Error == "" {
		n.Error = "Invalid SNMP/gNMI/SSH config"
	}
}

func getNetworkPortsFromSNMP(n *datastore.NetworkEnt) bool {
	agent := getSNMPAgentForNetwork(n)
	if agent == nil {
		n.Error = "Invalid SNMP config"
		return false
	}
	err := agent.Connect()
	if err != nil {
		n.Error = fmt.Sprintf("SNMP access err=%s", err)
		return false
	}
	defer agent.Conn.Close()
	setName := n.Name == ""
	setDescr := n.Descr == ""
	portMap := make(map[string]string)
	x := 0
	y := 0
	// LLDP-MIBの対応をチェック
	err = agent.Walk(datastore.MIBDB.NameToOID("lldpLocalSystemData"), func(variable gosnmp.SnmpPDU) error {
		a := strings.SplitN(datastore.MIBDB.OIDToName(variable.Name), ".", 2)
		if len(a) != 2 {
			return nil
		}
		switch a[0] {
		case "lldpLocChassisId":
			n.SystemID = datastore.GetMIBValueString(a[0], &variable, false)
		case "lldpLocSysName":
			if setName {
				n.Name = datastore.GetMIBValueString(a[0], &variable, false)
			}
		case "lldpLocSysDesc":
			if setDescr {
				n.Descr = datastore.GetMIBValueString(a[0], &variable, false)
			}
		case "lldpLocSysCapEnabled":
			if setDescr {
				n.Descr += " " + datastore.GetMIBValueString(a[0], &variable, false)
			}
		case "lldpLocPortId":
			portMap[a[1]] = datastore.GetMIBValueString(a[0], &variable, false)
		case "lldpLocPortDesc":
			id, ok := portMap[a[1]]
			if !ok {
				id = a[1]
			}
			name := datastore.GetMIBValueString(a[0], &variable, false)
			if name == "" {
				name = id
			}
			n.Ports = append(n.Ports, datastore.PortEnt{
				Name:    name,
				ID:      id,
				Index:   a[1],
				X:       x,
				Y:       y,
				Polling: fmt.Sprintf("ifOperStatus.%s", a[1]),
			})
			x++
			if x > 24 {
				y++
				x = 0
			}
		}
		return nil
	})
	if err == nil && len(n.Ports) > 0 {
		n.LLDP = true
		n.Error = ""
		datastore.UpdateNetwork(n)
		log.Printf("found network %+v", n)
		return true
	}
	// LLDP-MIBの未対応の場合
	if setName || setDescr {
		if r, err := agent.Get([]string{
			datastore.MIBDB.NameToOID("sysName.0"),
			datastore.MIBDB.NameToOID("sysDescr.0"),
		}); err == nil {
			for _, variable := range r.Variables {
				a := strings.SplitN(datastore.MIBDB.OIDToName(variable.Name), ".", 2)
				if len(a) != 2 {
					continue
				}
				switch a[0] {
				case "sysName":
					if setName {
						n.Name = datastore.GetMIBValueString(a[0], &variable, false)
					}
				case "sysDescr":
					if setDescr {
						n.Descr = datastore.GetMIBValueString(a[0], &variable, false)
					}
				}
			}
		}
	}
	ifIndexs := []string{}
	lagIfIndex := make(map[string]bool)
	err = agent.Walk(datastore.MIBDB.NameToOID("ifType"), func(variable gosnmp.SnmpPDU) error {
		a := strings.SplitN(datastore.MIBDB.OIDToName(variable.Name), ".", 2)
		if len(a) != 2 {
			return nil
		}
		// Ethernet (6) or IEEE 802.3ad LAG (161)
		t := getMIBStringVal(variable.Value)
		if t == "6" || t == "161" {
			ifIndexs = append(ifIndexs, a[1])
			if t == "161" {
				lagIfIndex[a[1]] = true
			}
		}
		return nil
	})
	if err != nil {
		n.Error = fmt.Sprintf("SNMP walk err=%v", err)
		return false
	}
	for _, index := range ifIndexs {
		name := fmt.Sprintf("ifName.%s", index)
		oid := datastore.MIBDB.NameToOID(name)
		r, err := agent.Get([]string{oid})
		if err != nil {
			name = fmt.Sprintf("ifDescr.%s", index)
			oid = datastore.MIBDB.NameToOID(name)
			r, err = agent.Get([]string{oid})
			if err != nil {
				continue
			}
		}
		for _, variable := range r.Variables {
			if datastore.MIBDB.OIDToName(variable.Name) == name {
				pn := datastore.GetMIBValueString(name, &variable, false)
				if pn == "" {
					pn = "#" + index
				}
				n.Ports = append(n.Ports, datastore.PortEnt{
					Name:    pn,
					X:       x,
					Y:       y,
					ID:      index,
					Index:   index,
					Polling: fmt.Sprintf("ifOperStatus.%s", index),
					IsLAG:   lagIfIndex[index],
				})
				x++
				if x > 24 {
					y++
					x = 0
				}
			}
		}
	}
	if len(n.Ports) > 0 {
		n.Error = ""
		log.Printf("found network %+v", n)
		datastore.UpdateNetwork(n)
		return true
	}
	return false
}

func isPhysicalOrLAGInterface(name string) bool {
	ln := strings.ToLower(strings.TrimSpace(name))
	if ln == "" {
		return false
	}
	if strings.HasPrefix(ln, "vlan") || strings.HasPrefix(ln, "loopback") || strings.HasPrefix(ln, "lo") || strings.HasPrefix(ln, "null") {
		return false
	}
	return true
}

func populateNetworkPortsFromObservation(n *datastore.NetworkEnt, obs *topology.DeviceObservation, pollingPrefix string) bool {
	if obs == nil || len(obs.Interfaces) == 0 {
		return false
	}
	if n.Name == "" && obs.SysName != "" {
		n.Name = obs.SysName
	}
	if n.SystemID == "" && obs.ChassisID != "" {
		n.SystemID = obs.ChassisID
	}
	if len(obs.LLDPNeighbors) > 0 {
		n.LLDP = true
	}
	if len(obs.IPAddresses) > len(n.AltIPs) {
		n.AltIPs = obs.IPAddresses
	}
	if len(obs.MACAddresses) > len(n.AltMACs) {
		n.AltMACs = obs.MACAddresses
	}

	// Build LAG member map: parentIfIndex -> []memberPortName
	lagMembersByParent := make(map[int][]string)
	for _, ifc := range obs.Interfaces {
		if ifc.LAGParent > 0 {
			lagMembersByParent[ifc.LAGParent] = append(lagMembersByParent[ifc.LAGParent], ifc.Name)
		}
	}

	hPorts := n.HPorts
	if hPorts <= 0 {
		hPorts = 24
	}
	x, y := 0, 0
	var ports []datastore.PortEnt
	for _, ifc := range obs.Interfaces {
		if !isPhysicalOrLAGInterface(ifc.Name) {
			continue
		}
		state := "down"
		if ifc.OperUp {
			state = "up"
		}
		ports = append(ports, datastore.PortEnt{
			ID:         ifc.Name,
			Name:       ifc.Name,
			Index:      strconv.Itoa(ifc.IfIndex),
			Polling:    pollingPrefix + ifc.Name,
			X:          x,
			Y:          y,
			State:      state,
			IsLAG:      ifc.IsLAG,
			LAGMembers: lagMembersByParent[ifc.IfIndex],
			VLAN:       ifc.VLAN,
		})
		x++
		if x >= hPorts {
			x = 0
			y++
		}
	}
	if len(ports) == 0 {
		return false
	}
	n.Ports = ports
	n.Error = ""
	_ = datastore.UpdateNetwork(n)
	log.Printf("found network via %s ip=%s ports=%d", pollingPrefix, n.IP, len(ports))
	return true
}

func getNetworkPortsFromGNMI(n *datastore.NetworkEnt, target topology.TargetDevice) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	col := topology.NewGNMICollector(sharedTopologyCache)
	obs, err := col.Collect(ctx, target)
	if err != nil {
		n.Error = fmt.Sprintf("gNMI access err=%v", err)
		return false
	}
	return populateNetworkPortsFromObservation(n, obs, "gnmi:")
}

func getNetworkPortsFromSSH(n *datastore.NetworkEnt, target topology.TargetDevice) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pw := target.SSHPassword
	if pw == "" {
		pw = target.Password
	}
	node := &datastore.NodeEnt{
		ID:          target.ID,
		Name:        target.Name,
		IP:          target.IP,
		User:        target.User,
		SSHUser:     target.SSHUser,
		SSHPassword: pw,
		Password:    pw,
		PublicKey:   target.PublicKey,
	}
	res := ExecuteSSHCommand(ctx, node, "show interfaces status", 22, 10)
	if !res.OK {
		n.Error = fmt.Sprintf("SSH access err=%s", res.Error)
		return false
	}
	obs := &topology.DeviceObservation{
		TargetID:   "NET:" + n.ID,
		TargetIP:   n.IP,
		Source:     "ssh",
		LAGMembers: make(map[int]int),
	}
	topology.ParseCiscoInterfacesStatus(res.Output, obs)
	return populateNetworkPortsFromObservation(n, obs, "ssh:")
}

type FindNeighborNetworksAndLinesResp struct {
	Networks        []datastore.NetworkEnt           `json:"Networks"`
	Lines           []NeighborLineEnt                `json:"Lines"`
	VirtualSwitches []topology.VirtualSwitchProposal `json:"VirtualSwitches,omitempty"`
	DuplicateNodes  []topology.DuplicateNodeProposal `json:"DuplicateNodes,omitempty"`
	Diagnostics     []topology.CollectionDiagnostic  `json:"Diagnostics,omitempty"`
}

// FindNeighborNetworksAndLines 接続可能なLineと隣接する未登録のネットワークを検索する
func FindNeighborNetworksAndLines(n *datastore.NetworkEnt) FindNeighborNetworksAndLinesResp {
	return FindNeighborNetworksAndLinesWithProgress(n, nil)
}

// FindNeighborNetworksAndLinesWithProgress searches neighbor networks/lines while streaming progress events.
func FindNeighborNetworksAndLinesWithProgress(n *datastore.NetworkEnt, onProgress func(topology.CollectionProgressEvent)) FindNeighborNetworksAndLinesResp {
	res, err := FindTopologyForNetworkWithProgress(n, onProgress)
	if res != nil {
		return *res
	}
	if err != nil {
		return FindNeighborNetworksAndLinesResp{
			Networks: []datastore.NetworkEnt{},
			Lines:    []NeighborLineEnt{},
			Diagnostics: []topology.CollectionDiagnostic{
				{
					TargetName: n.Name,
					TargetIP:   n.IP,
					Protocol:   "engine",
					Status:     "error",
					Message:    err.Error(),
				},
			},
		}
	}
	return FindNeighborNetworksAndLinesResp{
		Networks: []datastore.NetworkEnt{},
		Lines:    []NeighborLineEnt{},
	}
}

func checkNetworkPortState(n *datastore.NetworkEnt) {
	if n.SnmpMode == "none" {
		checkNetworkPortStateByGNMIOrSSH(n)
		return
	}
	agent := getSNMPAgentForNetwork(n)
	if agent == nil {
		if checkNetworkPortStateByGNMIOrSSH(n) {
			return
		}
		n.Error = "Invalid SNMP config"
		return
	}
	err := agent.Connect()
	if err != nil {
		if checkNetworkPortStateByGNMIOrSSH(n) {
			return
		}
		n.Error = fmt.Sprintf("SNMP access err=%s", err)
		return
	}
	defer agent.Conn.Close()

	for i, p := range n.Ports {
		n.Ports[i].State = "unknown"
		a := strings.SplitN(p.Polling, ":", 2)
		c := "1"
		if len(a) == 2 {
			c = a[1]
		}
		r, err := agent.Get([]string{datastore.MIBDB.NameToOID(a[0])})
		if err != nil {
			n.Error = fmt.Sprintf("SNMP %s get err=%s", p.Polling, err)
			continue
		}
		for _, variable := range r.Variables {
			if datastore.MIBDB.OIDToName(variable.Name) == a[0] {
				if getMIBStringVal(variable.Value) == c {
					n.Ports[i].State = "up"
				} else {
					n.Ports[i].State = "down"
				}
			}
		}
	}
	if !n.ArpWatch {
		return
	}
	// ARP監視
	arpMap := make(map[string]string)
	err = agent.Walk(datastore.MIBDB.NameToOID("ipNetToMediaPhysAddress"), func(variable gosnmp.SnmpPDU) error {
		a := strings.SplitN(datastore.MIBDB.OIDToName(variable.Name), ".", 2)
		if len(a) != 2 {
			return nil
		}
		switch a[0] {
		case "ipNetToMediaPhysAddress":
			arpMap[a[1]] = datastore.GetMIBValueString(a[0], &variable, false)
		}
		return nil
	})
	if err != nil {
		// ipNetToMediaPhysAddress 未対応
		agent.Walk(datastore.MIBDB.NameToOID("atPhysAddress"), func(variable gosnmp.SnmpPDU) error {
			a := strings.SplitN(datastore.MIBDB.OIDToName(variable.Name), ".", 2)
			if len(a) != 2 {
				return nil
			}
			switch a[0] {
			case "atPhysAddress":
				arpMap[a[1]] = datastore.GetMIBValueString(a[0], &variable, false)
			}
			return nil
		})
	}
	for index, mac := range arpMap {
		a := strings.Split(index, ".")
		if len(a) < 1+4 {
			continue
		}
		ip := strings.Join(a[len(a)-4:], ".")
		logger.UpdateArpTable(ip, mac)
	}
}

func checkNetworkPortStateByGNMIOrSSH(n *datastore.NetworkEnt) bool {
	target := BuildTargetDeviceFromNetwork(n)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var obs *topology.DeviceObservation
	if target.GNMIUser != "" {
		col := topology.NewGNMICollector(nil) // bypass cache for fresh port state
		if o, err := col.Collect(ctx, target); err == nil && o != nil && len(o.Interfaces) > 0 {
			obs = o
		}
	}
	if obs == nil && target.SSHUser != "" {
		pw := target.SSHPassword
		if pw == "" {
			pw = target.Password
		}
		node := &datastore.NodeEnt{
			ID:          target.ID,
			Name:        target.Name,
			IP:          target.IP,
			User:        target.User,
			SSHUser:     target.SSHUser,
			SSHPassword: pw,
			Password:    pw,
			PublicKey:   target.PublicKey,
		}
		res := ExecuteSSHCommand(ctx, node, "show interfaces status", 22, 10)
		if res.OK {
			o := &topology.DeviceObservation{TargetIP: n.IP, Source: "ssh"}
			topology.ParseCiscoInterfacesStatus(res.Output, o)
			if len(o.Interfaces) > 0 {
				obs = o
			}
		}
	}
	if obs == nil {
		return false
	}
	stateByNorm := make(map[string]string, len(obs.Interfaces))
	for _, ifc := range obs.Interfaces {
		st := "down"
		if ifc.OperUp {
			st = "up"
		}
		stateByNorm[topology.NormalizePortName(ifc.Name)] = st
	}
	for i := range n.Ports {
		if st, ok := stateByNorm[topology.NormalizePortName(n.Ports[i].Name)]; ok {
			n.Ports[i].State = st
		} else if st, ok := stateByNorm[topology.NormalizePortName(n.Ports[i].ID)]; ok {
			n.Ports[i].State = st
		} else {
			n.Ports[i].State = "unknown"
		}
	}
	n.Error = ""
	return true
}

func getSNMPAgentForNetwork(n *datastore.NetworkEnt) *gosnmp.GoSNMP {
	if n.SnmpMode == "none" {
		return nil
	}
	if strings.HasPrefix(n.SnmpMode, "v3") {
		if n.User == "" {
			return nil
		}
	} else if n.Community == "" {
		return nil
	}
	port := uint16(n.SnmpPort)
	if port == 0 {
		port = 161
	}
	agent := &gosnmp.GoSNMP{
		Target:    n.IP,
		Port:      port,
		Transport: "udp",
		Community: n.Community,
		Version:   gosnmp.Version2c,
		Timeout:   time.Duration(datastore.MapConf.Timeout) * time.Second,
		Retries:   datastore.MapConf.Retry,
		MaxOids:   gosnmp.MaxOids,
	}
	switch n.SnmpMode {
	case "v3auth":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthNoPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 n.User,
			AuthenticationProtocol:   gosnmp.SHA,
			AuthenticationPassphrase: n.Password,
		}
	case "v3authpriv":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 n.User,
			AuthenticationProtocol:   gosnmp.SHA,
			AuthenticationPassphrase: n.Password,
			PrivacyProtocol:          gosnmp.AES,
			PrivacyPassphrase:        n.Password,
		}
	case "v3authprivex":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 n.User,
			AuthenticationProtocol:   gosnmp.SHA256,
			AuthenticationPassphrase: n.Password,
			PrivacyProtocol:          gosnmp.AES256,
			PrivacyPassphrase:        n.Password,
		}
	case "v3sha256aes128":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 n.User,
			AuthenticationProtocol:   gosnmp.SHA256,
			AuthenticationPassphrase: n.Password,
			PrivacyProtocol:          gosnmp.AES,
			PrivacyPassphrase:        n.Password,
		}
	case "v3sha512aes256":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 n.User,
			AuthenticationProtocol:   gosnmp.SHA512,
			AuthenticationPassphrase: n.Password,
			PrivacyProtocol:          gosnmp.AES256,
			PrivacyPassphrase:        n.Password,
		}
	}
	return agent
}

func CheckNetwork(id string) {
	n := datastore.GetNetwork(id)
	if n == nil {
		return
	}
	// Clear Error
	n.Error = ""
	select {
	case checkNetworkCh <- id:
	default:
	}
}

// CheckAllNetworks performs a re-check of all network nodes.
func CheckAllNetworks() {
	datastore.ForEachNetworks(func(n *datastore.NetworkEnt) bool {
		if n.Error != "" {
			n.Error = ""
			select {
			case checkNetworkCh <- n.ID:
			default:
			}
		}
		return true
	})
}

func checkUnmanagedNetworkPortState(n *datastore.NetworkEnt) {
	if n.IP != "" {
		r := ping.DoPing(n.IP, datastore.MapConf.Timeout, datastore.MapConf.Retry, 64, 64)
		if r.Stat != ping.PingOK {
			n.Error = "Ping No Responce"
			for i := range n.Ports {
				n.Ports[i].State = "down"
			}
			return
		}
	}
	for i := range n.Ports {
		n.Ports[i].State = "unknown"
	}
	id := "NET:" + n.ID
	datastore.ForEachLines(func(l *datastore.LineEnt) bool {
		if l.NodeID1 == id {
			for i := range n.Ports {
				if n.Ports[i].ID == l.PollingID1 {
					n.Ports[i].State = getPortState(l.NodeID2, l.PollingID2)
				}
			}
		} else if l.NodeID2 == id {
			for i := range n.Ports {
				if n.Ports[i].ID == l.PollingID2 {
					n.Ports[i].State = getPortState(l.NodeID1, l.PollingID1)
				}
			}
		}
		return true
	})
}

func getPortState(nodeID, pollingID string) string {
	st := "unknown"
	if strings.HasPrefix(nodeID, "NET:") {
		n := datastore.GetNetwork(nodeID)
		if n != nil {
			if n.Unmanaged {
				// UnmanagedのHUB同士は接続するだけでUP
				st = "up"
			} else {
				// 相手の状態を取得
				for _, p := range n.Ports {
					if p.ID == pollingID {
						st = p.State
						break
					}
				}
			}
		}
	} else {
		poll := datastore.GetPolling(pollingID)
		if poll != nil {
			st = poll.State
		}
	}
	return st
}

func getNetworkPortsBySNMP(id string) []*VPanelPortEnt {
	ports := []*VPanelPortEnt{}
	n := datastore.GetNetwork(id)
	agent := getSNMPAgentForNetwork(n)
	if agent == nil {
		return ports
	}
	err := agent.Connect()
	if err != nil {
		log.Printf("getNetworkPortsBySNMP err=%v", err)
		return ports
	}
	defer agent.Conn.Close()
	sysUpTime, err := getSysUpTime(agent)
	if err != nil {
		log.Printf("getPortsBySNMP err=%v", err)
		return ports
	}
	now := time.Now().UnixNano()
	ifMap := make(map[string]*VPanelPortEnt)
	_ = agent.Walk(datastore.MIBDB.NameToOID("ifTable"), func(variable gosnmp.SnmpPDU) error {
		a := strings.Split(datastore.MIBDB.OIDToName(variable.Name), ".")
		if len(a) != 2 {
			return nil
		}
		e, ok := ifMap[a[1]]
		if !ok {
			ifMap[a[1]] = new(VPanelPortEnt)
			e = ifMap[a[1]]
		}
		switch a[0] {
		case "ifDescr":
			e.Name = getMIBStringVal(variable.Value)
		case "ifType":
			e.Type = gosnmp.ToBigInt(variable.Value).Int64()
		case "ifSpeed":
			e.Speed = gosnmp.ToBigInt(variable.Value).Int64()
		case "ifIndex":
			e.Index = gosnmp.ToBigInt(variable.Value).Int64()
		case "ifPhysAddress":
			mac := getMIBStringVal(variable.Value)
			if len(mac) > 5 {
				e.MAC = fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", mac[0], mac[1], mac[2], mac[3], mac[4], mac[5])
			}
		case "ifLastChange":
			lt := gosnmp.ToBigInt(variable.Value).Uint64()
			e.LastChanged = now - int64((sysUpTime-lt)*10*1000*1000)
		case "ifAdminStatus":
			e.Admin = gosnmp.ToBigInt(variable.Value).Int64()
		case "ifOperStatus":
			e.Oper = gosnmp.ToBigInt(variable.Value).Int64()
		case "ifInOctets":
			e.InBytes = gosnmp.ToBigInt(variable.Value).Int64()
		case "ifInUcastPkts", "ifInNUcastPkts", "ifInUnknownProtos":
			e.InPacktes += gosnmp.ToBigInt(variable.Value).Int64()
		case "ifInErrors":
			e.InError = gosnmp.ToBigInt(variable.Value).Int64()
		case "ifOutOctets":
			e.OutBytes = gosnmp.ToBigInt(variable.Value).Int64()
		case "ifOutUcastPkts", "ifOutNUcastPkts":
			e.OutPacktes += gosnmp.ToBigInt(variable.Value).Int64()
		case "ifOutErrors":
			e.OutError = gosnmp.ToBigInt(variable.Value).Int64()
		}
		return nil
	})
	// ifXTableからも取得する
	ifXTable := false
	_ = agent.Walk(datastore.MIBDB.NameToOID("ifXTable"), func(variable gosnmp.SnmpPDU) error {
		a := strings.Split(datastore.MIBDB.OIDToName(variable.Name), ".")
		if len(a) != 2 {
			return nil
		}
		e, ok := ifMap[a[1]]
		if !ok {
			return nil
		}
		if !ifXTable {
			// Reset Counter
			for _, e := range ifMap {
				e.InBytes = 0
				e.InPacktes = 0
				e.OutBytes = 0
				e.OutPacktes = 0
			}
			ifXTable = true
		}
		switch a[0] {
		case "ifName":
			e.Name = getMIBStringVal(variable.Value)
		case "ifHighSpeed":
			e.Speed = gosnmp.ToBigInt(variable.Value).Int64() * 1000 * 1000
		case "ifHCInOctets":
			e.InBytes = gosnmp.ToBigInt(variable.Value).Int64()
		case "ifHCInMulticastPkts", "ifHCInBroadcastPkts", "ifHCInUcastPkts":
			e.InPacktes += gosnmp.ToBigInt(variable.Value).Int64()
		case "ifHCOutOctets":
			e.OutBytes = gosnmp.ToBigInt(variable.Value).Int64()
		case "ifHCOutUcastPkts", "ifHCOutMulticastPkts", "ifHCOutBroadcastPkts":
			e.OutPacktes += gosnmp.ToBigInt(variable.Value).Int64()
		case "ifOutErrors":
			e.OutError = gosnmp.ToBigInt(variable.Value).Int64()
		}
		return nil
	})
	for _, e := range ifMap {
		if e.Oper == 1 {
			e.State = "up"
		} else if e.Admin == 1 {
			e.State = "down"
		} else {
			e.State = "off"
		}
		ports = append(ports, e)
	}
	sort.Slice(ports, func(i, j int) bool {
		return ports[i].Index < ports[j].Index
	})
	return ports
}

type FDBTableEnt struct {
	VLanID  int
	Port    int
	IfIndex int
	Node    string
	MAC     string
	Vendor  string
}

func GetFDBTable(id string) []*FDBTableEnt {
	ret := []*FDBTableEnt{}
	n := datastore.GetNetwork(id)
	if n == nil {
		log.Printf("GetFDBTable network not found id=%s", id)
		return ret
	}
	agent := getSNMPAgentForNetwork(n)
	if agent == nil {
		log.Println("GetFDBTable agent is nil")
		return ret
	}
	err := agent.Connect()
	if err != nil {
		log.Printf("GetFDBTable err=%v", err)
		return ret
	}
	defer agent.Conn.Close()
	// ブリッジのポートからifIndexに変換するテーブルの作成
	portToIFIndexMap := make(map[int]int)
	_ = agent.Walk(datastore.MIBDB.NameToOID("dot1dBasePortIfIndex"), func(variable gosnmp.SnmpPDU) error {
		a := strings.SplitN(datastore.MIBDB.OIDToName(variable.Name), ".", 2)
		if len(a) != 2 {
			return nil
		}
		if idx, err := strconv.Atoi(a[1]); err == nil {
			portToIFIndexMap[idx] = int(gosnmp.ToBigInt(variable.Value).Int64())
		}
		return nil
	})
	return getEnhancedFDB(agent, portToIFIndexMap)
}

func indexToMacAddress(a []string) (string, error) {
	ret := []string{}
	for _, s := range a {
		if i, err := strconv.Atoi(s); err == nil {
			ret = append(ret, fmt.Sprintf("%02X", i))
		} else {
			return "", err
		}
	}
	return strings.Join(ret, ":"), nil
}
