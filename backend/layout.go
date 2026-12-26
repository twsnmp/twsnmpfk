package backend

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/i18n"
)

type layoutSnapshot struct {
	nodes    map[string][2]int
	networks map[string][2]int
}

var (
	lastLayoutSnap *layoutSnapshot
	layoutMutex    sync.Mutex
)

// HasUndoLayout checks if an undo snapshot is available
func HasUndoLayout() bool {
	layoutMutex.Lock()
	defer layoutMutex.Unlock()
	return lastLayoutSnap != nil
}

// UndoLayout restores the positions of nodes and networks to the state before the last auto layout
func UndoLayout() (int, error) {
	layoutMutex.Lock()
	defer layoutMutex.Unlock()

	if lastLayoutSnap == nil {
		return 0, fmt.Errorf("no undo history available")
	}

	snap := lastLayoutSnap
	lastLayoutSnap = nil

	count := 0
	var updatedNodes []*datastore.NodeEnt

	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		if pos, ok := snap.nodes[n.ID]; ok {
			if n.X != pos[0] || n.Y != pos[1] {
				n.X = pos[0]
				n.Y = pos[1]
				updatedNodes = append(updatedNodes, n)
				count++
			}
		}
		return true
	})

	if len(updatedNodes) > 0 {
		_ = datastore.SaveNodes(updatedNodes)
	}

	datastore.ForEachNetworks(func(net *datastore.NetworkEnt) bool {
		if pos, ok := snap.networks[net.ID]; ok {
			if net.X != pos[0] || net.Y != pos[1] {
				net.X = pos[0]
				net.Y = pos[1]
				_ = datastore.UpdateNetwork(net)
				count++
			}
		}
		return true
	})

	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "system",
		Level: "info",
		Event: fmt.Sprintf(i18n.Trans("Undo auto layout: restored %d items"), count),
	})

	return count, nil
}

// saveSnapshot saves current positions of all nodes and networks for undo
func saveSnapshot() {
	snap := &layoutSnapshot{
		nodes:    make(map[string][2]int),
		networks: make(map[string][2]int),
	}
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		snap.nodes[n.ID] = [2]int{n.X, n.Y}
		return true
	})
	datastore.ForEachNetworks(func(net *datastore.NetworkEnt) bool {
		snap.networks[net.ID] = [2]int{net.X, net.Y}
		return true
	})
	lastLayoutSnap = snap
}

// OptimizeLayout optimizes the positions of nodes and networks based on the specified mode
func OptimizeLayout(mode int) (int, error) {
	layoutMutex.Lock()
	defer layoutMutex.Unlock()

	if mode <= datastore.AutoLayoutNone {
		return 0, nil
	}

	saveSnapshot()

	switch mode {
	case datastore.AutoLayoutHierarchical:
		return layoutHierarchical()
	case datastore.AutoLayoutCluster:
		return layoutCluster()
	case datastore.AutoLayoutCategorized:
		return layoutCategorized()
	default:
		return 0, fmt.Errorf("unknown layout mode: %d", mode)
	}
}

type nodeLineConn struct {
	targetID     string
	portID       string // port/polling ID on the source side
	targetPortID string // port/polling ID on the target side
}

// Helper: build line connection graph
func getTopologyGraph() (map[string][]nodeLineConn, []*datastore.LineEnt) {
	conns := make(map[string][]nodeLineConn)
	var lines []*datastore.LineEnt

	datastore.ForEachLines(func(l *datastore.LineEnt) bool {
		lines = append(lines, l)
		conns[l.NodeID1] = append(conns[l.NodeID1], nodeLineConn{
			targetID:     l.NodeID2,
			portID:       l.PollingID1,
			targetPortID: l.PollingID2,
		})
		conns[l.NodeID2] = append(conns[l.NodeID2], nodeLineConn{
			targetID:     l.NodeID1,
			portID:       l.PollingID2,
			targetPortID: l.PollingID1,
		})
		return true
	})
	return conns, lines
}

func isGatewayOrRouter(n *datastore.NodeEnt) bool {
	icon := strings.ToLower(n.Icon)
	name := strings.ToLower(n.Name)
	if strings.Contains(icon, "router") || strings.Contains(name, "router") ||
		strings.Contains(name, "gateway") || strings.Contains(name, "vyos") ||
		strings.Contains(name, "rtx") || strings.Contains(name, "gw") {
		return true
	}
	parts := strings.Split(n.IP, ".")
	if len(parts) == 4 && (parts[3] == "1" || parts[3] == "254") {
		return true
	}
	return false
}

func isServer(n *datastore.NodeEnt) bool {
	icon := strings.ToLower(n.Icon)
	name := strings.ToLower(n.Name)
	descr := strings.ToLower(n.Descr)
	if strings.Contains(icon, "server") || strings.Contains(icon, "hdd") ||
		strings.Contains(icon, "database") || strings.Contains(icon, "nas") ||
		strings.Contains(icon, "cloud") {
		return true
	}
	if strings.Contains(name, "server") || strings.Contains(name, "nas") ||
		strings.Contains(descr, "protocol:http") || strings.Contains(descr, "protocol:dns") ||
		strings.Contains(descr, "protocol:ldap") || strings.Contains(descr, "protocol:imap") ||
		strings.Contains(descr, "protocol:smtp") || strings.Contains(descr, "protocol:ssh") {
		return true
	}
	return false
}

func isClient(n *datastore.NodeEnt) bool {
	icon := strings.ToLower(n.Icon)
	return strings.Contains(icon, "windows") || strings.Contains(icon, "mac") ||
		strings.Contains(icon, "linux") || strings.Contains(icon, "desktop") ||
		strings.Contains(icon, "laptop") || strings.Contains(icon, "pc")
}

// --------------------------------------------------------------------------------
// 1. 階層型レイアウト (Hierarchical / Tree)
// --------------------------------------------------------------------------------
func layoutHierarchical() (int, error) {
	nodeList := []*datastore.NodeEnt{}
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		nodeList = append(nodeList, n)
		return true
	})

	netList := []*datastore.NetworkEnt{}
	datastore.ForEachNetworks(func(net *datastore.NetworkEnt) bool {
		netList = append(netList, net)
		return true
	})

	conns, lines := getTopologyGraph()

	nodeMap := make(map[string]*datastore.NodeEnt, len(nodeList))
	for _, n := range nodeList {
		nodeMap[n.ID] = n
	}
	netMap := make(map[string]*datastore.NetworkEnt, len(netList))
	for _, net := range netList {
		netMap[net.ID] = net
	}

	placedNodes := make(map[string]bool)
	placedNets := make(map[string]bool)
	updatedNodes := make(map[string]*datastore.NodeEnt)

	// Identify Gateways / Routers for Layer 0 (placed Bottom-Up after lower layers)
	var gateways []*datastore.NodeEnt
	isGW := make(map[string]bool)
	for _, n := range nodeList {
		if isGatewayOrRouter(n) {
			gateways = append(gateways, n)
			isGW[n.ID] = true
		}
	}

	// Step 1: Order and position Networks (Switches) at Layer 1 (Y = 280)
	orderedNets := orderNetworks(netList, conns)
	const switchBaseY = 280
	const switchGapX = 80
	const switchMaxX = 2500

	netX := int(defaultMinX)
	netY := switchBaseY
	rowMaxH := 0
	maxNetBottomY := switchBaseY + defaultNetworkHeight

	for _, net := range orderedNets {
		w, h := networkDimensions(net)

		// Count unique non-gateway child nodes directly connected to this network
		childSet := make(map[string]bool)
		for _, c := range conns["NET:"+net.ID] {
			if !strings.HasPrefix(c.targetID, "NET:") && !isGW[c.targetID] && nodeMap[c.targetID] != nil {
				childSet[c.targetID] = true
			}
		}
		// Reserve enough horizontal span so child nodes can fan out under their ports
		spanW := w
		if len(childSet) > 0 {
			needed := len(childSet) * int(defaultNodeSpacing)
			if needed > spanW {
				spanW = needed
			}
		}

		if netX > int(defaultMinX) && netX+spanW > switchMaxX {
			netX = int(defaultMinX)
			netY += rowMaxH + 220
			rowMaxH = 0
		}

		// Center the switch box within its reserved span
		net.X = netX + (spanW-w)/2
		net.Y = netY
		_ = datastore.UpdateNetwork(net)
		placedNets[net.ID] = true

		if h > rowMaxH {
			rowMaxH = h
		}
		if net.Y+h > maxNetBottomY {
			maxNetBottomY = net.Y + h
		}
		netX += spanW + switchGapX
	}

	// Step 2: Position nodes directly connected to switches (Layer 2)
	// Includes multi-port nodes and lines with empty portID (handled by portOffset fallback)
	var directSwitchNodes []*datastore.NodeEnt
	directSet := make(map[string]bool)
	for _, net := range orderedNets {
		for _, c := range conns["NET:"+net.ID] {
			if strings.HasPrefix(c.targetID, "NET:") || isGW[c.targetID] || directSet[c.targetID] {
				continue
			}
			if n := nodeMap[c.targetID]; n != nil {
				directSet[n.ID] = true
				directSwitchNodes = append(directSwitchNodes, n)
			}
		}
	}

	layerY := maxNetBottomY + 100
	if len(directSwitchNodes) > 0 {
		layerY = placeRowWithCrossingMinimization(
			directSwitchNodes,
			layerY,
			defaultNodeSpacing,
			conns,
			lines,
			placedNodes,
			placedNets,
			nodeMap,
			netMap,
			updatedNodes,
		)
		layerY += 130
	}

	// Step 3: Place gateways in Layer 0 (Y = 100).
	// Gateways connected to switches/Layer 2 anchor directly above them;
	// gateways that only have unplaced downstream nodes (e.g. ntt.setup -> www.twise.co.jp)
	// are placed to the right of the switch fan-out so their vertical lines never cut across switches.
	if len(gateways) > 0 {
		var anchoredGWs []*datastore.NodeEnt
		var subtreeGWs []*datastore.NodeEnt
		var isolatedGWs []*datastore.NodeEnt

		for _, gw := range gateways {
			if _, ok := nodeIdealX(gw.ID, conns, placedNodes, placedNets, nodeMap, netMap); ok {
				anchoredGWs = append(anchoredGWs, gw)
			} else if len(conns[gw.ID]) > 0 {
				subtreeGWs = append(subtreeGWs, gw)
			} else {
				isolatedGWs = append(isolatedGWs, gw)
			}
		}

		if len(anchoredGWs) > 0 {
			placeRowWithCrossingMinimization(
				anchoredGWs,
				100,
				160.0,
				conns,
				lines,
				placedNodes,
				placedNets,
				nodeMap,
				netMap,
				updatedNodes,
			)
		}

		// Compute clear X to the right of all placed switches and Layer 2 nodes
		clearX := int(defaultMinX)
		for _, net := range orderedNets {
			w, _ := networkDimensions(net)
			if net.X+w+100 > clearX {
				clearX = net.X + w + 100
			}
		}
		for _, n := range directSwitchNodes {
			if n.X+int(defaultNodeSpacing) > clearX {
				clearX = n.X + int(defaultNodeSpacing)
			}
		}
		for _, gw := range anchoredGWs {
			if gw.X+160 > clearX {
				clearX = gw.X + 160
			}
		}

		sort.SliceStable(subtreeGWs, func(i, j int) bool {
			if subtreeGWs[i].Name != subtreeGWs[j].Name {
				return subtreeGWs[i].Name < subtreeGWs[j].Name
			}
			return subtreeGWs[i].ID < subtreeGWs[j].ID
		})
		for _, gw := range subtreeGWs {
			gw.X = clearX
			gw.Y = 100
			placedNodes[gw.ID] = true
			updatedNodes[gw.ID] = gw
			clearX += 160
		}

		sort.SliceStable(isolatedGWs, func(i, j int) bool {
			if isolatedGWs[i].Name != isolatedGWs[j].Name {
				return isolatedGWs[i].Name < isolatedGWs[j].Name
			}
			return isolatedGWs[i].ID < isolatedGWs[j].ID
		})
		isoX := int(defaultMinX)
		if len(anchoredGWs) > 0 || len(subtreeGWs) > 0 {
			isoX = clearX
		}
		for _, gw := range isolatedGWs {
			gw.X = isoX
			gw.Y = 100
			placedNodes[gw.ID] = true
			updatedNodes[gw.ID] = gw
			isoX += 160
		}
	}

	// BFS multi-hop connected nodes (Layer 3+)
	for {
		var nextLayer []*datastore.NodeEnt
		for _, n := range nodeList {
			if placedNodes[n.ID] {
				continue
			}
			for _, c := range conns[n.ID] {
				if !strings.HasPrefix(c.targetID, "NET:") && placedNodes[c.targetID] {
					nextLayer = append(nextLayer, n)
					break
				}
			}
		}
		if len(nextLayer) == 0 {
			break
		}
		layerY = placeRowWithCrossingMinimization(
			nextLayer,
			layerY,
			defaultNodeSpacing,
			conns,
			lines,
			placedNodes,
			placedNets,
			nodeMap,
			netMap,
			updatedNodes,
		)
		layerY += 120
	}

	// Any remaining connected nodes (disconnected connected-components not touching switches/gateways)
	var remainingConnected []*datastore.NodeEnt
	var unconnected []*datastore.NodeEnt

	for _, n := range nodeList {
		if placedNodes[n.ID] {
			continue
		}
		if len(conns[n.ID]) > 0 {
			remainingConnected = append(remainingConnected, n)
		} else {
			unconnected = append(unconnected, n)
		}
	}

	if len(remainingConnected) > 0 {
		layerY = placeRowWithCrossingMinimization(
			remainingConnected,
			layerY,
			defaultNodeSpacing,
			conns,
			lines,
			placedNodes,
			placedNets,
			nodeMap,
			netMap,
			updatedNodes,
		)
		layerY += 120
	}

	// Bottom-Up refinement for Gateways (Layer 0) now that all children are placed
	if len(gateways) > 0 {
		for _, gw := range gateways {
			delete(placedNodes, gw.ID)
		}
		placeRowWithCrossingMinimization(
			gateways,
			100,
			160.0,
			conns,
			lines,
			placedNodes,
			placedNets,
			nodeMap,
			netMap,
			updatedNodes,
		)
	}

	// Step 4: Position unconnected (isolated) nodes neatly in an inventory grid at the bottom
	if len(unconnected) > 0 {
		sort.SliceStable(unconnected, func(i, j int) bool {
			if unconnected[i].Name != unconnected[j].Name {
				return unconnected[i].Name < unconnected[j].Name
			}
			return unconnected[i].ID < unconnected[j].ID
		})
		uncX := int(defaultMinX)
		uncY := layerY + 40
		for _, n := range unconnected {
			n.X = uncX
			n.Y = uncY
			placedNodes[n.ID] = true
			updatedNodes[n.ID] = n
			uncX += 120
			if uncX > int(defaultMaxRowX) {
				uncX = int(defaultMinX)
				uncY += 100
			}
		}
	}

	var saveList []*datastore.NodeEnt
	for _, n := range updatedNodes {
		saveList = append(saveList, n)
	}
	if len(saveList) > 0 {
		_ = datastore.SaveNodes(saveList)
	}

	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "system",
		Level: "info",
		Event: fmt.Sprintf(i18n.Trans("Optimized map layout: Hierarchical (%d nodes, %d networks)"), len(saveList), len(netList)),
	})

	return len(saveList) + len(netList), nil
}

// --------------------------------------------------------------------------------
// 2. クラスタ型レイアウト (Cluster / Hub & Spoke)
// --------------------------------------------------------------------------------
func layoutCluster() (int, error) {
	nodeList := []*datastore.NodeEnt{}
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		nodeList = append(nodeList, n)
		return true
	})

	netList := []*datastore.NetworkEnt{}
	datastore.ForEachNetworks(func(net *datastore.NetworkEnt) bool {
		netList = append(netList, net)
		return true
	})

	conns, _ := getTopologyGraph()

	nodeMap := make(map[string]*datastore.NodeEnt, len(nodeList))
	for _, n := range nodeList {
		nodeMap[n.ID] = n
	}

	placedNodes := make(map[string]bool)
	updatedNodes := make(map[string]*datastore.NodeEnt)

	// Step 1: Arrange Networks (Switches) as cluster centers, ordered by inter-network links
	orderedNets := orderNetworks(netList, conns)

	clusterX := 200.0
	clusterCenterY := 450.0
	rowMaxRadius := 250.0
	maxBottomY := clusterCenterY + 250.0

	for _, net := range orderedNets {
		w, h := networkDimensions(net)

		// Collect unique nodes connected to this network with their average port offset
		type clusterChild struct {
			node  *datastore.NodeEnt
			avgDX float64
			avgDY float64
			count int
		}
		childMap := make(map[string]*clusterChild)
		netIDKey := "NET:" + net.ID
		for _, conn := range conns[netIDKey] {
			if strings.HasPrefix(conn.targetID, "NET:") {
				continue
			}
			n := nodeMap[conn.targetID]
			if n == nil || placedNodes[n.ID] {
				continue
			}
			dx, dy := portOffset(net, conn.portID)
			ch, exists := childMap[n.ID]
			if !exists {
				ch = &clusterChild{node: n}
				childMap[n.ID] = ch
			}
			ch.avgDX += dx
			ch.avgDY += dy
			ch.count++
		}

		children := make([]*clusterChild, 0, len(childMap))
		for _, ch := range childMap {
			ch.avgDX /= float64(ch.count)
			ch.avgDY /= float64(ch.count)
			placedNodes[ch.node.ID] = true
			children = append(children, ch)
		}

		nodeCount := len(children)
		radius := math.Max(float64(w)/2.0+150.0, float64(nodeCount)*34.0)
		if radius < 200.0 {
			radius = 200.0
		}

		if clusterX > 200.0 && clusterX+radius*2 > 2600.0 {
			clusterX = 200.0
			clusterCenterY += rowMaxRadius*2 + 220.0
			rowMaxRadius = 250.0
		}

		centerX := clusterX + radius
		net.X = int(math.Round(centerX - float64(w)/2.0))
		net.Y = int(math.Round(clusterCenterY - float64(h)/2.0))
		_ = datastore.UpdateNetwork(net)

		if nodeCount > 0 {
			// Check if ports span multiple rows
			minPortY, maxPortY := math.MaxFloat64, -math.MaxFloat64
			for _, ch := range children {
				if ch.avgDY < minPortY {
					minPortY = ch.avgDY
				}
				if ch.avgDY > maxPortY {
					maxPortY = ch.avgDY
				}
			}
			multiRow := (maxPortY - minPortY) > 20.0
			midPortY := (minPortY + maxPortY) / 2.0

			sortByPortX := func(list []*clusterChild) {
				sort.SliceStable(list, func(i, j int) bool {
					if math.Abs(list[i].avgDX-list[j].avgDX) > 1e-6 {
						return list[i].avgDX < list[j].avgDX
					}
					return list[i].node.ID < list[j].node.ID
				})
			}

			placeArc := func(list []*clusterChild, startAngle, endAngle float64) {
				if len(list) == 0 {
					return
				}
				if len(list) == 1 {
					angle := (startAngle + endAngle) / 2.0
					list[0].node.X = int(math.Round(centerX + radius*math.Cos(angle)))
					list[0].node.Y = int(math.Round(clusterCenterY + radius*math.Sin(angle)))
					updatedNodes[list[0].node.ID] = list[0].node
					return
				}
				step := (endAngle - startAngle) / float64(len(list)-1)
				for i, ch := range list {
					angle := startAngle + float64(i)*step
					ch.node.X = int(math.Round(centerX + radius*math.Cos(angle)))
					ch.node.Y = int(math.Round(clusterCenterY + radius*math.Sin(angle)))
					updatedNodes[ch.node.ID] = ch.node
				}
			}

			if !multiRow && nodeCount <= 8 {
				// Place all nodes along the lower semicircle left-to-right matching port X order
				sortByPortX(children)
				placeArc(children, math.Pi*0.85, math.Pi*0.15)
			} else if multiRow {
				// Upper-row ports fan out above, lower-row ports fan out below, each left-to-right
				var upper, lower []*clusterChild
				for _, ch := range children {
					if ch.avgDY <= midPortY {
						upper = append(upper, ch)
					} else {
						lower = append(lower, ch)
					}
				}
				sortByPortX(upper)
				sortByPortX(lower)
				placeArc(upper, -math.Pi*0.85, -math.Pi*0.15)
				placeArc(lower, math.Pi*0.85, math.Pi*0.15)
			} else {
				// Many nodes on a single-row switch: alternate to upper/lower arcs preserving left-to-right port order
				sortByPortX(children)
				var upper, lower []*clusterChild
				for i, ch := range children {
					if i%2 == 0 {
						lower = append(lower, ch)
					} else {
						upper = append(upper, ch)
					}
				}
				placeArc(upper, -math.Pi*0.85, -math.Pi*0.15)
				placeArc(lower, math.Pi*0.85, math.Pi*0.15)
			}
		}

		if radius > rowMaxRadius {
			rowMaxRadius = radius
		}
		if clusterCenterY+radius > maxBottomY {
			maxBottomY = clusterCenterY + radius
		}
		clusterX += radius*2 + 180.0
	}

	// Step 2: Handle remaining nodes (place node-to-node connected pairs close, unconnected in grid)
	var remaining []*datastore.NodeEnt
	for _, n := range nodeList {
		if !placedNodes[n.ID] {
			remaining = append(remaining, n)
		}
	}
	sort.SliceStable(remaining, func(i, j int) bool {
		if remaining[i].Name != remaining[j].Name {
			return remaining[i].Name < remaining[j].Name
		}
		return remaining[i].ID < remaining[j].ID
	})

	remX := int(defaultMinX)
	remY := int(math.Round(maxBottomY)) + 150
	for _, n := range remaining {
		n.X = remX
		n.Y = remY
		updatedNodes[n.ID] = n
		remX += 130
		if remX > int(defaultMaxRowX) {
			remX = int(defaultMinX)
			remY += 100
		}
	}

	var saveList []*datastore.NodeEnt
	for _, n := range updatedNodes {
		saveList = append(saveList, n)
	}
	if len(saveList) > 0 {
		_ = datastore.SaveNodes(saveList)
	}

	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "system",
		Level: "info",
		Event: fmt.Sprintf(i18n.Trans("Optimized map layout: Cluster (%d nodes, %d networks)"), len(saveList), len(netList)),
	})

	return len(saveList) + len(netList), nil
}

// --------------------------------------------------------------------------------
// 3. デバイス種別型レイアウト (Categorized / Device Type)
// --------------------------------------------------------------------------------
func layoutCategorized() (int, error) {
	nodeList := []*datastore.NodeEnt{}
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		nodeList = append(nodeList, n)
		return true
	})

	netList := []*datastore.NetworkEnt{}
	datastore.ForEachNetworks(func(net *datastore.NetworkEnt) bool {
		netList = append(netList, net)
		return true
	})

	conns, lines := getTopologyGraph()

	nodeMap := make(map[string]*datastore.NodeEnt, len(nodeList))
	for _, n := range nodeList {
		nodeMap[n.ID] = n
	}
	netMap := make(map[string]*datastore.NetworkEnt, len(netList))
	for _, net := range netList {
		netMap[net.ID] = net
	}

	// Category buckets
	var gateways []*datastore.NodeEnt
	var servers []*datastore.NodeEnt
	var clients []*datastore.NodeEnt
	var others []*datastore.NodeEnt

	nodeCategory := make(map[string]int, len(nodeList))
	for _, n := range nodeList {
		if isGatewayOrRouter(n) {
			gateways = append(gateways, n)
			nodeCategory[n.ID] = 0
		} else if isServer(n) {
			servers = append(servers, n)
			nodeCategory[n.ID] = 1
		} else if isClient(n) {
			clients = append(clients, n)
			nodeCategory[n.ID] = 2
		} else {
			others = append(others, n)
			nodeCategory[n.ID] = 3
		}
	}

	placedNodes := make(map[string]bool)
	placedNets := make(map[string]bool)
	updatedNodes := make(map[string]*datastore.NodeEnt)

	// Reserve Y space for Section 1 (Gateways) which will be aligned Bottom-Up
	curY := 100
	gwY := curY
	if len(gateways) > 0 {
		gwPerRow := int(math.Floor((defaultMaxRowX-defaultMinX)/150.0)) + 1
		gwRows := (len(gateways)-1)/gwPerRow + 1
		curY += (gwRows-1)*defaultSubRowStepY + 130
	}

	// Section 2: Switches (NetworkEnt), ordered to keep connected switches adjacent
	orderedNets := orderNetworks(netList, conns)
	if len(orderedNets) > 0 {
		nx := int(defaultMinX)
		maxH := 0
		for _, net := range orderedNets {
			w, h := networkDimensions(net)
			// Estimate max connected nodes in any single lower category under this switch
			catCounts := make(map[int]map[string]bool)
			for _, c := range conns["NET:"+net.ID] {
				if strings.HasPrefix(c.targetID, "NET:") {
					continue
				}
				cat, ok := nodeCategory[c.targetID]
				if !ok || cat == 0 {
					continue
				}
				if catCounts[cat] == nil {
					catCounts[cat] = make(map[string]bool)
				}
				catCounts[cat][c.targetID] = true
			}
			maxCatChildren := 0
			for _, s := range catCounts {
				if len(s) > maxCatChildren {
					maxCatChildren = len(s)
				}
			}
			spanW := w
			if maxCatChildren > 0 {
				needed := maxCatChildren * int(defaultNodeSpacing)
				if needed > spanW {
					spanW = needed
				}
			}

			if nx > int(defaultMinX) && nx+spanW > int(defaultMaxRowX) {
				nx = int(defaultMinX)
				curY += maxH + 60
				maxH = 0
			}
			net.X = nx + (spanW-w)/2
			net.Y = curY
			if h > maxH {
				maxH = h
			}
			_ = datastore.UpdateNetwork(net)
			placedNets[net.ID] = true
			nx += spanW + 60
		}
		curY += maxH + 110
	}

	// Section 3: Servers & Infrastructure (Top-Down port-aware crossing minimization)
	serversY := curY
	if len(servers) > 0 {
		curY = placeRowWithCrossingMinimization(
			servers,
			serversY,
			140.0,
			conns,
			lines,
			placedNodes,
			placedNets,
			nodeMap,
			netMap,
			updatedNodes,
		)
		curY += 130
	}

	// Section 4: Clients & PCs
	clientsY := curY
	if len(clients) > 0 {
		curY = placeRowWithCrossingMinimization(
			clients,
			clientsY,
			defaultNodeSpacing,
			conns,
			lines,
			placedNodes,
			placedNets,
			nodeMap,
			netMap,
			updatedNodes,
		)
		curY += 130
	}

	// Section 5: Others & IoT
	othersY := curY
	if len(others) > 0 {
		placeRowWithCrossingMinimization(
			others,
			othersY,
			120.0,
			conns,
			lines,
			placedNodes,
			placedNets,
			nodeMap,
			netMap,
			updatedNodes,
		)
	}

	// Section 1: Gateways & Routers (Bottom-Up alignment to Switches/Servers/Clients/Others)
	if len(gateways) > 0 {
		placeRowWithCrossingMinimization(
			gateways,
			gwY,
			150.0,
			conns,
			lines,
			placedNodes,
			placedNets,
			nodeMap,
			netMap,
			updatedNodes,
		)
	}

	// Second Top-Down refinement pass on Servers/Clients/Others so nodes connected
	// only to Gateways (e.g. ntt.setup -> www.twise.co.jp) also align cleanly
	if len(gateways) > 0 {
		if len(servers) > 0 {
			for _, n := range servers {
				delete(placedNodes, n.ID)
			}
			placeRowWithCrossingMinimization(
				servers,
				serversY,
				140.0,
				conns,
				lines,
				placedNodes,
				placedNets,
				nodeMap,
				netMap,
				updatedNodes,
			)
		}
		if len(clients) > 0 {
			for _, n := range clients {
				delete(placedNodes, n.ID)
			}
			placeRowWithCrossingMinimization(
				clients,
				clientsY,
				defaultNodeSpacing,
				conns,
				lines,
				placedNodes,
				placedNets,
				nodeMap,
				netMap,
				updatedNodes,
			)
		}
		if len(others) > 0 {
			for _, n := range others {
				delete(placedNodes, n.ID)
			}
			placeRowWithCrossingMinimization(
				others,
				othersY,
				120.0,
				conns,
				lines,
				placedNodes,
				placedNets,
				nodeMap,
				netMap,
				updatedNodes,
			)
		}
	}

	var saveList []*datastore.NodeEnt
	for _, n := range updatedNodes {
		saveList = append(saveList, n)
	}
	if len(saveList) > 0 {
		_ = datastore.SaveNodes(saveList)
	}

	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "system",
		Level: "info",
		Event: fmt.Sprintf(i18n.Trans("Optimized map layout: Categorized (%d nodes, %d networks)"), len(saveList), len(netList)),
	})

	return len(saveList) + len(netList), nil
}
