import type { backend } from "../../../wailsjs/go/models";

export interface PositionedSubnet {
  subnet: backend.NwdiagSubnet;
  index: number;
  busX: number;
  busY: number;
  busW: number;
  busH: number;
  labelX: number;
  labelY: number;
}

export interface PositionedNode {
  node: backend.NwdiagNode;
  x: number;
  y: number;
  w: number;
  h: number;
  cx: number;
  rowIndex: number;
  isBold: boolean;
}

export interface PositionedConnector {
  id: string;
  nodeID: string;
  subnetID: string;
  x1: number;
  y1: number;
  x2: number;
  y2: number;
  label: string;
  labelX: number;
  labelY: number;
  dashed: boolean;
  isBypass: boolean;
}

export interface PositionedCollapsed {
  group: backend.NwdiagCollapsedGroup;
  subnetID: string;
  stubX: number;
  stubY1: number;
  stubY2: number;
  labelX: number;
  labelY: number;
}

export interface NwdiagLayoutResult {
  width: number;
  height: number;
  title: string;
  subnets: PositionedSubnet[];
  nodes: PositionedNode[];
  connectors: PositionedConnector[];
  collapsed: PositionedCollapsed[];
}

export interface NwdiagLayoutOptions {
  shortIP: boolean;
  showState: boolean;
}

const PAD_X = 36;
const PAD_TOP = 32;
const PAD_BOTTOM = 44;
const LEFT_LABEL_W = 190;
const BUS_START_X = PAD_X + LEFT_LABEL_W;
const BUS_H = 12;
const NODE_W = 148;
const NODE_H = 44;
const NODE_GAP_X = 48;
const STEM_H = 46;
const COLLAPSED_STUB_H = 22;
const MIN_BUS_W = 640;

export function stateDotColor(state: string): string {
  switch ((state || "").toLowerCase()) {
    case "normal":
      return "#10b981";
    case "warn":
      return "#f59e0b";
    case "low":
      return "#f97316";
    case "high":
      return "#ef4444";
    case "repair":
      return "#3b82f6";
    default:
      return "#94a3b8";
  }
}

export function truncateLabel(s: string, maxLen = 18): string {
  if (!s) return "";
  if (s.length <= maxLen) return s;
  return s.slice(0, maxLen - 1) + "…";
}

/**
 * Computes nwdiag-style horizontal subnet bus layout coordinates from a backend NwdiagModel.
 */
export function computeNwdiagLayout(
  model: backend.NwdiagModel | null,
  opts: NwdiagLayoutOptions
): NwdiagLayoutResult {
  if (!model || !model.Subnets || model.Subnets.length === 0) {
    return {
      width: 900,
      height: 300,
      title: model?.Title || "Network Diagram",
      subnets: [],
      nodes: [],
      connectors: [],
      collapsed: [],
    };
  }

  const visibleSubnets = model.Subnets.filter((s) => !s.Hidden);
  if (visibleSubnets.length === 0) {
    return {
      width: 900,
      height: 300,
      title: model.Title || "Network Diagram",
      subnets: [],
      nodes: [],
      connectors: [],
      collapsed: [],
    };
  }

  const subnetIndexByID = new Map<string, number>();
  visibleSubnets.forEach((s, idx) => subnetIndexByID.set(s.ID, idx));

  // Map each nodeID -> list of (subnetIndex, member) in visible subnets
  const nodeAttachments = new Map<
    string,
    Array<{ subIdx: number; subnet: backend.NwdiagSubnet; member: backend.NwdiagMember }>
  >();

  visibleSubnets.forEach((sub, subIdx) => {
    for (const m of sub.Members || []) {
      const list = nodeAttachments.get(m.NodeID) || [];
      list.push({ subIdx, subnet: sub, member: m });
      nodeAttachments.set(m.NodeID, list);
    }
  });

  // Assign each unique node to the row right below its topmost visible subnet
  const rowNodes: Array<Array<{ nodeID: string; targetSubIndices: number[] }>> = visibleSubnets.map(
    () => []
  );

  for (const [nodeID, atts] of nodeAttachments.entries()) {
    atts.sort((a, b) => a.subIdx - b.subIdx);
    const topIdx = atts[0].subIdx;
    rowNodes[topIdx].push({
      nodeID,
      targetSubIndices: atts.map((a) => a.subIdx),
    });
  }

  // Sort nodes within each row: bridges spanning down first (left), then by IP order from subnet members
  visibleSubnets.forEach((sub, subIdx) => {
    const memberOrder = new Map<string, number>();
    (sub.Members || []).forEach((m, i) => memberOrder.set(m.NodeID, i));
    rowNodes[subIdx].sort((a, b) => {
      const aBridge = a.targetSubIndices.length > 1 ? 0 : 1;
      const bBridge = b.targetSubIndices.length > 1 ? 0 : 1;
      if (aBridge !== bBridge) return aBridge - bBridge;
      return (memberOrder.get(a.nodeID) ?? 9999) - (memberOrder.get(b.nodeID) ?? 9999);
    });
  });

  // Determine vertical Y positions for each subnet bus
  const busY: number[] = [];
  let curY = PAD_TOP + 24;
  for (let i = 0; i < visibleSubnets.length; i++) {
    busY.push(curY);
    const hasNodes = rowNodes[i].length > 0;
    const hasCollapsed = (visibleSubnets[i].Collapsed || []).length > 0;
    if (hasNodes) {
      curY += BUS_H + STEM_H + NODE_H + STEM_H;
    } else if (hasCollapsed) {
      curY += BUS_H + COLLAPSED_STUB_H + 42;
    } else {
      curY += BUS_H + 56;
    }
  }

  // Compute horizontal X positions for nodes in each row, staggering slightly if bridging from above
  const positionedNodes: PositionedNode[] = [];
  const nodePosMap = new Map<string, PositionedNode>();
  let maxRightX = BUS_START_X + MIN_BUS_W;

  for (let i = 0; i < visibleSubnets.length; i++) {
    const items = rowNodes[i];
    const rowY = busY[i] + BUS_H + STEM_H;

    // Offset row start slightly right if a bridge from row i-1 lands at the leftmost column,
    // mimicking the clean stair-stepped nwdiag look (firewall -> l3_sw)
    let startX = BUS_START_X + 36;
    if (i > 0) {
      const incomingFromAbove = positionedNodes.filter((pn) => {
        if (pn.rowIndex !== i - 1) return false;
        const atts = nodeAttachments.get(pn.node.ID) || [];
        return atts.some((a) => a.subIdx === i);
      });
      if (incomingFromAbove.length > 0 && items.length > 0) {
        const leftmostIncoming = Math.min(...incomingFromAbove.map((p) => p.x));
        if (Math.abs(leftmostIncoming - startX) < NODE_W * 0.6) {
          startX = leftmostIncoming + Math.round(NODE_W * 0.85);
        }
      }
    }

    items.forEach((item, idx) => {
      const nodeMeta = model.Nodes?.[item.nodeID];
      const fallbackMember = nodeAttachments.get(item.nodeID)?.[0]?.member;
      const nodeObj: backend.NwdiagNode = nodeMeta || {
        ID: item.nodeID,
        PlantID: fallbackMember?.PlantID || item.nodeID,
        Name: fallbackMember?.Name || item.nodeID,
        Kind: fallbackMember?.Kind || "node",
        Role: fallbackMember?.Role || "",
        State: fallbackMember?.State || "",
        PrimaryIP: fallbackMember?.IP || "",
        MAC: "",
        Vendor: "",
        VLAN: 0,
        Descr: "",
        SubnetIDs: [],
        IsBridge: item.targetSubIndices.length > 1,
      };

      const x = startX + idx * (NODE_W + NODE_GAP_X);
      const isBold =
        nodeObj.IsBridge ||
        nodeObj.Kind === "network" ||
        ["gateway", "router", "switch", "firewall"].includes((nodeObj.Role || "").toLowerCase());

      const pn: PositionedNode = {
        node: nodeObj,
        x,
        y: rowY,
        w: NODE_W,
        h: NODE_H,
        cx: x + NODE_W / 2,
        rowIndex: i,
        isBold,
      };
      positionedNodes.push(pn);
      nodePosMap.set(item.nodeID, pn);
      if (x + NODE_W + 48 > maxRightX) {
        maxRightX = x + NODE_W + 48;
      }
    });
  }

  // Position collapsed leaf/ARP groups below their subnet bus
  const positionedCollapsed: PositionedCollapsed[] = [];
  visibleSubnets.forEach((sub, i) => {
    const groups = sub.Collapsed || [];
    if (groups.length === 0) return;

    const nodesInRow = positionedNodes.filter((n) => n.rowIndex === i);
    let baseStubX = BUS_START_X + MIN_BUS_W - 140;
    if (nodesInRow.length > 0) {
      const rightmostNode = Math.max(...nodesInRow.map((n) => n.x + n.w));
      baseStubX = Math.max(rightmostNode + 90, baseStubX);
    }

    groups.forEach((g, gIdx) => {
      const stubX = baseStubX + gIdx * 190;
      const stubY1 = busY[i] + BUS_H;
      const stubY2 = stubY1 + COLLAPSED_STUB_H;
      positionedCollapsed.push({
        group: g,
        subnetID: sub.ID,
        stubX,
        stubY1,
        stubY2,
        labelX: stubX,
        labelY: stubY2 + 16,
      });
      if (stubX + 120 > maxRightX) {
        maxRightX = stubX + 120;
      }
    });
  });

  const busW = maxRightX - BUS_START_X;

  // Build positioned subnets
  const positionedSubnets: PositionedSubnet[] = visibleSubnets.map((sub, i) => ({
    subnet: sub,
    index: i,
    busX: BUS_START_X,
    busY: busY[i],
    busW,
    busH: BUS_H,
    labelX: PAD_X,
    labelY: busY[i],
  }));

  // Build connectors between nodes and subnet buses
  const connectors: PositionedConnector[] = [];
  for (const [nodeID, atts] of nodeAttachments.entries()) {
    const pn = nodePosMap.get(nodeID);
    if (!pn) continue;

    atts.forEach((att, attIdx) => {
      const subIdx = att.subIdx;
      const label = att.member.Inferred
        ? "link"
        : opts.shortIP
          ? att.member.ShortIP || att.member.IP
          : att.member.IP || att.member.ShortIP;

      if (subIdx === pn.rowIndex) {
        // Stem from bus bottom down to node top
        const y1 = busY[subIdx] + BUS_H;
        const y2 = pn.y;
        connectors.push({
          id: `${nodeID}-${att.subnet.ID}`,
          nodeID,
          subnetID: att.subnet.ID,
          x1: pn.cx,
          y1,
          x2: pn.cx,
          y2,
          label,
          labelX: pn.cx + 10,
          labelY: y1 + (y2 - y1) * 0.56,
          dashed: att.member.Inferred,
          isBypass: false,
        });
      } else if (subIdx === pn.rowIndex + 1) {
        // Direct downward bridge from node bottom to adjacent lower bus top
        const y1 = pn.y + pn.h;
        const y2 = busY[subIdx];
        connectors.push({
          id: `${nodeID}-${att.subnet.ID}`,
          nodeID,
          subnetID: att.subnet.ID,
          x1: pn.cx,
          y1,
          x2: pn.cx,
          y2,
          label,
          labelX: pn.cx + 10,
          labelY: y1 + (y2 - y1) * 0.56,
          dashed: att.member.Inferred,
          isBypass: false,
        });
      } else {
        // Non-adjacent multi-hop bridge: route cleanly with distinct horizontal offsets per hop
        const hopIndex = attIdx - 1;
        const step = Math.ceil(hopIndex / 2) * 16;
        const offset = (hopIndex % 2 === 1 ? -1 : 1) * step;
        const x = pn.cx + offset;
        const y1 = pn.y + pn.h;
        const y2 = busY[subIdx];
        connectors.push({
          id: `${nodeID}-${att.subnet.ID}`,
          nodeID,
          subnetID: att.subnet.ID,
          x1: x,
          y1,
          x2: x,
          y2,
          label,
          labelX: x + 6,
          labelY: y2 - 8,
          dashed: true,
          isBypass: true,
        });
      }
    });
  }

  const totalHeight = Math.max(curY + PAD_BOTTOM, 260);
  const totalWidth = BUS_START_X + busW + PAD_X;

  return {
    width: totalWidth,
    height: totalHeight,
    title: model.Title || "Network Diagram",
    subnets: positionedSubnets,
    nodes: positionedNodes,
    connectors,
    collapsed: positionedCollapsed,
  };
}
