package backend

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/i18n"
	"github.com/twsnmp/twsnmpfk/ping"
	"github.com/twsnmp/twsnmpfk/topology"
)

// TopologyRunOptions configures multi-protocol topology discovery and inference.
type TopologyRunOptions struct {
	UseGNMI        bool
	UseSSH         bool
	UseActiveProbe bool
	MaxConcurrency int
	Timeout        time.Duration
	OnProgress     func(topology.CollectionProgressEvent)
}

// DefaultTopologyRunOptions returns default options for multi-protocol topology collection.
// gNMI and SSH collectors are enabled automatically whenever a target device has
// gNMI (GNMIUser) or SSH (SSHUser) credentials configured.
func DefaultTopologyRunOptions() TopologyRunOptions {
	return TopologyRunOptions{
		UseGNMI:        true,
		UseSSH:         true,
		UseActiveProbe: datastore.DiscoverConf.UseActiveProbe,
		MaxConcurrency: 8,
		Timeout:        60 * time.Second,
	}
}

var sharedTopologyCache = topology.NewObservationCache(30 * time.Second)

// BuildTargetDeviceFromNetwork converts a datastore.NetworkEnt into a topology.TargetDevice.
func BuildTargetDeviceFromNetwork(n *datastore.NetworkEnt) topology.TargetDevice {
	t := topology.TargetDevice{
		ID:           n.ID,
		IsNetwork:    true,
		Name:         n.Name,
		IP:           n.IP,
		SystemID:     n.SystemID,
		SnmpMode:     n.SnmpMode,
		SnmpPort:     n.SnmpPort,
		Community:    n.Community,
		User:         n.User,
		Password:     n.Password,
		SSHUser:      n.SSHUser,
		SSHPassword:  n.SSHPassword,
		PublicKey:    n.PublicKey,
		GNMIPort:     n.GNMIPort,
		GNMIEncoding: n.GNMIEncoding,
		GNMIUser:     n.GNMIUser,
		GNMIPassword: n.GNMIPassword,
		Unmanaged:    n.Unmanaged,
		Ports:        n.Ports,
	}
	// Fallback: enrich missing gNMI / SSH credentials from matching NodeEnt sharing the same management IP
	if n.IP != "" {
		if nd := datastore.FindNodeFromIP(n.IP); nd != nil {
			if t.SSHUser == "" {
				t.SSHUser = nd.SSHUser
			}
			if t.SSHPassword == "" {
				if nd.SSHPassword != "" {
					t.SSHPassword = nd.SSHPassword
				} else if t.Password == "" {
					t.SSHPassword = nd.Password
				}
			}
			if t.PublicKey == "" {
				t.PublicKey = nd.PublicKey
			}
			if t.GNMIPort == "" {
				t.GNMIPort = nd.GNMIPort
			}
			if t.GNMIEncoding == "" {
				t.GNMIEncoding = nd.GNMIEncoding
			}
			if t.GNMIUser == "" {
				t.GNMIUser = nd.GNMIUser
			}
			if t.GNMIPassword == "" {
				t.GNMIPassword = nd.GNMIPassword
			}
			if t.Password == "" {
				t.Password = nd.Password
			}
			if t.User == "" {
				t.User = nd.User
			}
		}
	}
	return t
}

// BuildTargetDeviceFromNode converts a datastore.NodeEnt into a topology.TargetDevice.
func BuildTargetDeviceFromNode(n *datastore.NodeEnt) topology.TargetDevice {
	return topology.TargetDevice{
		ID:           n.ID,
		IsNetwork:    false,
		Name:         n.Name,
		IP:           n.IP,
		MAC:          n.MAC,
		SnmpMode:     n.SnmpMode,
		SnmpPort:     n.SnmpPort,
		Community:    n.Community,
		User:         n.User,
		Password:     n.Password,
		SSHUser:      n.SSHUser,
		SSHPassword:  n.SSHPassword,
		PublicKey:    n.PublicKey,
		GNMIPort:     n.GNMIPort,
		GNMIEncoding: n.GNMIEncoding,
		GNMIUser:     n.GNMIUser,
		GNMIPassword: n.GNMIPassword,
	}
}

func buildCollectors(opts TopologyRunOptions) []topology.Collector {
	cols := []topology.Collector{
		topology.NewSNMPCollector(sharedTopologyCache),
	}
	if opts.UseGNMI {
		cols = append(cols, topology.NewGNMICollector(sharedTopologyCache))
	}
	if opts.UseSSH {
		sshCol := topology.NewSSHCollector(func(ctx context.Context, target topology.TargetDevice, cmd string) (string, error) {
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
			res := ExecuteSSHCommand(ctx, node, cmd, 22, 10)
			if !res.OK {
				return "", fmt.Errorf("ssh exec failed: %s", res.Error)
			}
			return res.Output, nil
		}, sharedTopologyCache)
		cols = append(cols, sshCol)
	}
	return cols
}

func collectExistingMapState() ([]*datastore.NetworkEnt, []*datastore.NodeEnt, []topology.ExistingLineInfo) {
	var nets []*datastore.NetworkEnt
	datastore.ForEachNetworks(func(n *datastore.NetworkEnt) bool {
		nets = append(nets, n)
		return true
	})
	var nodes []*datastore.NodeEnt
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		nodes = append(nodes, n)
		return true
	})
	var existing []topology.ExistingLineInfo
	datastore.ForEachLines(func(l *datastore.LineEnt) bool {
		existing = append(existing, topology.ExistingLineInfo{
			ID:         l.ID,
			NodeID1:    l.NodeID1,
			PollingID1: l.PollingID1,
			NodeID2:    l.NodeID2,
			PollingID2: l.PollingID2,
			Auto:       l.Auto,
			Status:     l.Status,
		})
		return true
	})
	return nets, nodes, existing
}

// RunTopologyInference collects observations across all managed devices using SNMP/gNMI/SSH/Active
// collectors and executes the pure-Go GraphEngine to produce scored, conflict-free links.
func RunTopologyInference(ctx context.Context, opts TopologyRunOptions) (*topology.InferenceResult, error) {
	res, _, err := RunTopologyInferenceWithDiagnostics(ctx, opts)
	return res, err
}

// RunTopologyInferenceWithDiagnostics executes topology collection and inference while also returning
// per-protocol collection diagnostics.
func RunTopologyInferenceWithDiagnostics(ctx context.Context, opts TopologyRunOptions) (*topology.InferenceResult, []topology.CollectionDiagnostic, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if opts.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.Timeout)
		defer cancel()
	}

	nets, nodes, existingLines := collectExistingMapState()

	// Build target list: all managed Networks + SNMP/gNMI/SSH-capable Nodes not already covered by a Network IP
	netIPs := make(map[string]bool, len(nets))
	var targets []topology.TargetDevice
	for _, nw := range nets {
		if nw.Unmanaged || nw.IP == "" {
			continue
		}
		netIPs[nw.IP] = true
		targets = append(targets, BuildTargetDeviceFromNetwork(nw))
	}
	for _, nd := range nodes {
		if nd.IP == "" || netIPs[nd.IP] {
			continue
		}
		t := BuildTargetDeviceFromNode(nd)
		hasSNMP := t.SnmpMode != "none" && ((strings.HasPrefix(t.SnmpMode, "v3") && t.User != "") || (!strings.HasPrefix(t.SnmpMode, "v3") && t.Community != ""))
		hasGNMI := opts.UseGNMI && t.GNMIUser != ""
		hasSSH := opts.UseSSH && t.SSHUser != ""
		if hasSNMP || hasGNMI || hasSSH {
			targets = append(targets, t)
		}
	}

	collectors := buildCollectors(opts)
	observations, diagnostics := topology.CollectAllWithDiagnostics(ctx, targets, collectors, topology.RunnerConfig{
		MaxConcurrency: opts.MaxConcurrency,
		OnProgress:     opts.OnProgress,
	})

	if opts.OnProgress != nil {
		opts.OnProgress(topology.CollectionProgressEvent{
			Phase:    "infer",
			Protocol: "engine",
			Status:   "running",
			Message:  "Running topology inference...",
		})
	}

	engine := topology.NewGraphEngine(topology.DefaultInferenceOptions())
	result := engine.Infer(nets, nodes, existingLines, observations)

	// Optional Traceroute fallback for isolated nodes when active probing is enabled
	if opts.UseActiveProbe && ctx.Err() == nil {
		connected := make(map[string]bool)
		for _, el := range existingLines {
			if el.Status != "rejected" {
				connected[el.NodeID1] = true
				connected[el.NodeID2] = true
			}
		}
		for _, lk := range result.Links {
			connected[lk.EntityID1] = true
			connected[lk.EntityID2] = true
		}
		var isolated []topology.TargetDevice
		for _, nd := range nodes {
			if nd.IP != "" && !connected[nd.ID] && !netIPs[nd.IP] {
				isolated = append(isolated, BuildTargetDeviceFromNode(nd))
				if len(isolated) >= 32 { // bound active traceroute count
					break
				}
			}
		}
		if len(isolated) > 0 {
			var trObs []*topology.DeviceObservation
			if runtime.GOOS == "darwin" && ping.GetPingMode() == "udp" {
				// On macOS, unprivileged UDP ICMP sockets do not receive ICMP Time Exceeded,
				// so use the system traceroute binary (setuid) to capture intermediate L3 hops.
				trObs = collectDarwinTracerouteObservations(ctx, isolated, 8)
			} else {
				trObs = topology.CollectTracerouteObservations(ctx, isolated, 8, func(targetIP string, ttl int) (string, bool, bool) {
					r := ping.DoPing(targetIP, 1, 0, 64, ttl)
					if r.Stat == ping.PingOK {
						src := r.RecvSrc
						if src == "" {
							src = targetIP
						}
						return src, true, true
					}
					if r.RecvSrc != "" {
						return r.RecvSrc, false, true
					}
					return "", false, false
				})
			}
			if len(trObs) > 0 {
				observations = append(observations, trObs...)
				result = engine.Infer(nets, nodes, existingLines, observations)
			}
		}
	}

	// Safely write back non-destructive identity/role/LAG metadata into datastore entities
	persistEnrichedEntities(result)

	return result, diagnostics, nil
}

func collectDarwinTracerouteObservations(ctx context.Context, isolated []topology.TargetDevice, maxHops int) []*topology.DeviceObservation {
	var observations []*topology.DeviceObservation
	for _, tgt := range isolated {
		if ctx != nil && ctx.Err() != nil {
			break
		}
		if tgt.IP == "" || tgt.Unmanaged {
			continue
		}
		tCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		cmd := exec.CommandContext(tCtx, "/usr/sbin/traceroute", "-n", "-m", strconv.Itoa(maxHops), "-q", "1", "-w", "1", tgt.IP)
		out, _ := cmd.Output()
		cancel()
		hops := topology.ParseSystemTracerouteOutput(string(out))
		if len(hops) == 0 {
			continue
		}
		if hops[len(hops)-1] != tgt.IP {
			hops = append(hops, tgt.IP)
		}
		observations = append(observations, topology.BuildTracerouteObservationsFromHops(hops)...)
	}
	return observations
}

// persistEnrichedEntities updates AltIPs, AltMACs, SerialNumber, Role, IsSTPRoot, and LAG Ports
// without altering manual coordinates, names, or icons.
func persistEnrichedEntities(res *topology.InferenceResult) {
	if res == nil {
		return
	}
	for _, ent := range res.Entities {
		if ent == nil {
			continue
		}
		if ent.IsNetwork && ent.NetworkID != "" {
			nw := datastore.GetNetwork(ent.NetworkID)
			if nw == nil || nw.Unmanaged {
				continue
			}
			changed := false
			if len(ent.AltIPs) > len(nw.AltIPs) {
				nw.AltIPs = ent.AltIPs
				changed = true
			}
			if len(ent.MACs) > len(nw.AltMACs) {
				nw.AltMACs = ent.MACs
				changed = true
			}
			if len(ent.SerialNumbers) > 0 && nw.SerialNumber == "" {
				nw.SerialNumber = ent.SerialNumbers[0]
				changed = true
			}
			if ent.Role != "" && nw.Role != ent.Role {
				nw.Role = ent.Role
				changed = true
			}
			if ent.IsSTPRoot != nw.IsSTPRoot || (ent.STPRootID != "" && nw.STPRootID != ent.STPRootID) {
				nw.IsSTPRoot = ent.IsSTPRoot
				nw.STPRootID = ent.STPRootID
				changed = true
			}
			// Sync LAG metadata into Ports without disturbing existing port layout
			if len(ent.Ports) > 0 {
				portByID := make(map[string]int, len(nw.Ports))
				for i, p := range nw.Ports {
					portByID[p.ID] = i
				}
				for _, ep := range ent.Ports {
					if idx, ok := portByID[ep.ID]; ok {
						if ep.IsLAG && (!nw.Ports[idx].IsLAG || len(ep.LAGMembers) != len(nw.Ports[idx].LAGMembers)) {
							nw.Ports[idx].IsLAG = true
							nw.Ports[idx].LAGMembers = ep.LAGMembers
							changed = true
						}
					} else if ep.IsLAG {
						nw.Ports = append(nw.Ports, ep)
						portByID[ep.ID] = len(nw.Ports) - 1
						changed = true
					}
				}
			}
			if changed {
				_ = datastore.UpdateNetwork(nw)
			}
		} else if !ent.IsNetwork && ent.NodeID != "" {
			nd := datastore.GetNode(ent.NodeID)
			if nd == nil {
				continue
			}
			changed := false
			if len(ent.AltIPs) > len(nd.AltIPs) {
				nd.AltIPs = ent.AltIPs
				changed = true
			}
			if len(ent.MACs) > len(nd.AltMACs) {
				nd.AltMACs = ent.MACs
				changed = true
			}
			if len(ent.SerialNumbers) > 0 && nd.SerialNumber == "" {
				nd.SerialNumber = ent.SerialNumbers[0]
				changed = true
			}
			if ent.Role != "" && nd.Role == "" {
				nd.Role = ent.Role
				changed = true
			}
			if changed {
				_ = datastore.UpdateNode(nd)
			}
		}
	}
}

func inferredLinkToNeighborLine(lk topology.InferredLink) NeighborLineEnt {
	pid1 := lk.PortID1
	pid2 := lk.PortID2
	if !strings.HasPrefix(lk.EntityID1, "NET:") && pid1 == "" {
		if nd := datastore.GetNode(lk.EntityID1); nd != nil {
			pid1 = findBestPollingIDForNode(nd, "")
		}
	}
	if !strings.HasPrefix(lk.EntityID2, "NET:") && pid2 == "" {
		if nd := datastore.GetNode(lk.EntityID2); nd != nil {
			pid2 = findBestPollingIDForNode(nd, "")
		}
	}

	evNames := make([]string, 0, len(lk.Evidences))
	for _, ev := range lk.Evidences {
		evNames = append(evNames, ev.Protocol)
	}
	confLabel := "speculative"
	if lk.Status == "confirmed" {
		confLabel = "strict"
	}
	width := 2
	if lk.IsLAG {
		width = 4
	}
	return NeighborLineEnt{
		LineEnt: datastore.LineEnt{
			NodeID1:    lk.EntityID1,
			PollingID1: pid1,
			NodeID2:    lk.EntityID2,
			PollingID2: pid2,
			Width:      width,
			Info:       lk.Reason,
			Auto:       true,
			Status:     lk.Status,
			Score:      lk.Confidence,
			Layer:      lk.Layer,
			Evidences:  evNames,
		},
		Confidence: confLabel,
		Reason:     lk.Reason,
		IsLAG:      lk.IsLAG,
	}
}

// applyAutoConnectResult safely adds or upgrades inferred lines without modifying manual or rejected lines.
func applyAutoConnectResult(res *topology.InferenceResult, mode int) (int, int) {
	if res == nil || mode <= datastore.AutoLineNone {
		return 0, 0
	}
	strictCount := 0
	speculativeCount := 0

	upsertLine := func(nl NeighborLineEnt, isStrict bool) {
		isNetPair := strings.HasPrefix(nl.NodeID1, "NET:") && strings.HasPrefix(nl.NodeID2, "NET:")
		existing := datastore.FindLineByEndpoints(&nl.LineEnt, isNetPair)
		if existing == nil && isNetPair {
			existing = datastore.FindLineByEndpoints(&nl.LineEnt, false)
		}
		if existing != nil {
			// NEVER touch manually created lines or user-rejected lines
			if !existing.Auto || existing.Status == "rejected" {
				return
			}
			// Upgrade an auto pending line when stronger evidence is found
			if existing.Status == "pending" && nl.Status == "confirmed" {
				existing.Status = "confirmed"
				existing.Score = nl.LineEnt.Score
				existing.Info = nl.LineEnt.Info
				existing.Evidences = nl.LineEnt.Evidences
				existing.Layer = nl.LineEnt.Layer
				if existing.PollingID1 == "" && nl.PollingID1 != "" {
					existing.PollingID1 = nl.PollingID1
				}
				if existing.PollingID2 == "" && nl.PollingID2 != "" {
					existing.PollingID2 = nl.PollingID2
				}
				if nl.Width > existing.Width {
					existing.Width = nl.Width
				}
				if err := datastore.UpdateLine(existing); err == nil {
					strictCount++
				}
			}
			return
		}
		if err := datastore.AddLine(&nl.LineEnt); err == nil {
			if isStrict {
				strictCount++
			} else {
				speculativeCount++
			}
		}
	}

	// 1. Insert confirmed links (strict)
	for _, lk := range res.Links {
		if lk.Status == "confirmed" {
			upsertLine(inferredLinkToNeighborLine(lk), true)
		}
	}

	if mode != datastore.AutoLineSpeculative {
		return strictCount, speculativeCount
	}

	// 2. Insert inferred Virtual Unmanaged Switches for access ports with 3+ unattached downstream hosts
	virtualHandledNodes := make(map[string]bool)
	for _, vs := range res.VirtualSwitches {
		// Check if downstream hosts are still unattached
		var unattached []string
		for _, nid := range vs.DownstreamNodeIDs {
			hasConn := false
			datastore.ForEachLines(func(l *datastore.LineEnt) bool {
				if l.Status != "rejected" && (l.NodeID1 == nid || l.NodeID2 == nid) {
					hasConn = true
					return false
				}
				return true
			})
			if !hasConn {
				unattached = append(unattached, nid)
			}
		}
		if len(unattached) < 3 {
			continue
		}

		// Reuse existing unmanaged switch if already created for this port
		hub := datastore.FindNetwork(vs.SuggestedID, "")
		if hub == nil {
			parentNet := datastore.GetNetwork(vs.UplinkEntityID)
			hx, hy := 200, 420
			if parentNet != nil {
				hx = parentNet.X
				hy = parentNet.Y + parentNet.H + 100
			}
			portCount := len(unattached) + 1
			if portCount < 5 {
				portCount = 5
			}
			ports := make([]datastore.PortEnt, portCount)
			for i := 0; i < portCount; i++ {
				ports[i] = datastore.PortEnt{
					ID:    fmt.Sprintf("p%d", i+1),
					Name:  fmt.Sprintf("Port%d", i+1),
					Index: fmt.Sprintf("%d", i+1),
					X:     i % 8,
					Y:     i / 8,
				}
			}
			hub = &datastore.NetworkEnt{
				Name:      vs.Name,
				Descr:     fmt.Sprintf("Inferred unmanaged switch (%d MACs on %s)", vs.MACCount, vs.UplinkPortName),
				Unmanaged: true,
				SystemID:  vs.SuggestedID,
				Role:      "switch",
				X:         hx,
				Y:         hy,
				HPorts:    8,
				Ports:     ports,
			}
			if err := datastore.AddNetwork(hub); err != nil {
				log.Printf("add virtual unmanaged switch err=%v", err)
				continue
			}
		}

		// Connect uplink port to hub port 1
		if len(hub.Ports) > 0 {
			uplinkLine := NeighborLineEnt{
				LineEnt: datastore.LineEnt{
					NodeID1:    vs.UplinkEntityID,
					PollingID1: vs.UplinkPortID,
					NodeID2:    "NET:" + hub.ID,
					PollingID2: hub.Ports[0].ID,
					Width:      2,
					Info:       fmt.Sprintf("Unmanaged Hub (%d MACs)", vs.MACCount),
					Auto:       true,
					Status:     "pending",
					Score:      vs.Confidence,
					Layer:      "L2",
					Evidences:  []string{"FDB-UnmanagedHub"},
				},
				Confidence: "speculative",
			}
			upsertLine(uplinkLine, false)
		}

		// Connect downstream hosts to remaining hub ports
		for idx, nid := range unattached {
			portIdx := idx + 1
			if portIdx >= len(hub.Ports) {
				hub.Ports = append(hub.Ports, datastore.PortEnt{
					ID:    fmt.Sprintf("p%d", portIdx+1),
					Name:  fmt.Sprintf("Port%d", portIdx+1),
					Index: fmt.Sprintf("%d", portIdx+1),
					X:     portIdx % 8,
					Y:     portIdx / 8,
				})
				_ = datastore.UpdateNetwork(hub)
			}
			nodePid := ""
			if nd := datastore.GetNode(nid); nd != nil {
				nodePid = findBestPollingIDForNode(nd, "")
			}
			downLine := NeighborLineEnt{
				LineEnt: datastore.LineEnt{
					NodeID1:    "NET:" + hub.ID,
					PollingID1: hub.Ports[portIdx].ID,
					NodeID2:    nid,
					PollingID2: nodePid,
					Width:      2,
					Info:       "FDB-UnmanagedHub",
					Auto:       true,
					Status:     "pending",
					Score:      vs.Confidence,
					Layer:      "L2",
					Evidences:  []string{"FDB-UnmanagedHub"},
				},
				Confidence: "speculative",
			}
			upsertLine(downLine, false)
			virtualHandledNodes[nid] = true
		}
	}

	// 3. Insert remaining pending (speculative) links
	for _, lk := range res.Links {
		if lk.Status != "pending" {
			continue
		}
		if virtualHandledNodes[lk.EntityID1] || virtualHandledNodes[lk.EntityID2] {
			continue
		}
		upsertLine(inferredLinkToNeighborLine(lk), false)
	}

	// 4. Trigger AI / subnet heuristic inference for remaining unattached nodes
	aiLines, err := InferRemainingLinesWithAI()
	if err == nil {
		for _, l := range aiLines {
			l.LineEnt.Auto = true
			if l.LineEnt.Status == "" {
				l.LineEnt.Status = "pending"
			}
			if l.LineEnt.Score == 0 {
				l.LineEnt.Score = 35
			}
			if l.LineEnt.Layer == "" {
				l.LineEnt.Layer = "L2"
			}
			upsertLine(l, false)
		}
	}

	return strictCount, speculativeCount
}

// ApproveLine promotes a pending auto-discovered line to confirmed status.
func ApproveLine(lineID string) error {
	l := datastore.GetLine(lineID)
	if l == nil {
		return fmt.Errorf("line not found: %s", lineID)
	}
	l.Status = "confirmed"
	l.Auto = false // User approval turns it into a protected confirmed link
	if l.Score < 100 {
		l.Score = 100
	}
	if err := datastore.UpdateLine(l); err != nil {
		return err
	}
	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "user",
		Level: "info",
		Event: fmt.Sprintf(i18n.Trans("Approved inferred line %s"), l.ID),
	})
	return nil
}

// RejectLine marks an auto-discovered line as rejected so it is hidden and never re-suggested.
func RejectLine(lineID string) error {
	l := datastore.GetLine(lineID)
	if l == nil {
		return fmt.Errorf("line not found: %s", lineID)
	}
	if !l.Auto {
		// Manual lines are simply deleted when disconnected
		return datastore.DeleteLine(lineID)
	}
	l.Status = "rejected"
	if err := datastore.UpdateLine(l); err != nil {
		return err
	}
	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "user",
		Level: "info",
		Event: fmt.Sprintf(i18n.Trans("Rejected inferred line %s"), l.ID),
	})
	return nil
}
