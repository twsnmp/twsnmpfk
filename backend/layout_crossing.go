package backend

import (
	"math"
	"sort"
	"strings"

	"github.com/twsnmp/twsnmpfk/datastore"
)

const (
	defaultNodeSpacing    = 130.0
	defaultMinX           = 120.0
	defaultMaxRowX        = 2200.0
	defaultSubRowStepY    = 95
	portPitchX            = 45.0
	portPitchY            = 55.0
	portCenterOffsetX     = 30.0 // 10 (left margin) + 20 (half of 40px port icon)
	portCenterOffsetY     = 42.0 // 12 (default fontSize) + 20 + 10, matching frontend/src/lib/map.ts getLinePos
	defaultNetworkWidth   = 320
	defaultNetworkHeight  = 140
	nodeLineAnchorOffsetY = 6.0
)

type point2D struct {
	x float64
	y float64
}

type lineSegment struct {
	p1    point2D
	p2    point2D
	id1   string
	port1 string
	id2   string
	port2 string
}

// networkDimensions returns the rendered width and height of a NetworkEnt,
// falling back to port-derived dimensions when W/H are unset.
func networkDimensions(net *datastore.NetworkEnt) (int, int) {
	if net == nil {
		return defaultNetworkWidth, defaultNetworkHeight
	}
	w, h := net.W, net.H
	if w > 0 && h > 0 {
		return w, h
	}
	if len(net.Ports) == 0 {
		if w <= 0 {
			w = defaultNetworkWidth
		}
		if h <= 0 {
			h = defaultNetworkHeight
		}
		return w, h
	}
	xMax, yMax := 0, 0
	for _, p := range net.Ports {
		if p.X > xMax {
			xMax = p.X
		}
		if p.Y > yMax {
			yMax = p.Y
		}
	}
	if w <= 0 {
		w = (xMax+1)*int(portPitchX) + 20
	}
	if h <= 0 {
		h = (yMax+1)*int(portPitchY) + 35
	}
	return w, h
}

// portOffset returns the (dx, dy) center offset of a port relative to net.X, net.Y,
// matching frontend/src/lib/map.ts getLinePos.
// When portID is empty, anchors cleanly at the switch center rather than forcing Ports[0].
func portOffset(net *datastore.NetworkEnt, portID string) (float64, float64) {
	if net == nil {
		return defaultNetworkWidth / 2.0, defaultNetworkHeight / 2.0
	}
	if portID == "" {
		w, h := networkDimensions(net)
		return float64(w) / 2.0, float64(h) / 2.0
	}
	pi := -1
	for i := range net.Ports {
		if net.Ports[i].ID == portID {
			pi = i
			break
		}
	}
	if pi < 0 {
		w, h := networkDimensions(net)
		return float64(w) / 2.0, float64(h) / 2.0
	}
	p := net.Ports[pi]
	return float64(p.X)*portPitchX + portCenterOffsetX, float64(p.Y)*portPitchY + portCenterOffsetY
}

// endpointPos returns the absolute map coordinates of a line endpoint (node or NET:id port).
func endpointPos(id, portID string, nodeMap map[string]*datastore.NodeEnt, netMap map[string]*datastore.NetworkEnt) (point2D, bool) {
	if strings.HasPrefix(id, "NET:") {
		netID := strings.TrimPrefix(id, "NET:")
		net := netMap[netID]
		if net == nil {
			return point2D{}, false
		}
		dx, dy := portOffset(net, portID)
		return point2D{x: float64(net.X) + dx, y: float64(net.Y) + dy}, true
	}
	n := nodeMap[id]
	if n == nil {
		return point2D{}, false
	}
	return point2D{x: float64(n.X), y: float64(n.Y) + nodeLineAnchorOffsetY}, true
}

func cross2D(o, a, b point2D) float64 {
	return (a.x-o.x)*(b.y-o.y) - (a.y-o.y)*(b.x-o.x)
}

func pointsClose(a, b point2D) bool {
	return math.Abs(a.x-b.x) < 1e-3 && math.Abs(a.y-b.y) < 1e-3
}

// segmentsProperlyIntersect returns true if segments (a1,a2) and (b1,b2)
// cross each other strictly in their interiors (shared endpoints do not count).
func segmentsProperlyIntersect(a1, a2, b1, b2 point2D) bool {
	if pointsClose(a1, b1) || pointsClose(a1, b2) || pointsClose(a2, b1) || pointsClose(a2, b2) {
		return false
	}
	// Bounding box quick reject
	if math.Max(a1.x, a2.x) < math.Min(b1.x, b2.x)-1e-6 ||
		math.Max(b1.x, b2.x) < math.Min(a1.x, a2.x)-1e-6 ||
		math.Max(a1.y, a2.y) < math.Min(b1.y, b2.y)-1e-6 ||
		math.Max(b1.y, b2.y) < math.Min(a1.y, a2.y)-1e-6 {
		return false
	}
	d1 := cross2D(a1, a2, b1)
	d2 := cross2D(a1, a2, b2)
	d3 := cross2D(b1, b2, a1)
	d4 := cross2D(b1, b2, a2)

	const eps = 1e-6
	return ((d1 > eps && d2 < -eps) || (d1 < -eps && d2 > eps)) &&
		((d3 > eps && d4 < -eps) || (d3 < -eps && d4 > eps))
}

// countLineCrossings counts the number of pairwise proper intersections among all valid lines.
func countLineCrossings(lines []*datastore.LineEnt, nodeMap map[string]*datastore.NodeEnt, netMap map[string]*datastore.NetworkEnt) int {
	segs := make([]lineSegment, 0, len(lines))
	for _, l := range lines {
		p1, ok1 := endpointPos(l.NodeID1, l.PollingID1, nodeMap, netMap)
		p2, ok2 := endpointPos(l.NodeID2, l.PollingID2, nodeMap, netMap)
		if !ok1 || !ok2 {
			continue
		}
		segs = append(segs, lineSegment{
			p1: p1, p2: p2,
			id1: l.NodeID1, port1: l.PollingID1,
			id2: l.NodeID2, port2: l.PollingID2,
		})
	}
	crossings := 0
	for i := 0; i < len(segs); i++ {
		for j := i + 1; j < len(segs); j++ {
			if segs[i].id1 == segs[j].id1 && segs[i].port1 == segs[j].port1 ||
				segs[i].id1 == segs[j].id2 && segs[i].port1 == segs[j].port2 ||
				segs[i].id2 == segs[j].id1 && segs[i].port2 == segs[j].port1 ||
				segs[i].id2 == segs[j].id2 && segs[i].port2 == segs[j].port2 {
				continue
			}
			if segmentsProperlyIntersect(segs[i].p1, segs[i].p2, segs[j].p1, segs[j].p2) {
				crossings++
			}
		}
	}
	return crossings
}

// countActiveCrossings counts intersections among lines whose both endpoints are in placedNodes/placedNets.
func countActiveCrossings(
	lines []*datastore.LineEnt,
	placedNodes map[string]bool,
	placedNets map[string]bool,
	nodeMap map[string]*datastore.NodeEnt,
	netMap map[string]*datastore.NetworkEnt,
) int {
	active := make([]*datastore.LineEnt, 0, len(lines))
	for _, l := range lines {
		if datastore.IsRejectedLine(l) {
			continue
		}
		if !isEndpointPlaced(l.NodeID1, placedNodes, placedNets) || !isEndpointPlaced(l.NodeID2, placedNodes, placedNets) {
			continue
		}
		active = append(active, l)
	}
	return countLineCrossings(active, nodeMap, netMap)
}

// countIncidentCrossingsWeighted computes the weighted sum of intersections involving lines
// incident to nodeA or nodeB against all active lines. This reduces swap evaluation cost
// from O(E^2) to O(deg(A,B) * E) = O(E) on typical graphs while prioritizing confirmed links.
func countIncidentCrossingsWeighted(
	nodeA, nodeB string,
	lines []*datastore.LineEnt,
	placedNodes map[string]bool,
	placedNets map[string]bool,
	nodeMap map[string]*datastore.NodeEnt,
	netMap map[string]*datastore.NetworkEnt,
) float64 {
	type weightedSeg struct {
		seg      lineSegment
		weight   float64
		incident bool
	}
	segs := make([]weightedSeg, 0, len(lines))
	var incIndices []int
	for _, l := range lines {
		if datastore.IsRejectedLine(l) {
			continue
		}
		if !isEndpointPlaced(l.NodeID1, placedNodes, placedNets) || !isEndpointPlaced(l.NodeID2, placedNodes, placedNets) {
			continue
		}
		p1, ok1 := endpointPos(l.NodeID1, l.PollingID1, nodeMap, netMap)
		p2, ok2 := endpointPos(l.NodeID2, l.PollingID2, nodeMap, netMap)
		if !ok1 || !ok2 {
			continue
		}
		inc := l.NodeID1 == nodeA || l.NodeID2 == nodeA || l.NodeID1 == nodeB || l.NodeID2 == nodeB
		idx := len(segs)
		segs = append(segs, weightedSeg{
			seg: lineSegment{
				p1: p1, p2: p2,
				id1: l.NodeID1, port1: l.PollingID1,
				id2: l.NodeID2, port2: l.PollingID2,
			},
			weight:   lineLayoutWeight(l),
			incident: inc,
		})
		if inc {
			incIndices = append(incIndices, idx)
		}
	}
	if len(incIndices) == 0 {
		return 0
	}

	total := 0.0
	for _, i := range incIndices {
		si := segs[i]
		for j := 0; j < len(segs); j++ {
			if i == j {
				continue
			}
			// Avoid double-counting pairs where both segments are incident
			if segs[j].incident && j < i {
				continue
			}
			sj := segs[j]
			if si.seg.id1 == sj.seg.id1 && si.seg.port1 == sj.seg.port1 ||
				si.seg.id1 == sj.seg.id2 && si.seg.port1 == sj.seg.port2 ||
				si.seg.id2 == sj.seg.id1 && si.seg.port2 == sj.seg.port1 ||
				si.seg.id2 == sj.seg.id2 && si.seg.port2 == sj.seg.port2 {
				continue
			}
			if segmentsProperlyIntersect(si.seg.p1, si.seg.p2, sj.seg.p1, sj.seg.p2) {
				total += si.weight * sj.weight
			}
		}
	}
	return total
}

func isEndpointPlaced(id string, placedNodes, placedNets map[string]bool) bool {
	if strings.HasPrefix(id, "NET:") {
		return placedNets[strings.TrimPrefix(id, "NET:")]
	}
	return placedNodes[id]
}

// nodeIdealX computes the confidence-weighted barycenter (mean X) of all currently placed
// neighbors of nodeID, using exact port center X for connected networks.
func nodeIdealX(
	nodeID string,
	conns map[string][]nodeLineConn,
	placedNodes map[string]bool,
	placedNets map[string]bool,
	nodeMap map[string]*datastore.NodeEnt,
	netMap map[string]*datastore.NetworkEnt,
) (float64, bool) {
	sumX := 0.0
	sumW := 0.0
	for _, c := range conns[nodeID] {
		w := c.weight
		if w <= 0 {
			w = 1.0
		}
		if strings.HasPrefix(c.targetID, "NET:") {
			netID := strings.TrimPrefix(c.targetID, "NET:")
			if !placedNets[netID] {
				continue
			}
			net := netMap[netID]
			if net == nil {
				continue
			}
			dx, _ := portOffset(net, c.targetPortID)
			sumX += (float64(net.X) + dx) * w
			sumW += w
		} else {
			if !placedNodes[c.targetID] {
				continue
			}
			other := nodeMap[c.targetID]
			if other == nil {
				continue
			}
			sumX += float64(other.X) * w
			sumW += w
		}
	}
	if sumW == 0 {
		return 0, false
	}
	return sumX / sumW, true
}

// placeBalanced1D computes X coordinates for an ordered list of idealX targets
// such that x[i+1] - x[i] >= minSpacing and x[0] >= minX, while minimizing
// sum_i (x[i] - idealX[i])^2 via Pool Adjacent Violators (block centering).
func placeBalanced1D(idealXs []float64, minSpacing, minX float64) []float64 {
	n := len(idealXs)
	if n == 0 {
		return nil
	}
	type block struct {
		start    int
		count    int
		sumIdeal float64
		leftX    float64
	}
	calcLeft := func(sumIdeal float64, count int) float64 {
		mean := sumIdeal / float64(count)
		left := mean - float64(count-1)*minSpacing/2.0
		if left < minX {
			left = minX
		}
		return left
	}

	stack := make([]block, 0, n)
	for i := 0; i < n; i++ {
		b := block{
			start:    i,
			count:    1,
			sumIdeal: idealXs[i],
			leftX:    calcLeft(idealXs[i], 1),
		}
		stack = append(stack, b)
		for len(stack) >= 2 {
			prev := &stack[len(stack)-2]
			curr := &stack[len(stack)-1]
			prevRight := prev.leftX + float64(prev.count-1)*minSpacing
			if prevRight+minSpacing <= curr.leftX+1e-6 {
				break
			}
			prev.count += curr.count
			prev.sumIdeal += curr.sumIdeal
			prev.leftX = calcLeft(prev.sumIdeal, prev.count)
			stack = stack[:len(stack)-1]
		}
	}

	res := make([]float64, n)
	for _, b := range stack {
		for k := 0; k < b.count; k++ {
			res[b.start+k] = b.leftX + float64(k)*minSpacing
		}
	}
	return res
}

type anchoredNode struct {
	node   *datastore.NodeEnt
	idealX float64
}

// placeRowWithCrossingMinimization places a row of nodes at baseY, optimizing the
// order and X positions of connected (anchored) nodes via barycenter sorting,
// adjacent-swap crossing reduction, and balanced 1D block centering.
// Unanchored nodes are placed cleanly after the anchored group (wrapping if needed).
// Returns the lowest Y coordinate used by this row.
func placeRowWithCrossingMinimization(
	rowNodes []*datastore.NodeEnt,
	baseY int,
	minSpacing float64,
	conns map[string][]nodeLineConn,
	lines []*datastore.LineEnt,
	placedNodes map[string]bool,
	placedNets map[string]bool,
	nodeMap map[string]*datastore.NodeEnt,
	netMap map[string]*datastore.NetworkEnt,
	updatedNodes map[string]*datastore.NodeEnt,
) int {
	if len(rowNodes) == 0 {
		return baseY
	}

	var anchored []anchoredNode
	var unanchored []*datastore.NodeEnt

	for _, n := range rowNodes {
		if n.PosLocked {
			// Respect user-locked nodes: keep coordinates immutable and treat as placed anchors
			placedNodes[n.ID] = true
			continue
		}
		if ix, ok := nodeIdealX(n.ID, conns, placedNodes, placedNets, nodeMap, netMap); ok {
			anchored = append(anchored, anchoredNode{node: n, idealX: ix})
		} else {
			unanchored = append(unanchored, n)
		}
	}

	// Deterministic sort: anchored by idealX, unanchored by Name/ID
	sort.SliceStable(anchored, func(i, j int) bool {
		if math.Abs(anchored[i].idealX-anchored[j].idealX) > 1e-6 {
			return anchored[i].idealX < anchored[j].idealX
		}
		return anchored[i].node.ID < anchored[j].node.ID
	})
	sort.SliceStable(unanchored, func(i, j int) bool {
		if unanchored[i].Name != unanchored[j].Name {
			return unanchored[i].Name < unanchored[j].Name
		}
		return unanchored[i].ID < unanchored[j].ID
	})

	applyAnchored := func(items []anchoredNode) {
		ideals := make([]float64, len(items))
		for i, it := range items {
			ideals[i] = it.idealX
		}
		xs := placeBalanced1D(ideals, minSpacing, defaultMinX)
		for i, it := range items {
			it.node.X = int(math.Round(xs[i]))
			it.node.Y = baseY
			placedNodes[it.node.ID] = true
			updatedNodes[it.node.ID] = it.node
		}
	}

	totalDisplacementSq := func(items []anchoredNode) float64 {
		sum := 0.0
		for _, it := range items {
			d := float64(it.node.X) - it.idealX
			sum += d * d
		}
		return sum
	}

	if len(anchored) > 0 {
		applyAnchored(anchored)

		// Adjacent swap refinement using O(E) incident crossing delta evaluation
		if len(anchored) >= 2 && len(lines) > 0 {
			const maxPasses = 4
			for pass := 0; pass < maxPasses; pass++ {
				improved := false
				for i := 0; i < len(anchored)-1; i++ {
					idA := anchored[i].node.ID
					idB := anchored[i+1].node.ID
					curCross := countIncidentCrossingsWeighted(idA, idB, lines, placedNodes, placedNets, nodeMap, netMap)
					curDisp := totalDisplacementSq(anchored)

					anchored[i], anchored[i+1] = anchored[i+1], anchored[i]
					applyAnchored(anchored)
					newCross := countIncidentCrossingsWeighted(idA, idB, lines, placedNodes, placedNets, nodeMap, netMap)
					newDisp := totalDisplacementSq(anchored)

					if newCross+1e-6 < curCross || (math.Abs(newCross-curCross) <= 1e-6 && newDisp+1.0 < curDisp) {
						improved = true
					} else {
						// Revert swap
						anchored[i], anchored[i+1] = anchored[i+1], anchored[i]
						applyAnchored(anchored)
					}
				}
				if !improved {
					break
				}
			}
		}
	}

	// Place unanchored nodes without intruding on anchored nodes
	maxY := baseY
	if len(unanchored) > 0 {
		curX := defaultMinX
		curY := baseY
		if len(anchored) > 0 {
			rightmost := float64(anchored[len(anchored)-1].node.X)
			curX = rightmost + minSpacing
			if curX > defaultMaxRowX {
				curX = defaultMinX
				curY = baseY + defaultSubRowStepY
			}
		}
		for _, n := range unanchored {
			if curX > defaultMaxRowX {
				curX = defaultMinX
				curY += defaultSubRowStepY
			}
			n.X = int(math.Round(curX))
			n.Y = curY
			placedNodes[n.ID] = true
			updatedNodes[n.ID] = n
			curX += minSpacing
			if curY > maxY {
				maxY = curY
			}
		}
	}

	return maxY
}

// orderNetworks orders switches/networks so that networks connected to each other
// (e.g. via LLDP/trunk links) are placed adjacent in an order that minimizes
// horizontal port-to-port link distance and avoids crossing over ports.
func orderNetworks(netList []*datastore.NetworkEnt, conns map[string][]nodeLineConn) []*datastore.NetworkEnt {
	if len(netList) <= 1 {
		out := make([]*datastore.NetworkEnt, len(netList))
		copy(out, netList)
		return out
	}

	netByID := make(map[string]*datastore.NetworkEnt, len(netList))
	sortedNets := make([]*datastore.NetworkEnt, len(netList))
	copy(sortedNets, netList)
	sort.SliceStable(sortedNets, func(i, j int) bool {
		if sortedNets[i].Name != sortedNets[j].Name {
			return sortedNets[i].Name < sortedNets[j].Name
		}
		return sortedNets[i].ID < sortedNets[j].ID
	})
	for _, net := range sortedNets {
		netByID[net.ID] = net
	}

	// Build network-to-network adjacency and port side preferences
	type netLink struct {
		otherID   string
		myPortX   float64
		myMidX    float64
		peerPortX float64
		peerMidX  float64
	}
	adj := make(map[string][]netLink)
	for _, net := range sortedNets {
		key := "NET:" + net.ID
		w, _ := networkDimensions(net)
		myMid := float64(w) / 2.0
		for _, c := range conns[key] {
			if !strings.HasPrefix(c.targetID, "NET:") {
				continue
			}
			peerID := strings.TrimPrefix(c.targetID, "NET:")
			if peerID == net.ID {
				continue
			}
			peer := netByID[peerID]
			if peer == nil {
				continue
			}
			myDX, _ := portOffset(net, c.portID)
			peerDX, _ := portOffset(peer, c.targetPortID)
			pw, _ := networkDimensions(peer)
			adj[net.ID] = append(adj[net.ID], netLink{
				otherID:   peerID,
				myPortX:   myDX,
				myMidX:    myMid,
				peerPortX: peerDX,
				peerMidX:  float64(pw) / 2.0,
			})
		}
	}

	// Group connected components of networks via BFS
	visited := make(map[string]bool)
	var ordered []*datastore.NetworkEnt

	for _, seed := range sortedNets {
		if visited[seed.ID] {
			continue
		}
		var comp []*datastore.NetworkEnt
		queue := []*datastore.NetworkEnt{seed}
		visited[seed.ID] = true
		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			comp = append(comp, curr)
			for _, lk := range adj[curr.ID] {
				if !visited[lk.otherID] {
					visited[lk.otherID] = true
					queue = append(queue, netByID[lk.otherID])
				}
			}
		}

		// Optimize left-to-right order for any connected switch component of size >= 2
		// by minimizing total horizontal port-to-port link length via adjacent swap refinement.
		if len(comp) >= 2 {
			const gap = 80.0
			compCost := func(seq []*datastore.NetworkEnt) float64 {
				xPos := make(map[string]float64, len(seq))
				curX := 0.0
				for _, sw := range seq {
					xPos[sw.ID] = curX
					w, _ := networkDimensions(sw)
					curX += float64(w) + gap
				}
				total := 0.0
				for _, sw := range seq {
					for _, lk := range adj[sw.ID] {
						if peerX, ok := xPos[lk.otherID]; ok && sw.ID < lk.otherID {
							aPortX := xPos[sw.ID] + lk.myPortX
							bPortX := peerX + lk.peerPortX
							total += math.Abs(aPortX - bPortX)
						}
					}
				}
				return total
			}

			for pass := 0; pass < 6; pass++ {
				improved := false
				for i := 0; i < len(comp)-1; i++ {
					before := compCost(comp)
					comp[i], comp[i+1] = comp[i+1], comp[i]
					after := compCost(comp)
					if after+1.0 < before {
						improved = true
					} else {
						comp[i], comp[i+1] = comp[i+1], comp[i]
					}
				}
				if !improved {
					break
				}
			}
		}

		ordered = append(ordered, comp...)
	}

	return ordered
}

// assignNetworkTiers partitions NetworkEnt switches into hierarchical tiers (Core=0, Dist=1, Access/Unmanaged=2+).
// Returns a slice of tiers; if no multi-tier hierarchy signal exists (no STP root, no gateway-anchored split,
// no unmanaged child switches, and no chain of depth >= 3), keeps all switches in Tier 0 for clean horizontal layout.
func assignNetworkTiers(netList []*datastore.NetworkEnt, conns map[string][]nodeLineConn, isGW map[string]bool) [][]*datastore.NetworkEnt {
	if len(netList) == 0 {
		return nil
	}
	netByID := make(map[string]*datastore.NetworkEnt, len(netList))
	for _, nw := range netList {
		netByID[nw.ID] = nw
	}

	// Build NET <-> NET adjacency
	netAdj := make(map[string][]string)
	hasNetEdge := false
	hasSTPRoot := false
	hasUnmanaged := false
	gwConnected := make(map[string]bool)

	for _, nw := range netList {
		if nw.IsSTPRoot {
			hasSTPRoot = true
		}
		if nw.Unmanaged {
			hasUnmanaged = true
		}
		key := "NET:" + nw.ID
		seenPeer := make(map[string]bool)
		for _, c := range conns[key] {
			if strings.HasPrefix(c.targetID, "NET:") {
				peerID := strings.TrimPrefix(c.targetID, "NET:")
				if peerID != nw.ID && netByID[peerID] != nil && !seenPeer[peerID] {
					seenPeer[peerID] = true
					netAdj[nw.ID] = append(netAdj[nw.ID], peerID)
					hasNetEdge = true
				}
			} else if isGW[c.targetID] {
				gwConnected[nw.ID] = true
			}
		}
	}

	if !hasNetEdge {
		return [][]*datastore.NetworkEnt{orderNetworks(netList, conns)}
	}

	// Check if any connected component has size >= 3 (Core -> Dist -> Access chain)
	hasDeepComp := false
	{
		vis := make(map[string]bool)
		for _, nw := range netList {
			if vis[nw.ID] {
				continue
			}
			q := []string{nw.ID}
			vis[nw.ID] = true
			cnt := 0
			for len(q) > 0 {
				cur := q[0]
				q = q[1:]
				cnt++
				for _, nb := range netAdj[cur] {
					if !vis[nb] {
						vis[nb] = true
						q = append(q, nb)
					}
				}
			}
			if cnt >= 3 {
				hasDeepComp = true
				break
			}
		}
	}

	// Only vertically split into tiers when an actual hierarchy exists
	if !hasSTPRoot && !hasUnmanaged && len(gwConnected) == 0 && !hasDeepComp {
		return [][]*datastore.NetworkEnt{orderNetworks(netList, conns)}
	}

	// BFS from roots within each connected component
	tierOf := make(map[string]int, len(netList))
	visited := make(map[string]bool, len(netList))

	sortedNets := make([]*datastore.NetworkEnt, len(netList))
	copy(sortedNets, netList)
	sort.SliceStable(sortedNets, func(i, j int) bool {
		if sortedNets[i].Name != sortedNets[j].Name {
			return sortedNets[i].Name < sortedNets[j].Name
		}
		return sortedNets[i].ID < sortedNets[j].ID
	})

	for _, seed := range sortedNets {
		if visited[seed.ID] {
			continue
		}
		// Collect component
		var comp []*datastore.NetworkEnt
		q := []*datastore.NetworkEnt{seed}
		visited[seed.ID] = true
		for len(q) > 0 {
			cur := q[0]
			q = q[1:]
			comp = append(comp, cur)
			for _, nbID := range netAdj[cur.ID] {
				if !visited[nbID] {
					visited[nbID] = true
					q = append(q, netByID[nbID])
				}
			}
		}
		if len(comp) == 1 {
			if comp[0].Unmanaged {
				tierOf[comp[0].ID] = 1
			} else {
				tierOf[comp[0].ID] = 0
			}
			continue
		}

		// Choose Tier-0 roots in this component:
		// 1) STP Root Bridge, 2) Gateway-connected managed switch, 3) Highest-degree managed switch
		var roots []*datastore.NetworkEnt
		for _, nw := range comp {
			if !nw.Unmanaged && nw.IsSTPRoot {
				roots = append(roots, nw)
			}
		}
		if len(roots) == 0 {
			for _, nw := range comp {
				if !nw.Unmanaged && gwConnected[nw.ID] {
					roots = append(roots, nw)
				}
			}
		}
		if len(roots) == 0 {
			best := comp[0]
			bestDeg := -1
			for _, nw := range comp {
				if nw.Unmanaged {
					continue
				}
				deg := len(netAdj[nw.ID])
				if deg > bestDeg {
					bestDeg = deg
					best = nw
				}
			}
			roots = []*datastore.NetworkEnt{best}
		}

		// BFS distance from roots defines switch tier
		bfsVis := make(map[string]bool, len(comp))
		var bfsQ []*datastore.NetworkEnt
		for _, r := range roots {
			tierOf[r.ID] = 0
			bfsVis[r.ID] = true
			bfsQ = append(bfsQ, r)
		}
		for len(bfsQ) > 0 {
			cur := bfsQ[0]
			bfsQ = bfsQ[1:]
			for _, nbID := range netAdj[cur.ID] {
				if !bfsVis[nbID] {
					bfsVis[nbID] = true
					tierOf[nbID] = tierOf[cur.ID] + 1
					bfsQ = append(bfsQ, netByID[nbID])
				}
			}
		}
	}

	maxTier := 0
	for _, t := range tierOf {
		if t > maxTier {
			maxTier = t
		}
	}
	tiers := make([][]*datastore.NetworkEnt, maxTier+1)
	for _, nw := range sortedNets {
		t := tierOf[nw.ID]
		tiers[t] = append(tiers[t], nw)
	}
	for t := range tiers {
		tiers[t] = orderNetworks(tiers[t], conns)
	}
	return tiers
}
