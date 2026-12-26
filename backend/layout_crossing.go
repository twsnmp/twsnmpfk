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
func portOffset(net *datastore.NetworkEnt, portID string) (float64, float64) {
	if net == nil {
		return defaultNetworkWidth / 2.0, defaultNetworkHeight / 2.0
	}
	pi := -1
	if portID != "" {
		for i := range net.Ports {
			if net.Ports[i].ID == portID {
				pi = i
				break
			}
		}
	}
	if pi < 0 {
		if len(net.Ports) > 0 {
			pi = 0
		} else {
			w, h := networkDimensions(net)
			return float64(w) / 2.0, float64(h) / 2.0
		}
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
		if !isEndpointPlaced(l.NodeID1, placedNodes, placedNets) || !isEndpointPlaced(l.NodeID2, placedNodes, placedNets) {
			continue
		}
		active = append(active, l)
	}
	return countLineCrossings(active, nodeMap, netMap)
}

func isEndpointPlaced(id string, placedNodes, placedNets map[string]bool) bool {
	if strings.HasPrefix(id, "NET:") {
		return placedNets[strings.TrimPrefix(id, "NET:")]
	}
	return placedNodes[id]
}

// nodeIdealX computes the barycenter (mean X) of all currently placed neighbors
// of nodeID, using exact port center X for connected networks.
func nodeIdealX(
	nodeID string,
	conns map[string][]nodeLineConn,
	placedNodes map[string]bool,
	placedNets map[string]bool,
	nodeMap map[string]*datastore.NodeEnt,
	netMap map[string]*datastore.NetworkEnt,
) (float64, bool) {
	sumX := 0.0
	cnt := 0
	for _, c := range conns[nodeID] {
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
			sumX += float64(net.X) + dx
			cnt++
		} else {
			if !placedNodes[c.targetID] {
				continue
			}
			other := nodeMap[c.targetID]
			if other == nil {
				continue
			}
			sumX += float64(other.X)
			cnt++
		}
	}
	if cnt == 0 {
		return 0, false
	}
	return sumX / float64(cnt), true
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

		// Adjacent swap refinement to minimize actual line crossings
		if len(anchored) >= 2 && len(lines) > 0 {
			const maxPasses = 4
			for pass := 0; pass < maxPasses; pass++ {
				improved := false
				for i := 0; i < len(anchored)-1; i++ {
					curCross := countActiveCrossings(lines, placedNodes, placedNets, nodeMap, netMap)
					curDisp := totalDisplacementSq(anchored)

					anchored[i], anchored[i+1] = anchored[i+1], anchored[i]
					applyAnchored(anchored)
					newCross := countActiveCrossings(lines, placedNodes, placedNets, nodeMap, netMap)
					newDisp := totalDisplacementSq(anchored)

					if newCross < curCross || (newCross == curCross && newDisp+1.0 < curDisp) {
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

		// For a 2-network component (or small chain), check if reversing reduces port distance
		if len(comp) == 2 {
			a, b := comp[0], comp[1]
			wa, _ := networkDimensions(a)
			wb, _ := networkDimensions(b)
			const gap = 80.0
			// Cost if A is left of B vs B is left of A
			costAB, costBA := 0.0, 0.0
			for _, lk := range adj[a.ID] {
				if lk.otherID == b.ID {
					// A at 0, B at wa+gap
					costAB += math.Abs(lk.myPortX - (float64(wa) + gap + lk.peerPortX))
					// B at 0, A at wb+gap
					costBA += math.Abs((float64(wb) + gap + lk.myPortX) - lk.peerPortX)
				}
			}
			if costBA < costAB-1.0 {
				comp[0], comp[1] = comp[1], comp[0]
			}
		}

		ordered = append(ordered, comp...)
	}

	return ordered
}
