import type P5 from "p5";
import { GetDeviceCatalog, GetDeviceImage } from "../../wailsjs/go/main/App";

export interface DevicePortDef {
  id: string;
  label: string;
  aliases?: string[];
  type?: string;
  x: number;
  y: number;
  row?: string;
  coordinatesVerified?: boolean;
}

export interface DeviceCatalogItem {
  schemaVersion?: number;
  id: string;
  vendor: string;
  model: string;
  category?: string;
  rackUnits?: number;
  aspectRatio?: number;
  style?: {
    chassisColor?: string;
    bezelColor?: string;
    accentColor?: string;
    rackEars?: boolean;
    labelText?: string;
  };
  match?: {
    snmp?: {
      sysObjectIDs?: string[];
      entPhysicalModelName?: string[];
      sysDescr?: string[];
      minPorts?: number;
      maxPorts?: number;
    };
  };
  image?: {
    file?: string;
  };
  ports?: DevicePortDef[];
  source?: string;
  hasImage?: boolean;
}

export interface ResolvedPortSlot {
  port: any; // datastore.PortEnt
  def?: DevicePortDef;
  relX: number; // relative to net.X
  relY: number; // relative to net.Y
  anchorX: number; // line connection point relative to net.X
  anchorY: number; // line connection point relative to net.Y
  isAux: boolean;
  chipW?: number;
  chipH?: number;
}

export interface ResolvedLAGGroup {
  port: any; // datastore.PortEnt (IsLAG=true)
  memberSlots: ResolvedPortSlot[];
  minX: number;
  maxX: number;
  minY: number;
  maxY: number;
  anchorX: number;
  anchorY: number;
}

export interface DevicePanelLayout {
  model: DeviceCatalogItem | null;
  headerH: number;
  panelW: number;
  panelH: number;
  slotW: number;
  slotH: number;
  isTwoRow: boolean;
  auxH: number;
  totalW: number;
  totalH: number;
  slots: ResolvedPortSlot[];
  lagGroups: ResolvedLAGGroup[];
  auxSlots: ResolvedPortSlot[];
  portCoords: Map<string, { X: number; Y: number }>;
}

const deviceCatalogMap = new Map<string, DeviceCatalogItem>();
const deviceCatalogList: DeviceCatalogItem[] = [];
const deviceImageMap = new Map<string, any>();
const deviceImagePending = new Set<string>();
let catalogLoaded = false;

const portPrefixRules: [string, string][] = [
  ["twentyfivegigabitethernet", "twe"],
  ["twentyfivegige", "twe"],
  ["hundredgigabitethernet", "hu"],
  ["hundredgige", "hu"],
  ["fortygigabitethernet", "fo"],
  ["fortygige", "fo"],
  ["tengigabitethernet", "te"],
  ["tengige", "te"],
  ["xgigabitethernet", "te"],
  ["gigabitethernet", "gi"],
  ["fastethernet", "fa"],
  ["bridge-aggregation", "bagg"],
  ["route-aggregation", "ragg"],
  ["port-channel", "po"],
  ["portchannel", "po"],
  ["etherchannel", "po"],
  ["eth-trunk", "trunk"],
  ["ethernet", "eth"],
  ["management", "management"],
  ["xge", "te"],
  ["ge-", "gi"],
  ["xe-", "te"],
  ["et-", "eth"],
  ["ge", "gi"],
  ["fe", "fa"],
  ["gi", "gi"],
  ["te", "te"],
  ["fa", "fa"],
  ["po", "po"],
  ["ae", "ae"],
  ["bond", "bond"],
  ["eth", "eth"],
  ["lan", "lan"],
  ["wan", "wan"],
  ["vlan", "vlan"],
  ["swp", "swp"],
];

export const normalizePortName = (raw: string): string => {
  if (!raw) return "";
  let s = raw.trim().toLowerCase().replace(/^["']|["']$/g, "");
  s = s.replace(/\s+/g, "").replace(/_/g, "-");
  if (s.endsWith(".0") && !s.startsWith("vlan")) {
    s = s.slice(0, -2);
  }
  for (const [prefix, canon] of portPrefixRules) {
    if (s.startsWith(prefix)) {
      const rest = s.slice(prefix.length).replace(/^[-/:]+/, "");
      if (rest.length > 0 && rest[0] >= "0" && rest[0] <= "9") {
        return canon + rest;
      }
    }
  }
  return s;
};

const isLogicalPort = (p: any): boolean => {
  if (!p) return true;
  if (p.IsLAG) return true;
  const norm = normalizePortName(p.Name || "");
  if (!norm) return true;
  if (
    norm.startsWith("po") ||
    norm.startsWith("vlan") ||
    norm.startsWith("trunk") ||
    norm.startsWith("bagg") ||
    norm.startsWith("ragg") ||
    norm.startsWith("ae") ||
    norm.startsWith("bond")
  ) {
    return true;
  }
  if (norm.includes(".") && !norm.startsWith("port") && !norm.startsWith("lan")) {
    return true;
  }
  return false;
};

export const loadDeviceCatalogCache = async (force = false): Promise<DeviceCatalogItem[]> => {
  if (catalogLoaded && !force) {
    return deviceCatalogList;
  }
  try {
    const list: DeviceCatalogItem[] = (await GetDeviceCatalog()) || [];
    deviceCatalogMap.clear();
    deviceCatalogList.length = 0;
    for (const item of list) {
      if (item && item.id) {
        deviceCatalogMap.set(item.id, item);
        deviceCatalogList.push(item);
      }
    }
    catalogLoaded = true;
  } catch (e) {
    console.error("loadDeviceCatalogCache err:", e);
  }
  return deviceCatalogList;
};

export const invalidateDeviceImageCache = (
  modelId: string | null,
  releaseFn?: (img: any) => void
) => {
  if (modelId) {
    const prev = deviceImageMap.get(modelId);
    deviceImageMap.delete(modelId);
    deviceImagePending.delete(modelId);
    if (prev && releaseFn) {
      releaseFn(prev);
    }
    return;
  }
  for (const img of deviceImageMap.values()) {
    if (releaseFn) {
      releaseFn(img);
    }
  }
  deviceImageMap.clear();
  deviceImagePending.clear();
  catalogLoaded = false;
};

export const ensureDeviceImageLoaded = (
  p5: P5,
  model: DeviceCatalogItem | null,
  onLoaded: () => void
) => {
  if (!model || !model.hasImage || !model.id) {
    return;
  }
  if (deviceImageMap.has(model.id) || deviceImagePending.has(model.id)) {
    return;
  }
  deviceImagePending.add(model.id);
  GetDeviceImage(model.id)
    .then((dataUrl: string) => {
      deviceImagePending.delete(model.id);
      if (!dataUrl) {
        return;
      }
      p5.loadImage(
        dataUrl,
        (loaded) => {
          deviceImageMap.set(model.id, loaded);
          onLoaded();
        },
        () => {
          // ignore load failure, fall back to parametric panel
        }
      );
    })
    .catch(() => {
      deviceImagePending.delete(model.id);
    });
};

const jsRegexFromGoPattern = (pat: string): RegExp | null => {
  try {
    let flags = "";
    let body = pat;
    if (body.startsWith("(?i)")) {
      flags = "i";
      body = body.slice(4);
    }
    return new RegExp(body, flags);
  } catch {
    return null;
  }
};

export const resolveNetworkDeviceModel = (net: any): DeviceCatalogItem | null => {
  if (!net) return null;
  if (net.DeviceModelID && deviceCatalogMap.has(net.DeviceModelID)) {
    return deviceCatalogMap.get(net.DeviceModelID) || null;
  }
  // Auto-resolve from Descr + physical port count if DeviceModelID is empty
  const descr: string = net.Descr || "";
  if (!descr) return null;
  const physCount = (net.Ports || []).filter((p: any) => !isLogicalPort(p)).length;

  let best: DeviceCatalogItem | null = null;
  let bestScore = 0;

  for (const def of deviceCatalogList) {
    const snmp = def.match?.snmp;
    if (!snmp?.sysDescr || snmp.sysDescr.length === 0) continue;
    let score = 0;
    for (const pat of snmp.sysDescr) {
      const re = jsRegexFromGoPattern(pat);
      if (re && re.test(descr)) {
        score += 200;
        break;
      }
    }
    if (score === 0) continue;
    if (physCount > 0 && ((snmp.minPorts || 0) > 0 || (snmp.maxPorts || 0) > 0)) {
      const okMin = !snmp.minPorts || physCount >= snmp.minPorts;
      const okMax = !snmp.maxPorts || physCount <= snmp.maxPorts;
      score += okMin && okMax ? 60 : -80;
    }
    if (def.source === "user") {
      score += 5;
    }
    if (score > bestScore) {
      bestScore = score;
      best = def;
    }
  }
  return bestScore >= 100 ? best : null;
};

const matchPortDef = (port: any, defs: DevicePortDef[]): DevicePortDef | undefined => {
  if (!port || !defs || defs.length === 0) return undefined;
  // Try Name first, then ID (handles ifAlias names like "to-PC4" whose ID is "Ethernet3")
  const candidates: string[] = [];
  if (port.Name) candidates.push(String(port.Name));
  if (port.ID && String(port.ID) !== String(port.Name)) candidates.push(String(port.ID));

  for (const cand of candidates) {
    const rawLower = cand.trim().toLowerCase();
    const norm = normalizePortName(cand);
    for (const d of defs) {
      if (d.id.trim().toLowerCase() === rawLower || normalizePortName(d.id) === norm) {
        return d;
      }
      if (d.aliases) {
        for (const a of d.aliases) {
          if (a.trim().toLowerCase() === rawLower || normalizePortName(a) === norm) {
            return d;
          }
        }
      }
    }
  }
  return undefined;
};

const computeMinPortSpacing = (xs: number[], panelW: number): number => {
  if (xs.length < 2) return panelW * 0.14;
  const sorted = [...xs].sort((a, b) => a - b);
  let minDx = panelW;
  for (let i = 1; i < sorted.length; i++) {
    const dx = (sorted[i] - sorted[i - 1]) * panelW;
    if (dx > 2 && dx < minDx) {
      minDx = dx;
    }
  }
  return minDx;
};

export const computeDevicePanelLayout = (net: any): DevicePanelLayout => {
  const model = resolveNetworkDeviceModel(net);
  const headerH = 24;
  const rawW = Number(net.ImageWidth) || 480;
  const panelW = Math.max(240, Math.min(1200, rawW));
  const loadedImg = model?.id ? deviceImageMap.get(model.id) : undefined;
  const hasRealImage = Boolean(model?.hasImage);
  const aspect =
    loadedImg && loadedImg.width > 0 && loadedImg.height > 0
      ? loadedImg.width / loadedImg.height
      : model?.aspectRatio && model.aspectRatio > 0
        ? model.aspectRatio
        : 8.0;

  const ports: any[] = net.Ports || [];
  const hasModelPorts = Boolean(model && model.ports && model.ports.length > 0);
  const isTwoRow = hasModelPorts
    ? Boolean(
        model!.ports!.some((d) => d.row === "top") &&
          model!.ports!.some((d) => d.row === "bottom")
      )
    : ports.filter((p) => !isLogicalPort(p)).length > 12;

  const minPanelH = hasRealImage ? 40 : isTwoRow ? 96 : 86;
  const panelH = Math.max(minPanelH, Math.round(panelW / aspect));

  let slotW = 28;
  let slotH = 24;
  if (hasModelPorts) {
    const minDx = computeMinPortSpacing(
      model!.ports!.map((d) => d.x),
      panelW
    );
    if (isTwoRow) {
      slotW = Math.max(10, Math.min(26, Math.floor(minDx * 0.78)));
      slotH = Math.max(12, Math.min(24, Math.floor(panelH * 0.28)));
    } else {
      slotW = Math.max(20, Math.min(34, Math.floor(minDx * 0.74)));
      slotH = Math.max(20, Math.min(30, Math.floor(panelH * 0.38)));
    }
  } else {
    const physCount = Math.max(1, ports.filter((p) => !isLogicalPort(p)).length);
    const cols = isTwoRow ? Math.ceil(physCount / 2) : physCount;
    const minDx = (panelW * 0.76) / Math.max(1, cols);
    if (isTwoRow) {
      slotW = Math.max(10, Math.min(26, Math.floor(minDx * 0.78)));
      slotH = Math.max(12, Math.min(24, Math.floor(panelH * 0.28)));
    } else {
      slotW = Math.max(20, Math.min(34, Math.floor(minDx * 0.74)));
      slotH = Math.max(20, Math.min(30, Math.floor(panelH * 0.38)));
    }
  }

  const slots: ResolvedPortSlot[] = [];
  const auxPorts: any[] = [];
  const portCoords = new Map<string, { X: number; Y: number }>();

  if (hasModelPorts) {
    const useCenterAnchor = Boolean(model?.hasImage);
    const usedDefIds = new Set<string>();
    const unmatchedPhys: any[] = [];
    for (const p of ports) {
      const def = matchPortDef(p, model!.ports!);
      if (def && !usedDefIds.has(def.id)) {
        usedDefIds.add(def.id);
        const relX = def.x * panelW;
        const relY = headerH + def.y * panelH;
        const anchorX = relX;
        const anchorY = useCenterAnchor
          ? relY
          : isTwoRow && def.row === "top"
            ? relY - slotH / 2
            : relY + slotH / 2;
        slots.push({ port: p, def, relX, relY, anchorX, anchorY, isAux: false });
        if (p.ID) {
          portCoords.set(p.ID, { X: net.X + anchorX, Y: net.Y + anchorY });
        }
      } else if (!isLogicalPort(p)) {
        unmatchedPhys.push(p);
      } else {
        auxPorts.push(p);
      }
    }
    // If NO physical ports matched by name (e.g. testing another model's photo/template),
    // fall back to positional assignment onto the model's defined slots in order.
    if (slots.length === 0 && unmatchedPhys.length > 0) {
      const defs = model!.ports!;
      for (let i = 0; i < unmatchedPhys.length; i++) {
        const p = unmatchedPhys[i];
        if (i < defs.length) {
          const def = defs[i];
          const relX = def.x * panelW;
          const relY = headerH + def.y * panelH;
          const anchorX = relX;
          const anchorY = useCenterAnchor
            ? relY
            : isTwoRow && def.row === "top"
              ? relY - slotH / 2
              : relY + slotH / 2;
          slots.push({ port: p, def, relX, relY, anchorX, anchorY, isAux: false });
          if (p.ID) {
            portCoords.set(p.ID, { X: net.X + anchorX, Y: net.Y + anchorY });
          }
        } else {
          auxPorts.push(p);
        }
      }
    } else {
      auxPorts.push(...unmatchedPhys);
    }
  } else {
    // Generic 1U fallback: distribute physical ports evenly inside the chassis
    const physPorts: any[] = [];
    for (const p of ports) {
      if (isLogicalPort(p)) {
        auxPorts.push(p);
      } else {
        physPorts.push(p);
      }
    }
    const count = physPorts.length;
    const rows = isTwoRow ? 2 : 1;
    const cols = Math.max(1, Math.ceil(count / rows));
    const leftPad = panelW * 0.22;
    const rightPad = panelW * 0.08;
    const usableW = Math.max(40, panelW - leftPad - rightPad);
    for (let i = 0; i < count; i++) {
      const p = physPorts[i];
      const col = rows === 2 ? Math.floor(i / 2) : i;
      const row = rows === 2 ? i % 2 : 0;
      const fracX = cols === 1 ? 0.5 : col / (cols - 1);
      const relX = leftPad + fracX * usableW;
      const relY = headerH + (rows === 2 ? (row === 0 ? 0.34 : 0.68) : 0.48) * panelH;
      const isSfp = /sfp|xe|te|eth/i.test(p.Name || "") && !/gigabit/i.test(p.Name || "");
      const anchorX = relX;
      const anchorY =
        rows === 2 && row === 0 ? relY - slotH / 2 : relY + slotH / 2;
      slots.push({
        port: p,
        def: {
          id: p.Name || String(i + 1),
          label: shortPortLabel(p.Name || String(i + 1)),
          type: isSfp ? "1000base-x-sfp" : "1000base-t",
          x: relX / panelW,
          y: (relY - headerH) / panelH,
          row: row === 0 && rows === 2 ? "top" : "bottom",
        },
        relX,
        relY,
        anchorX,
        anchorY,
        isAux: false,
      });
      if (p.ID) {
        portCoords.set(p.ID, { X: net.X + anchorX, Y: net.Y + anchorY });
      }
    }
  }

  // Map LAG ports onto their physical member slots when possible
  const lagGroups: ResolvedLAGGroup[] = [];
  const remainingAuxPorts: any[] = [];
  const findMemberSlot = (memberName: string): ResolvedPortSlot | undefined => {
    const rawLower = memberName.trim().toLowerCase();
    const norm = normalizePortName(memberName);
    return slots.find((s) => {
      const candidates = [s.port?.Name, s.port?.ID, s.def?.id, ...(s.def?.aliases || [])];
      return candidates.some(
        (c) =>
          c &&
          (String(c).trim().toLowerCase() === rawLower ||
            normalizePortName(String(c)) === norm)
      );
    });
  };

  for (const p of auxPorts) {
    if (p.IsLAG && Array.isArray(p.LAGMembers) && p.LAGMembers.length > 0) {
      const matchedMembers: ResolvedPortSlot[] = [];
      for (const m of p.LAGMembers) {
        const ms = findMemberSlot(String(m));
        if (ms && !matchedMembers.includes(ms)) {
          matchedMembers.push(ms);
        }
      }
      if (matchedMembers.length > 0) {
        let minX = Infinity;
        let maxX = -Infinity;
        let minY = Infinity;
        let maxY = -Infinity;
        for (const ms of matchedMembers) {
          if (ms.relX < minX) minX = ms.relX;
          if (ms.relX > maxX) maxX = ms.relX;
          if (ms.relY < minY) minY = ms.relY;
          if (ms.relY > maxY) maxY = ms.relY;
        }
        const anchorX = (minX + maxX) / 2;
        const anchorY = maxY + slotH / 2 + 23;
        lagGroups.push({
          port: p,
          memberSlots: matchedMembers,
          minX,
          maxX,
          minY,
          maxY,
          anchorX,
          anchorY,
        });
        if (p.ID) {
          portCoords.set(p.ID, { X: net.X + anchorX, Y: net.Y + anchorY });
        }
        continue;
      }
    }
    remainingAuxPorts.push(p);
  }

  // Auxiliary / logical port strip below the chassis
  const auxSlots: ResolvedPortSlot[] = [];
  let auxH = 0;
  if (remainingAuxPorts.length > 0) {
    const chipH = 22;
    const gap = 8;
    let curX = 10;
    let curRow = 0;
    for (const p of remainingAuxPorts) {
      const label = shortPortLabel(p.Name || p.ID || "port");
      const chipW = Math.max(54, Math.min(110, label.length * 7 + 26));
      if (curX + chipW > panelW - 10 && curX > 10) {
        curX = 10;
        curRow++;
      }
      const relX = curX + chipW / 2;
      const relY = headerH + panelH + 6 + curRow * (chipH + 6) + chipH / 2;
      // Anchor at the bottom edge of the chip so lines never cover the chip text
      const anchorX = relX;
      const anchorY = relY + chipH / 2;
      auxSlots.push({
        port: p,
        relX,
        relY,
        anchorX,
        anchorY,
        isAux: true,
        chipW,
        chipH,
      });
      if (p.ID) {
        portCoords.set(p.ID, { X: net.X + anchorX, Y: net.Y + anchorY });
      }
      curX += chipW + gap;
    }
    auxH = 10 + (curRow + 1) * (chipH + 6);
  }

  const totalH = headerH + panelH + (auxH > 0 ? auxH + 4 : 4);
  return {
    model,
    headerH,
    panelW,
    panelH,
    slotW,
    slotH,
    isTwoRow,
    auxH,
    totalW: panelW,
    totalH,
    slots,
    lagGroups,
    auxSlots,
    portCoords,
  };
};

export const shortPortLabel = (name: string): string => {
  if (!name) return "";
  let s = name.trim();
  const replacements: [RegExp, string][] = [
    [/^TwentyFiveGigabitEthernet/i, "Twe"],
    [/^HundredGigabitEthernet/i, "Hu"],
    [/^FortyGigabitEthernet/i, "Fo"],
    [/^TenGigabitEthernet/i, "Te"],
    [/^GigabitEthernet/i, "Gi"],
    [/^FastEthernet/i, "Fa"],
    [/^Port-?[Cc]hannel/i, "Po"],
    [/^Ethernet/i, "Et"],
    [/^Management/i, "Mgmt"],
  ];
  for (const [re, abbr] of replacements) {
    if (re.test(s)) {
      s = s.replace(re, abbr);
      break;
    }
  }
  if (s.length > 10) {
    return s.slice(0, 9) + "…";
  }
  return s;
};

export const hitTestDevicePanelPort = (
  net: any,
  mx: number,
  my: number
): ResolvedPortSlot | null => {
  if (!net || net.DisplayMode !== "device") return null;
  const layout = computeDevicePanelLayout(net);
  const lx = mx - net.X;
  const ly = my - net.Y;
  if (lx < 0 || lx > layout.totalW || ly < 0 || ly > layout.totalH) {
    return null;
  }
  for (const s of layout.slots) {
    const hw = Math.max(12, layout.slotW / 2 + 2);
    const hh = Math.max(12, layout.slotH / 2 + 2);
    if (lx >= s.relX - hw && lx <= s.relX + hw && ly >= s.relY - hh && ly <= s.relY + hh) {
      return s;
    }
  }
  for (const lg of layout.lagGroups) {
    const by2 = lg.maxY + layout.slotH / 2 + 17;
    if (Math.abs(lx - lg.anchorX) <= 22 && Math.abs(ly - by2) <= 9) {
      return {
        port: lg.port,
        relX: lg.anchorX,
        relY: by2,
        anchorX: lg.anchorX,
        anchorY: lg.anchorY,
        isAux: false,
      };
    }
  }
  for (const s of layout.auxSlots) {
    const hw = (s.chipW || 48) / 2;
    const hh = (s.chipH || 18) / 2;
    if (lx >= s.relX - hw && lx <= s.relX + hw && ly >= s.relY - hh && ly <= s.relY + hh) {
      return s;
    }
  }
  return null;
};

const drawParametricChassis = (
  p5: P5,
  net: any,
  layout: DevicePanelLayout,
  scale: number
) => {
  const { headerH, panelW, panelH, model } = layout;
  const style = model?.style || {};
  const chassisColor = style.chassisColor || "#262c36";
  const bezelColor = style.bezelColor || "#161a21";
  const accentColor = style.accentColor || "#0ea5e9";
  const rackEars = style.rackEars !== undefined ? style.rackEars : true;
  const labelText = style.labelText || model?.model || "1U Switch";

  const earW = rackEars ? Math.max(10, Math.min(18, panelW * 0.032)) : 0;

  // Rack ears
  if (rackEars) {
    p5.fill("#3b4252");
    p5.stroke("#1e232b");
    p5.strokeWeight(1);
    p5.rect(0, headerH + 2, earW, panelH - 4, 2);
    p5.rect(panelW - earW, headerH + 2, earW, panelH - 4, 2);
    // Mounting screw holes
    p5.fill("#0f1318");
    p5.noStroke();
    const holeR = Math.max(2.5, Math.min(4, panelH * 0.07));
    p5.circle(earW / 2, headerH + panelH * 0.28, holeR);
    p5.circle(earW / 2, headerH + panelH * 0.72, holeR);
    p5.circle(panelW - earW / 2, headerH + panelH * 0.28, holeR);
    p5.circle(panelW - earW / 2, headerH + panelH * 0.72, holeR);
  }

  // Main chassis body
  const bodyX = earW;
  const bodyW = panelW - earW * 2;
  p5.fill(chassisColor);
  p5.stroke("#475569");
  p5.strokeWeight(1);
  p5.rect(bodyX, headerH, bodyW, panelH, 3);

  // Top highlight strip (metallic sheen)
  p5.noStroke();
  p5.fill("rgba(255,255,255,0.07)");
  p5.rect(bodyX + 1, headerH + 1, bodyW - 2, Math.max(3, panelH * 0.14), 2);

  // Accent bar on left
  p5.fill(accentColor);
  p5.rect(bodyX + 3, headerH + 4, 3, panelH - 8, 1);

  // Inner dark faceplate bezel
  const bezelX = bodyX + 10;
  const bezelW = bodyW - 14;
  p5.fill(bezelColor);
  p5.rect(bezelX, headerH + 4, bezelW, panelH - 8, 2);

  // Power / system status LED on left side
  const ledX = bezelX + 10;
  const ledY = headerH + panelH * 0.36;
  p5.fill(net.Error ? "#ef4444" : "#22c55e");
  p5.circle(ledX, ledY, 5);
  p5.fill("#38bdf8");
  p5.circle(ledX, headerH + panelH * 0.64, 4);

  // Model label (plain text, no vendor logos) - constrain width so it never overlaps leftmost port
  if (scale >= 0.45) {
    const firstPortLeft =
      layout.slots.length > 0
        ? Math.min(...layout.slots.map((s) => s.relX - layout.slotW / 2))
        : panelW * 0.24;
    const labelStartX = ledX + 8;
    const availW = firstPortLeft - labelStartX - 6;
    if (availW >= 24) {
      let sz = Math.max(8, Math.min(10, panelH * 0.14));
      p5.textSize(sz);
      while (sz > 7 && p5.textWidth(labelText) > availW) {
        sz -= 0.5;
        p5.textSize(sz);
      }
      p5.fill("#cbd5e1");
      p5.textAlign(p5.LEFT, p5.CENTER);
      p5.text(labelText, labelStartX, headerH + panelH * 0.5);
    }
  }

  // Draw unoccupied/defined port receptacles from catalog so the chassis looks complete
  const defs = model?.ports || [];
  const { slotW, slotH } = layout;

  for (const d of defs) {
    const cx = d.x * panelW;
    const cy = headerH + d.y * panelH;
    drawPortReceptacle(p5, cx, cy, slotW, slotH, d.type || "1000base-t");
  }
  // Also draw receptacles for fallback slots when no catalog model is matched
  if (defs.length === 0) {
    for (const s of layout.slots) {
      drawPortReceptacle(p5, s.relX, s.relY, slotW, slotH, s.def?.type || "1000base-t");
    }
  }
};

const drawPortReceptacle = (
  p5: P5,
  cx: number,
  cy: number,
  w: number,
  h: number,
  portType: string
) => {
  const isSfp = portType.toLowerCase().includes("sfp") || portType.toLowerCase().includes("qsfp");
  p5.push();
  p5.rectMode(p5.CENTER);
  if (isSfp) {
    // Metallic SFP cage
    p5.fill("#0b1120");
    p5.stroke("#94a3b8");
    p5.strokeWeight(1.2);
    p5.rect(cx, cy, w + 2, h, 2);
    p5.noStroke();
    p5.fill("#334155");
    p5.rect(cx, cy - h * 0.25, w - 3, 2.5);
    p5.fill("#1e293b");
    p5.rect(cx, cy + h * 0.12, w - 4, h * 0.42);
  } else {
    // Realistic RJ45 jack with top tab notch and gold pins
    p5.fill("#090d16");
    p5.stroke("#64748b");
    p5.strokeWeight(1.2);
    p5.rect(cx, cy, w, h, 2);
    // Inner dark cavity
    p5.noStroke();
    p5.fill("#020617");
    p5.rect(cx, cy + h * 0.06, w * 0.72, h * 0.62, 1);
    // Top latch notch
    p5.rect(cx, cy - h * 0.30, w * 0.34, h * 0.22);
    // Gold contact pins at bottom
    p5.fill("#eab308");
    const pinCount = Math.max(4, Math.min(8, Math.floor(w / 3.5)));
    const pinSpan = w * 0.56;
    const pinStart = cx - pinSpan / 2;
    for (let i = 0; i < pinCount; i++) {
      const px = pinStart + (pinCount > 1 ? (i * pinSpan) / (pinCount - 1) : 0);
      p5.rect(px, cy + h * 0.28, 1.2, h * 0.18);
    }
  }
  p5.pop();
};

export const drawDevicePanelNetwork = (
  p5: P5,
  net: any,
  isSelected: boolean,
  scale: number,
  fontSize: number,
  hoveredPortId: string,
  hasPortlessLine: boolean,
  onImageLoaded: () => void
) => {
  const layout = computeDevicePanelLayout(net);
  const { model, headerH, panelW, panelH, totalW, totalH, slots, auxSlots } = layout;

  if (model && model.hasImage) {
    ensureDeviceImageLoaded(p5, model, onImageLoaded);
  }
  const img = model?.id ? deviceImageMap.get(model.id) : undefined;

  p5.push();
  p5.translate(net.X, net.Y);

  // Outer card background
  if (isSelected) {
    p5.stroke("#3b82f6");
    p5.strokeWeight(2);
  } else if (net.Error) {
    p5.stroke("#ef4444");
    p5.strokeWeight(1.5);
  } else {
    p5.stroke("#475569");
    p5.strokeWeight(1);
  }
  p5.fill("rgba(15, 23, 42, 0.92)");
  p5.rect(0, 0, totalW, totalH, 4);

  // Header bar (node name + model tag + lock indicator)
  p5.noStroke();
  p5.fill("rgba(30, 41, 59, 0.95)");
  p5.rect(1, 1, totalW - 2, headerH - 1, 3, 3, 0, 0);

  p5.textFont("Roboto");
  p5.textSize(Math.max(10, Math.min(13, fontSize)));
  p5.textAlign(p5.LEFT, p5.CENTER);
  p5.fill("#f1f5f9");
  p5.text(net.Name || net.IP || "Network", 8, headerH / 2);

  if (model && scale >= 0.5) {
    p5.textSize(9);
    p5.textAlign(p5.RIGHT, p5.CENTER);
    p5.fill("#94a3b8");
    const rightOffset = net.PosLocked ? 22 : 8;
    p5.text(`${model.vendor} ${model.model}`, totalW - rightOffset, headerH / 2);
  }
  if (net.PosLocked) {
    p5.fill("#f59e0b");
    p5.circle(totalW - 10, headerH / 2, 7);
  }

  // Device faceplate: custom/bundled image or parametric 1U chassis
  if (img && img.width > 0) {
    p5.image(img, 0, headerH, panelW, panelH);
  } else {
    drawParametricChassis(p5, net, layout, scale);
  }

  // Error message overlay if no ports yet
  if (!net.Ports || net.Ports.length === 0) {
    p5.noStroke();
    p5.textAlign(p5.CENTER, p5.CENTER);
    p5.textSize(10);
    p5.fill(net.Error ? "#f87171" : "#4ade80");
    p5.text(
      net.Error || "Checking network ports...",
      panelW / 2,
      headerH + panelH / 2
    );
  }

  // Port status LEDs + labels over physical slots
  const { slotW, slotH, isTwoRow } = layout;
  const hasCustomImage = Boolean(img && img.width > 0);
  for (const s of slots) {
    const isUp = s.port.State === "up";
    const isUnknown = s.port.State === "unknown";
    const isHovered = hoveredPortId !== "" && s.port.ID === hoveredPortId;

    p5.push();
    p5.rectMode(p5.CENTER);
    if (isHovered) {
      p5.noFill();
      p5.stroke("#fbbf24");
      p5.strokeWeight(2);
      p5.rect(s.relX, s.relY, slotW + 6, slotH + 6, 3);
    } else if (!hasCustomImage && isUp) {
      p5.noFill();
      p5.stroke("rgba(34, 197, 94, 0.75)");
      p5.strokeWeight(1.5);
      p5.rect(s.relX, s.relY, slotW + 1, slotH + 1, 2);
    }

    // LED indicator (corner LED on parametric jack, center LED on photo)
    const ledX = hasCustomImage ? s.relX : s.relX - slotW * 0.30;
    const ledY = hasCustomImage ? s.relY : s.relY - slotH * 0.30;
    p5.noStroke();
    if (isUp) {
      p5.fill("rgba(34, 197, 94, 0.35)");
      p5.circle(ledX, ledY, hasCustomImage ? 13 : 10);
      p5.fill("#22c55e");
    } else if (isUnknown) {
      p5.fill("#64748b");
    } else {
      p5.fill("#475569");
    }
    p5.circle(ledX, ledY, hasCustomImage ? 6.5 : 5);

    // LOD port label (hide crowded 48-port labels when zoomed out)
    const minLabelScale = isTwoRow && slotW < 15 ? 0.75 : 0.5;
    if (scale >= minLabelScale) {
      p5.fill("#e2e8f0");
      p5.textSize(isTwoRow ? (slotW < 15 ? 6.5 : 8) : 9);
      const lbl = s.def?.label || shortPortLabel(s.port.Name);
      if (isTwoRow && s.def?.row === "top") {
        p5.textAlign(p5.CENTER, p5.BOTTOM);
        p5.text(lbl, s.relX, s.relY - slotH / 2 - 2);
      } else {
        p5.textAlign(p5.CENTER, p5.TOP);
        p5.text(lbl, s.relX, s.relY + slotH / 2 + 3);
      }
    }
    p5.pop();
  }

  // Draw LAG group brackets binding physical member ports together
  for (const lg of layout.lagGroups) {
    const isUp = lg.port.State === "up";
    const bx1 = lg.minX - slotW / 2 - 4;
    const bx2 = lg.maxX + slotW / 2 + 4;
    const by1 = lg.minY - slotH / 2 - 4;
    const by2 = lg.maxY + slotH / 2 + 17;
    p5.push();
    p5.noFill();
    p5.stroke(isUp ? "rgba(56, 189, 248, 0.85)" : "rgba(148, 163, 184, 0.6)");
    p5.strokeWeight(1.5);
    p5.rect(bx1, by1, bx2 - bx1, by2 - by1, 4);

    // Small LAG badge at bottom-center anchor
    const badgeLabel = shortPortLabel(lg.port.Name || "LAG");
    const bw = Math.max(28, badgeLabel.length * 6 + 10);
    const bh = 13;
    p5.rectMode(p5.CENTER);
    p5.fill("#0c4a6e");
    p5.stroke(isUp ? "#22c55e" : "#64748b");
    p5.strokeWeight(1);
    p5.rect(lg.anchorX, by2, bw, bh, 6);
    p5.noStroke();
    p5.fill("#f0f9ff");
    p5.textSize(8);
    p5.textAlign(p5.CENTER, p5.CENTER);
    p5.text(badgeLabel, lg.anchorX, by2);
    p5.pop();
  }

  // Auxiliary / logical port strip (LAG, subinterfaces, alias-named ports)
  if (auxSlots.length > 0) {
    p5.noStroke();
    p5.fill("rgba(15, 23, 42, 0.85)");
    p5.rect(1, headerH + panelH, totalW - 2, layout.auxH + 3, 0, 0, 3, 3);
    p5.stroke("rgba(71, 85, 105, 0.5)");
    p5.line(4, headerH + panelH + 1, totalW - 4, headerH + panelH + 1);

    for (const s of auxSlots) {
      const cw = s.chipW || 56;
      const ch = s.chipH || 22;
      const isUp = s.port.State === "up";
      const isHovered = hoveredPortId !== "" && s.port.ID === hoveredPortId;
      p5.push();
      p5.rectMode(p5.CENTER);
      p5.fill(s.port.IsLAG ? "rgba(30, 58, 138, 0.8)" : "rgba(30, 41, 59, 0.92)");
      p5.stroke(isHovered ? "#fbbf24" : isUp ? "#22c55e" : "#475569");
      p5.strokeWeight(isHovered ? 1.5 : 1);
      p5.rect(s.relX, s.relY, cw, ch, 11);

      p5.noStroke();
      p5.fill(isUp ? "#22c55e" : "#64748b");
      p5.circle(s.relX - cw / 2 + 9, s.relY, 5.5);

      if (scale >= 0.45) {
        p5.fill("#f1f5f9");
        p5.textSize(9);
        p5.textAlign(p5.LEFT, p5.CENTER);
        p5.text(shortPortLabel(s.port.Name || s.port.ID), s.relX - cw / 2 + 16, s.relY);
      }
      p5.pop();
    }
  }

  // L3 / portless line connector terminal on bottom-center border
  if (hasPortlessLine) {
    const tx = totalW / 2;
    const ty = totalH;
    p5.push();
    p5.fill("#0f172a");
    p5.stroke("#22c55e");
    p5.strokeWeight(1.5);
    p5.circle(tx, ty, 9);
    p5.noStroke();
    p5.fill("#22c55e");
    p5.circle(tx, ty, 4);
    p5.pop();
  }

  p5.textAlign(p5.LEFT, p5.BASELINE);
  p5.pop();
};

export const drawHoveredPortTooltip = (
  p5: P5,
  net: any,
  slot: ResolvedPortSlot
) => {
  if (!net || !slot) return;
  const p = slot.port;
  const lines: string[] = [];
  lines.push(`${p.Name || p.ID} (${(p.State || "unknown").toUpperCase()})`);
  if (p.IsLAG && p.LAGMembers && p.LAGMembers.length > 0) {
    lines.push(`LAG: ${p.LAGMembers.join(", ")}`);
  }
  if (p.VLAN > 0) {
    lines.push(`VLAN: ${p.VLAN}`);
  }
  if (slot.def?.type) {
    lines.push(`Type: ${slot.def.type}`);
  }

  p5.push();
  p5.textSize(10);
  let maxW = 0;
  for (const l of lines) {
    maxW = Math.max(maxW, p5.textWidth(l));
  }
  const padX = 8;
  const padY = 6;
  const lineH = 14;
  const boxW = maxW + padX * 2;
  const boxH = lines.length * lineH + padY * 2;
  const tx = net.X + slot.relX + 12;
  const ty = Math.max(4, net.Y + slot.relY - boxH - 8);

  p5.fill("rgba(15, 23, 42, 0.95)");
  p5.stroke("#fbbf24");
  p5.strokeWeight(1);
  p5.rect(tx, ty, boxW, boxH, 4);

  p5.noStroke();
  p5.fill("#f8fafc");
  p5.textAlign(p5.LEFT, p5.TOP);
  for (let i = 0; i < lines.length; i++) {
    p5.text(lines[i], tx + padX, ty + padY + i * lineH);
  }
  p5.pop();
};
