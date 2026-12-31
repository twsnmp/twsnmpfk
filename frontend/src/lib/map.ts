import P5 from "p5";
import { getIconCode, getStateColor, formatLineDisplayInfo } from "./common";
import {
  GetSettings,
  GetNodes,
  GetLines,
  GetDrawItems,
  GetBackImage,
  UpdateDrawItemPos,
  UpdateDrawItem,
  UpdateNodePos,
  GetImage,
  GetMapConf,
  GetNotifyConf,
  GetNetworks,
  UpdateNetworkPos,
  GetImageIcon,
} from "../../wailsjs/go/main/App";
import { gauge, line, bar, kpi } from "./chart/drawitem";
import port from "../assets/images/port.png";
import {
  loadDeviceCatalogCache,
  invalidateDeviceImageCache,
  computeDevicePanelLayout,
  drawDevicePanelNetwork,
  hitTestDevicePanelPort,
  drawHoveredPortTooltip,
  type ResolvedPortSlot,
} from "./devicePanel";

let mapSizeX = window.screen.width > 4000 ? 5000 : 2500;
let mapSizeY = 5000;
let mapRedraw = true;
let readOnly = false;
let settingsLock = false;

let mapCallBack: any = undefined;

let nodes: any = {};
let lines: any = [];
let items: any = {};
let networks: any = {};
let backImage: datastore.BackImageEnt = {
  X: 0,
  Y: 0,
  Width: 0,
  Height: 0,
  Path: "",
};

let _backImage: any = undefined;

let fontSize = 12;
let iconSize = 32;

const selectedNodes: any = [];
const selectedDrawItems: any = [];
let selectedNetwork = "";

const imageMap = new Map();
const drawItemRenderCache = new Map<string, string>();
let mapState = 0;
let editDrawItems = false;
let showNodeInfo = false;
let hoveredLineId = "";
let hoveredDevicePort: { netId: string; slot: ResolvedPortSlot } | null = null;

let _mapP5: P5 | undefined = undefined;
let mapLoopPaused = false;
let beepHigh: any = undefined;
let beepLow: any = undefined;
let scale = 1.0;
let mapConf: any = undefined;
let portImage: any = undefined;

const releaseP5Image = (img: any) => {
  if (img && img.canvas) {
    img.canvas.width = 0;
    img.canvas.height = 0;
  }
};

const updateDrawItemImage = (
  key: string,
  cacheKey: string,
  renderUrl: () => string
) => {
  if (!_mapP5) {
    return;
  }
  if (drawItemRenderCache.get(key) === cacheKey && imageMap.has(key)) {
    return;
  }
  drawItemRenderCache.set(key, cacheKey);
  const dataUrl = renderUrl();
  const img = _mapP5.loadImage(dataUrl, (loaded) => {
    if (!_mapP5) {
      releaseP5Image(loaded);
      return;
    }
    const prev = imageMap.get(key);
    imageMap.set(key, loaded);
    if (prev && prev !== loaded) {
      releaseP5Image(prev);
    }
    mapRedraw = true;
  });
  if (!imageMap.has(key)) {
    imageMap.set(key, img);
  }
};

export const initMAP = async (div: HTMLElement, cb: any) => {
  const settings = await GetSettings();
  const notifyConf = await GetNotifyConf();
  mapConf = await GetMapConf();
  switch (mapConf.MapSize) {
    case 1:
      mapSizeX = 2894;
      mapSizeY = 4093;
      break;
    case 2:
      mapSizeX = 4093;
      mapSizeY = 2894;
      break;
    default:
      // Auto
      mapSizeX = window.screen.width > 4000 ? 5000 : 2500;
      mapSizeY = 5000;
  }
  beepHigh = notifyConf.BeepHigh;
  beepLow = notifyConf.BeepLow;

  mapCallBack = cb;
  settingsLock = settings.Lock != "";
  readOnly = settingsLock;
  mapRedraw = false;
  if (_mapP5 != undefined) {
    return;
  }
  mapLoopPaused = false;
  div.oncontextmenu = (e) => {
    e.preventDefault();
  };
  _mapP5 = new P5(mapMain, div);
};

let lastBackImagePath = "";

export const updateMAP = async () => {
  if (!_mapP5) {
    return;
  }
  try {
    const dark = isDark();
    if (!mapConf) {
      mapConf = await GetMapConf();
    }
  const z = mapConf.IconSize || 3;
  iconSize = 8 + z * 8;
  fontSize = 6 + z * 2;
  nodes = await GetNodes();
  lines = await GetLines();
  items = (await GetDrawItems()) || {};
  networks = (await GetNetworks()) || {};
  await loadDeviceCatalogCache();
  backImage = await GetBackImage();
  if (!portImage) {
    portImage = _mapP5.loadImage(port);
  }
  if (backImage.Path != lastBackImagePath) {
    if (backImage.Path) {
      const img = _mapP5.loadImage(await GetImage(backImage.Path));
      if (img) {
        _backImage = img;
      }
    } else {
      _backImage = null;
    }
    lastBackImagePath = backImage.Path;
  }
  _setMapState();
  _checkBeep();
  const backColor = dark
    ? _mapP5.color(23).toString()
    : _mapP5.color(252).toString();
  for (const k in nodes) {
    const icon = nodes[k].Image;
    if (icon && !imageMap.has(icon)) {
      const img = _mapP5.loadImage(await GetImageIcon(icon));
      if (img) {
        imageMap.set(icon, img);
      }
    }
  }
  for (const key of drawItemRenderCache.keys()) {
    const it = items[key];
    if (!it || (it.Type !== 6 && it.Type !== 7 && it.Type !== 8 && it.Type !== 11)) {
      drawItemRenderCache.delete(key);
      const old = imageMap.get(key);
      imageMap.delete(key);
      releaseP5Image(old);
    }
  }
  for (const k in items) {
    switch (items[k].Type) {
      case 3:
        if (!imageMap.has(items[k].ID)) {
          const img = _mapP5.loadImage(await GetImage(items[k].Path));
          if (img) {
            imageMap.set(items[k].ID, img);
          }
        }
        break;
      case 2:
      case 4:
        if (items[k].Text.length == 0) {
          items[k].Text = "Empty Draw Item";
        }
        items[k].W = items[k].Size * items[k].Text.length;
        items[k].H = items[k].Size;
        if (!dark) {
          items[k].Color = items[k].Color != "#eee" ? items[k].Color : "#333";
        }
        break;
      case 5: {
        const size = items[k].Size || 16;
        items[k].Size = size;
        items[k].H = size * 10;
        items[k].W = size * 10;
        if (items[k].Value < 0.001) {
          items[k].Value = 0.0;
        }
        break;
      }
      case 6: { // New Gauge
        items[k].W = items[k].H;
        const text = items[k].Text || "";
        const val = items[k].Value || 0;
        const cacheKey = JSON.stringify([6, text, val, backColor]);
        updateDrawItemImage(k, cacheKey, () => gauge(text, val, backColor));
        break;
      }
      case 7: { // Bar
        items[k].W = items[k].H * 4;
        const text = items[k].Text || "";
        const color = items[k].Color || "white";
        const val = items[k].Value || 0;
        const cacheKey = JSON.stringify([7, text, color, val, backColor]);
        updateDrawItemImage(k, cacheKey, () => bar(text, color, val, backColor));
        break;
      }
      case 8: { // Line
        items[k].W = items[k].H * 4;
        const text = items[k].Text || "";
        const color = items[k].Color || "white";
        const values = items[k].Values || [];
        const cacheKey = JSON.stringify([8, text, color, values, backColor]);
        updateDrawItemImage(k, cacheKey, () => line(text, color, values, backColor));
        break;
      }
      case 11: { // KPI Card
        const kpiW = items[k].W > 0 ? items[k].W : (items[k].Size ? items[k].Size * 16 : 220);
        const kpiH = items[k].H > 0 ? items[k].H : (items[k].Size ? items[k].Size * 6 : 84);
        items[k].W = kpiW;
        items[k].H = kpiH;
        let title = items[k].Text || "";
        if (title.includes("\t")) {
          title = title.split("\t")[0];
        }
        let text = (items[k] as any).FormattedText || "";
        if (!text && items[k].Value !== undefined) {
          text = items[k].Value.toFixed(1);
        }
        const val = items[k].Value || 0;
        const color = items[k].Color || "#00d2ff";
        const values = items[k].Values || [];
        const cacheKey = JSON.stringify([11, title, text, val, color, values, dark, kpiW, kpiH]);
        updateDrawItemImage(k, cacheKey, () =>
          kpi(title, text, val, color, values, dark, kpiW, kpiH)
        );
        break;
      }
    }
  }
    mapRedraw = true;
  } catch (e) {
    console.error("updateMAP error:", e);
    mapRedraw = true;
  }
};

export const zoom = (zoomin: boolean) => {
  scale += zoomin ? 0.05 : -0.05;

  if (scale > 3.0) {
    scale = 3.0;
  } else if (scale < 0.05) {
    scale = 0.05;
  }
  mapRedraw = true;
};

const _setMapState = () => {
  mapState = 0;
  for (const id in nodes) {
    switch (nodes[id].State) {
      case "high":
        mapState = 2;
        return;
      case "low":
        mapState = 1;
        break;
    }
  }
};

let resetDragState: (() => void) | undefined = undefined;

export const setMapReadOnly = (ro: boolean) => {
  readOnly = ro || settingsLock;
  if (readOnly && resetDragState) {
    resetDragState();
  }
};

export const setMapLoopPaused = (paused: boolean) => {
  mapLoopPaused = paused;
  if (paused && hoveredLineId) {
    hoveredLineId = "";
    if (mapCallBack) {
      mapCallBack({ Cmd: "lineHover", line: null });
    }
  }
  if (!_mapP5) {
    return;
  }
  if (paused) {
    _mapP5.noLoop();
  } else {
    mapRedraw = true;
    _mapP5.loop();
  }
};

let player: HTMLAudioElement = new Audio();

const _checkBeep = async () => {
  if (player && player.onplaying) {
    return;
  }
  if (mapState < 1) {
    return;
  }
  if (mapState == 2 && beepHigh) {
    player.src = beepHigh;
    player.play();
    return;
  }
  if (beepLow) {
    player.src = beepLow;
    player.play();
    return;
  }
};

export const refreshDeviceCatalog = async (modelId?: string) => {
  invalidateDeviceImageCache(modelId || null, releaseP5Image);
  await loadDeviceCatalogCache(true);
  mapRedraw = true;
};

export const resetMap = () => {
  for (const img of imageMap.values()) {
    releaseP5Image(img);
  }
  imageMap.clear();
  drawItemRenderCache.clear();
  invalidateDeviceImageCache(null, releaseP5Image);
};

export const deleteMap = () => {
  hoveredLineId = "";
  hoveredDevicePort = null;
  resetDragState = undefined;
  if (_mapP5) {
    _mapP5.remove();
    _mapP5 = undefined;
  }
  mapLoopPaused = false;
  resetMap();
  releaseP5Image(portImage);
  portImage = undefined;
  releaseP5Image(_backImage);
  _backImage = undefined;
  lastBackImagePath = "";
};

export const grid = (g: number, test: boolean) => {
  const list = [];
  const mx = Math.ceil(mapSizeX / g);
  const my = Math.ceil(mapSizeY / g);
  const m = new Array(mx);
  for (let x = 0; x < m.length; x++) {
    m[x] = new Array(my);
    for (let y = 0; y < m[x].length; y++) {
      m[x][y] = false;
    }
  }
  for (const id in nodes) {
    let x = Math.max(Math.min(Math.ceil((nodes[id].X * 1.0) / g), mx - 1), 0);
    let y = Math.max(Math.min(Math.ceil((nodes[id].Y * 1.0) / g), my - 1), 0);
    while (m[x][y]) {
      x++;
      if (x >= mx) {
        y++;
        x = 0;
        if (y >= my) {
          y = 0;
          break;
        }
      }
    }
    m[x][y] = true;
    nodes[id].X = x * g;
    nodes[id].Y = y * g;
    list.push({
      ID: id,
      X: nodes[id].X,
      Y: nodes[id].Y,
    });
  }
  if (!test && list.length > 0) {
    UpdateNodePos(list);
  }
  mapRedraw = true;
};

export const horizontal = (selected: any) => {
  const list = [];
  if (!selected || selected.length < 2) {
    return;
  }
  selected.sort((a: any, b: any) => {
    return nodes[a].X - nodes[b].X;
  });
  const id0 = selected[0];
  let dx = nodes[selected[1]].X - nodes[id0].X;
  if (dx < 40) {
    dx = 40;
  }
  let idLast = "";
  for (const id of selected) {
    if (id != id0) {
      nodes[id].Y = nodes[id0].Y;
      nodes[id].X = nodes[idLast].X + dx;
      if (nodes[id].X > mapSizeX - 80) {
        nodes[id].X = mapSizeX - 80;
      }
      list.push({
        ID: id,
        X: nodes[id].X,
        Y: nodes[id].Y,
      });
    }
    idLast = id;
  }
  if (list.length > 0) {
    UpdateNodePos(list);
  }
  mapRedraw = true;
};

export const vertical = (selected: any) => {
  const list = [];
  if (!selected || selected.length < 2) {
    return;
  }
  selected.sort((a: any, b: any) => {
    return nodes[a].Y - nodes[b].Y;
  });
  const id0 = selected[0];
  let dy = nodes[selected[1]].Y - nodes[id0].Y;
  if (dy < 60) {
    dy = 60;
  }
  let idLast = "";
  for (const id of selected) {
    if (id != id0) {
      nodes[id].X = nodes[id0].X;
      nodes[id].Y = nodes[idLast].Y + dy;
      if (nodes[id].Y > mapSizeY - 80) {
        nodes[id].Y = mapSizeY - 80;
      }
      list.push({
        ID: id,
        X: nodes[id].X,
        Y: nodes[id].Y,
      });
    }
    idLast = id;
  }
  if (list.length > 0) {
    UpdateNodePos(list);
  }
  mapRedraw = true;
};

export const circle = (selected: any) => {
  const list = [];
  if (!selected || selected.length < 2) {
    return;
  }
  selected.sort((a: any, b: any) => {
    return nodes[a].X - nodes[b].X;
  });
  const c = 80 * selected.length;
  const r = Math.min(Math.trunc(c / 3.14 / 2), mapSizeX / 2 - 80);
  const cx = nodes[selected[0]].X + r;
  let cy = nodes[selected[0]].Y;
  if (cy - r < 0) {
    cy = 40 + r;
  }
  for (let i = 0; i < selected.length; i++) {
    const id = selected[i];
    const d = 180 - i * (360 / selected.length);
    const a = (d * Math.PI) / 180;
    nodes[id].X = Math.max(Math.trunc(r * Math.cos(a) + cx), 0);
    nodes[id].Y = Math.max(Math.trunc(r * Math.sin(a) + cy), 0);
    list.push({
      ID: id,
      X: nodes[id].X,
      Y: nodes[id].Y,
    });
  }
  if (list.length > 0) {
    UpdateNodePos(list);
  }
  mapRedraw = true;
};

export const setEditDrawItems = (s: boolean) => {
  editDrawItems = s;
  mapRedraw = true;
};

export const setShowNodeInfo = (s: boolean) => {
  showNodeInfo = s;
  mapRedraw = true;
};

const getNetworkBounds = (net: any): { w: number; h: number } => {
  if (net && net.DisplayMode === "device") {
    const layout = computeDevicePanelLayout(net);
    return { w: layout.totalW, h: layout.totalH };
  }
  return { w: net?.W || 320, h: net?.H || 140 };
};

const getLinePos = (id: string, polling: string) => {
  if (id.startsWith("NET:")) {
    const a = id.split(":");
    if (a.length !== 2) {
      return undefined;
    }
    const net = networks[a[1]];
    if (!net) {
      return undefined;
    }
    if (net.DisplayMode === "device") {
      const layout = computeDevicePanelLayout(net);
      if (polling && layout.portCoords.has(polling)) {
        return layout.portCoords.get(polling);
      }
      // For portless lines (e.g. L3 Route), anchor on the bottom border of the card instead of the faceplate center
      return {
        X: net.X + layout.totalW / 2,
        Y: net.Y + layout.totalH,
      };
    }
    let pi = -1;
    if (polling && net.Ports) {
      for (let i = 0; i < net.Ports.length; i++) {
        if (net.Ports[i].ID === polling) {
          pi = i;
          break;
        }
      }
    }
    if (pi < 0) {
      // Anchor at switch center when port is unspecified (matches backend layout_crossing.go portOffset)
      return {
        X: net.X + (net.W || 320) / 2,
        Y: net.Y + (net.H || 140) / 2,
      };
    }
    return {
      X: net.X + net.Ports[pi].X * 45 + 10 + 20,
      Y: net.Y + net.Ports[pi].Y * 55 + fontSize + 20 + 10,
    };
  }
  if (!nodes[id]) {
    return undefined;
  }
  return {
    X: nodes[id].X,
    Y: nodes[id].Y + 6,
  };
};

const isDark = (): boolean => {
  const e = document.querySelector("html");
  if (!e) {
    return false;
  }
  return e.classList.contains("dark");
};

const condCheck = (c: number) => {
  return mapState >= c || editDrawItems;
};

const drawBackground = (p5: P5, dark: boolean) => {
  p5.background(dark ? 23 : 252);
  if (_backImage) {
    if (backImage.Width) {
      p5.image(
        _backImage,
        backImage.X,
        backImage.Y,
        backImage.Width,
        backImage.Height
      );
    } else {
      p5.image(_backImage, backImage.X, backImage.Y);
    }
  }
};

const formatPortLabel = (name: string): string => {
  if (!name) return "";
  let s = name.trim();
  const replacements: [RegExp, string][] = [
    [/^TwentyFiveGigabitEthernet/i, "Twe"],
    [/^TwentyFiveGigE/i, "Twe"],
    [/^HundredGigabitEthernet/i, "Hu"],
    [/^HundredGigE/i, "Hu"],
    [/^FortyGigabitEthernet/i, "Fo"],
    [/^FortyGigE/i, "Fo"],
    [/^TenGigabitEthernet/i, "Te"],
    [/^TenGigE/i, "Te"],
    [/^XGigabitEthernet/i, "Te"],
    [/^GigabitEthernet/i, "Gi"],
    [/^FastEthernet/i, "Fa"],
    [/^Port-?[Cc]hannel/i, "Po"],
    [/^EtherChannel/i, "Po"],
    [/^Bridge-Aggregation/i, "BAGG"],
    [/^Route-Aggregation/i, "RAGG"],
    [/^Eth-Trunk/i, "Trunk"],
    [/^Ethernet/i, "Eth"],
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

const drawNetworks = (p5: P5) => {
  const portlessNetIds = new Set<string>();
  for (const l of lines || []) {
    if (l.Status === "rejected") continue;
    if (l.NodeID1?.startsWith("NET:") && !l.PollingID1) {
      portlessNetIds.add(l.NodeID1.slice(4));
    }
    if (l.NodeID2?.startsWith("NET:") && !l.PollingID2) {
      portlessNetIds.add(l.NodeID2.slice(4));
    }
  }
  for (const k in networks) {
    if (networks[k].DisplayMode === "device") {
      const hoveredPortId =
        hoveredDevicePort && hoveredDevicePort.netId === networks[k].ID
          ? hoveredDevicePort.slot.port?.ID || ""
          : "";
      drawDevicePanelNetwork(
        p5,
        networks[k],
        selectedNetwork === networks[k].ID,
        scale,
        fontSize,
        hoveredPortId,
        portlessNetIds.has(networks[k].ID),
        () => {
          mapRedraw = true;
        }
      );
      continue;
    }
    p5.push();
    p5.translate(networks[k].X, networks[k].Y);
    if (selectedNetwork === networks[k].ID) {
      p5.stroke("#02c");
    } else if (networks[k].Error != "") {
      p5.stroke("#cc3300");
    } else {
      p5.stroke("#999");
    }
    p5.fill("rgba(23,23,23,0.9)");
    p5.rect(0, 0, networks[k].W, networks[k].H);
    p5.stroke("#999");
    p5.textFont("Roboto");
    p5.textSize(fontSize);
    p5.fill("#eee");
    p5.text(networks[k].Name, 5, fontSize + 5);
    if (networks[k].PosLocked) {
      p5.noStroke();
      p5.fill("#f59e0b");
      p5.circle((networks[k].W || 320) - 10, 10, 8);
    }
    if (!networks[k].Ports || networks[k].Ports.length < 1) {
      if (networks[k].Error !== "") {
        p5.fill("#cc3300");
        p5.text(networks[k].Error, 15, fontSize * 2 + 15);
      } else {
        p5.fill("#11ee00");
        p5.text("Check network node...", 15, fontSize * 2 + 15);
      }
    } else if (portImage) {
      p5.textSize(7);
      p5.textAlign(p5.CENTER, p5.TOP);
      for (const p of networks[k].Ports) {
        const x = p.X * 45 + 10;
        const y = p.Y * 55 + fontSize + 15;
        p5.image(portImage, x, y, 40, 40);
        p5.fill(p.State === "up" ? "#11ee00" : " #999");
        p5.circle(x + 4, y + 4, 8);
        p5.fill("#eee");
        p5.text(formatPortLabel(p.Name), x + 20, y + 40 + 4);
      }
      p5.textAlign(p5.LEFT, p5.BASELINE);
    }
    p5.pop();
  }
};

interface LineGeom {
  line: any;
  id: string;
  p1: { X: number; Y: number };
  p2: { X: number; Y: number };
  cx: number;
  cy: number;
  c1x: number;
  c1y: number;
  c2x: number;
  c2y: number;
  xm: number;
  ym: number;
  isCurved: boolean;
  lw: number;
  stColor1: string;
  stColor2: string;
  infoText: string;
}

const computeLineGeometries = (): LineGeom[] => {
  type RawItem = {
    line: any;
    id: string;
    p1: { X: number; Y: number };
    p2: { X: number; Y: number };
    pairKey: string;
  };
  const itemsList: RawItem[] = [];
  const pairCounts = new Map<string, number>();

  for (const l of lines || []) {
    if (l.Status === "rejected") {
      continue;
    }
    const lp1 = getLinePos(l.NodeID1, l.PollingID1);
    if (!lp1) {
      continue;
    }
    const lp2 = getLinePos(l.NodeID2, l.PollingID2);
    if (!lp2) {
      continue;
    }
    const k1 = `${Math.round(lp1.X)},${Math.round(lp1.Y)}`;
    const k2 = `${Math.round(lp2.X)},${Math.round(lp2.Y)}`;
    const pairKey = k1 < k2 ? `${k1}|${k2}` : `${k2}|${k1}`;
    pairCounts.set(pairKey, (pairCounts.get(pairKey) || 0) + 1);
    itemsList.push({
      line: l,
      id: l.ID || "",
      p1: lp1,
      p2: lp2,
      pairKey,
    });
  }

  const pairIndices = new Map<string, number>();
  const result: LineGeom[] = [];

  for (const item of itemsList) {
    const total = pairCounts.get(item.pairKey) || 1;
    const idx = pairIndices.get(item.pairKey) || 0;
    pairIndices.set(item.pairKey, idx + 1);

    const { line: l, p1, p2 } = item;
    const midX = (p1.X + p2.X) / 2;
    const midY = (p1.Y + p2.Y) / 2;
    let cx = midX;
    let cy = midY;
    let isCurved = false;

    if (total > 1) {
      const dx = p2.X - p1.X;
      const dy = p2.Y - p1.Y;
      const len = Math.hypot(dx, dy) || 1;
      // Canonical normal direction so parallel lines fan out symmetrically regardless of node order
      const canonSign = p1.X < p2.X || (p1.X === p2.X && p1.Y <= p2.Y) ? 1 : -1;
      const nx = (-dy / len) * canonSign;
      const ny = (dx / len) * canonSign;
      const offset = (idx - (total - 1) / 2) * 36;
      if (Math.abs(offset) > 0.5) {
        cx = midX + nx * offset;
        cy = midY + ny * offset;
        isCurved = true;
      }
    }

    // De Casteljau split at t=0.5 for two-half state coloring
    const c1x = (p1.X + cx) / 2;
    const c1y = (p1.Y + cy) / 2;
    const c2x = (cx + p2.X) / 2;
    const c2y = (cy + p2.Y) / 2;
    const xm = (c1x + c2x) / 2;
    const ym = (c1y + c2y) / 2;

    const lw = l.Width || 1;
    const stColor1 = getStateColor(l.State1);
    const stColor2 = getStateColor(l.State2);
    const infoText = formatLineDisplayInfo(l);

    result.push({
      line: l,
      id: item.id,
      p1,
      p2,
      cx,
      cy,
      c1x,
      c1y,
      c2x,
      c2y,
      xm,
      ym,
      isCurved,
      lw,
      stColor1,
      stColor2,
      infoText,
    });
  }
  return result;
};

const distToSegmentSq = (
  px: number,
  py: number,
  x1: number,
  y1: number,
  x2: number,
  y2: number
): number => {
  const l2 = (x2 - x1) * (x2 - x1) + (y2 - y1) * (y2 - y1);
  if (l2 === 0) return (px - x1) * (px - x1) + (py - y1) * (py - y1);
  let t = ((px - x1) * (x2 - x1) + (py - y1) * (y2 - y1)) / l2;
  t = Math.max(0, Math.min(1, t));
  const projX = x1 + t * (x2 - x1);
  const projY = y1 + t * (y2 - y1);
  return (px - projX) * (px - projX) + (py - projY) * (py - projY);
};

const hitTestLine = (mx: number, my: number): any => {
  const geoms = computeLineGeometries();
  let best: any = null;
  let bestDistSq = Infinity;
  for (const g of geoms) {
    const thresh = Math.max(8, g.lw / 2 + 6);
    const threshSq = thresh * thresh;
    let minDSq = Infinity;
    if (!g.isCurved) {
      minDSq = distToSegmentSq(mx, my, g.p1.X, g.p1.Y, g.p2.X, g.p2.Y);
    } else {
      const steps = 12;
      let prevX = g.p1.X;
      let prevY = g.p1.Y;
      for (let i = 1; i <= steps; i++) {
        const t = i / steps;
        const u = 1 - t;
        const bx = u * u * g.p1.X + 2 * u * t * g.cx + t * t * g.p2.X;
        const by = u * u * g.p1.Y + 2 * u * t * g.cy + t * t * g.p2.Y;
        const dSq = distToSegmentSq(mx, my, prevX, prevY, bx, by);
        if (dSq < minDSq) minDSq = dSq;
        prevX = bx;
        prevY = by;
      }
    }
    if (minDSq <= threshSq && minDSq < bestDistSq) {
      bestDistSq = minDSq;
      best = g.line;
    }
  }
  return best;
};

const isPointOnNodeOrNet = (mx: number, my: number): boolean => {
  for (const k in nodes) {
    const n = nodes[k];
    if (!n) continue;
    const nx = Number.isFinite(n.X) ? n.X : 16;
    const ny = Number.isFinite(n.Y) ? n.Y : 16;
    if (mx >= nx - 32 && mx <= nx + 32 && my >= ny - 32 && my <= ny + 32) {
      return true;
    }
  }
  for (const k in networks) {
    const net = networks[k];
    if (!net) continue;
    const { w: nw, h: nh } = getNetworkBounds(net);
    if (
      mx >= net.X - 10 &&
      mx <= net.X + nw + 10 &&
      my >= net.Y - 10 &&
      my <= net.Y + nh
    ) {
      return true;
    }
  }
  if (editDrawItems) {
    for (const k in items) {
      const it = items[k];
      if (!it) continue;
      const w = (it.W || 0) + 10;
      const h = (it.H || 0) + 10;
      if (mx >= it.X - 10 && mx <= it.X + w && my >= it.Y - 10 && my <= it.Y + h) {
        return true;
      }
    }
  }
  return false;
};

const drawLines = (p5: P5, dark: boolean) => {
  const geoms = computeLineGeometries();
  const ctx = p5.drawingContext as CanvasRenderingContext2D;

  for (const g of geoms) {
    const { line: l, p1, p2, c1x, c1y, c2x, c2y, xm, ym, isCurved, lw, stColor1, stColor2, infoText, id } = g;
    const isHovered = Boolean(hoveredLineId && id === hoveredLineId);
    const isPending = l && l.Status === "pending";
    const isL3 = l && l.Layer === "L3";

    p5.push();
    ctx.save();
    ctx.lineCap = "round";
    if (isPending) {
      ctx.setLineDash([7, 5]);
      ctx.globalAlpha = 0.82;
    } else if (isL3) {
      ctx.setLineDash([12, 4, 3, 4]);
    }

    if (isHovered) {
      ctx.beginPath();
      ctx.moveTo(p1.X, p1.Y);
      if (isCurved) {
        ctx.quadraticCurveTo(g.cx, g.cy, p2.X, p2.Y);
      } else {
        ctx.lineTo(p2.X, p2.Y);
      }
      ctx.strokeStyle = dark ? "rgba(34, 211, 238, 0.45)" : "rgba(6, 182, 212, 0.4)";
      ctx.lineWidth = lw + 6;
      ctx.stroke();
    }

    ctx.lineWidth = lw;
    ctx.beginPath();
    ctx.moveTo(p1.X, p1.Y);
    if (isCurved) {
      ctx.quadraticCurveTo(c1x, c1y, xm, ym);
    } else {
      ctx.lineTo(xm, ym);
    }
    ctx.strokeStyle = stColor1;
    ctx.stroke();

    ctx.beginPath();
    ctx.moveTo(xm, ym);
    if (isCurved) {
      ctx.quadraticCurveTo(c2x, c2y, p2.X, p2.Y);
    } else {
      ctx.lineTo(p2.X, p2.Y);
    }
    ctx.strokeStyle = stColor2;
    ctx.stroke();
    ctx.restore();

    if (infoText) {
      const tSize = Math.max(10, fontSize - 2);
      p5.textFont("Roboto");
      p5.textSize(tSize);
      const tw = p5.textWidth(infoText);
      const padX = 6;
      const padY = 3;
      const boxW = tw + padX * 2;
      const boxH = tSize + padY * 2;
      p5.fill(dark ? "rgba(15, 23, 42, 0.85)" : "rgba(255, 255, 255, 0.92)");
      p5.stroke(
        isHovered
          ? "#06b6d4"
          : dark
          ? "rgba(71, 85, 105, 0.75)"
          : "rgba(203, 213, 225, 0.95)"
      );
      p5.strokeWeight(1);
      p5.rectMode(p5.CENTER);
      p5.rect(xm, ym, boxW, boxH, 6);
      p5.rectMode(p5.CORNER);
      p5.noStroke();
      p5.fill(dark ? "#e2e8f0" : "#1e293b");
      p5.textAlign(p5.CENTER, p5.CENTER);
      p5.text(infoText, xm, ym);
    }

    p5.pop();
  }
};

const drawDrawItems = (p5: P5, dark: boolean) => {
  for (const k in items) {
    if (items[k].Type < 4 && !condCheck(items[k].Cond)) {
      continue;
    }
    p5.push();
    p5.translate(items[k].X, items[k].Y);
    if (selectedDrawItems.includes(items[k].ID)) {
      if (dark) {
        p5.fill("rgba(23,23,23,0.9)");
        p5.stroke("#ccc");
      } else {
        p5.fill("rgba(252,252,252,0.9)");
        p5.stroke("#333");
      }
      const w = items[k].W + 10;
      const h = items[k].H + 10;
      p5.rect(-5, -5, w, h);
    }
    switch (items[k].Type) {
      case 0: // rect
        p5.fill(items[k].Color);
        p5.stroke(dark ? "rgba(255,255,255,0.15)" : "rgba(0,0,0,0.12)");
        p5.strokeWeight(1);
        p5.rect(0, 0, items[k].W, items[k].H, 6);
        break;
      case 1: // ellipse
        p5.fill(items[k].Color);
        p5.stroke(dark ? "rgba(255,255,255,0.15)" : "rgba(0,0,0,0.12)");
        p5.strokeWeight(1);
        p5.ellipse(items[k].W / 2, items[k].H / 2, items[k].W, items[k].H);
        break;
      case 2: // text
      case 4: // Polling
        p5.textSize(items[k].Size || 12);
        p5.fill(items[k].Color);
        p5.noStroke();
        p5.text(
          items[k].Text,
          0,
          0,
          items[k].Size * items[k].Text.length + 10,
          items[k].Size + 10
        );
        break;
      case 3: // Image
        if (imageMap.has(items[k].ID)) {
          p5.image(imageMap.get(items[k].ID), 0, 0, items[k].W, items[k].H);
        } else {
          p5.fill("#aaa");
          p5.rect(0, 0, items[k].W, items[k].H);
        }
        break;
      case 5: {
        // Gauge
        const size = items[k].Size || 16;
        const x = items[k].W / 2;
        const y = items[k].H / 2;
        const r0 = items[k].W;
        const r1 = items[k].W - size;
        const r2 = items[k].W - size * 4;
        p5.noStroke();
        p5.fill(dark ? "#eee" : "#333");
        p5.arc(x, y, r0, r0, 5 * p5.QUARTER_PI, -p5.QUARTER_PI);
        if (items[k].Value > 0) {
          p5.fill(items[k].Color);
          p5.arc(
            x,
            y,
            r0,
            r0,
            5 * p5.QUARTER_PI,
            -p5.QUARTER_PI -
              (p5.HALF_PI - p5.HALF_PI * Math.min(items[k].Value / 100, 1.0))
          );
        }
        p5.fill(dark ? 23 : 252);
        p5.arc(x, y, r1, r1, -p5.PI, 0);
        p5.textAlign(p5.CENTER);
        p5.textSize(8);
        p5.fill(dark ? "#eee" : "#333");
        p5.text(Number(items[k].Value).toFixed(3) + "%", x, y - 10);
        p5.textSize(size);
        p5.text(items[k].Text || "", x, y + size);
        p5.fill("#e31a1c");
        const angle = -p5.QUARTER_PI + (p5.HALF_PI * items[k].Value) / 100;
        const x1 = x + (r1 / 2) * p5.sin(angle);
        const y1 = y - (r1 / 2) * p5.cos(angle);
        const x2 = x + (r2 / 2) * p5.sin(angle) + 5 * p5.cos(angle);
        const y2 = y - (r2 / 2) * p5.cos(angle) + 5 * p5.sin(angle);
        const x3 = x + (r2 / 2) * p5.sin(angle) - 5 * p5.cos(angle);
        const y3 = y - (r2 / 2) * p5.cos(angle) - 5 * p5.sin(angle);
        p5.triangle(x1, y1, x2, y2, x3, y3);
        break;
      }
      case 6: // New Gauge,Line,Bar,KPI
      case 7:
      case 8:
      case 11:
        if (imageMap.has(k)) {
          const img = imageMap.get(k);
          if (img && img.width > 0) {
            p5.image(img, 0, 0, items[k].W, items[k].H);
          } else {
            p5.fill(dark ? "rgba(15, 23, 42, 0.4)" : "rgba(248, 250, 252, 0.4)");
            p5.stroke(dark ? "rgba(255, 255, 255, 0.1)" : "rgba(0, 0, 0, 0.08)");
            p5.strokeWeight(1);
            p5.rect(0, 0, items[k].W, items[k].H, 8);
          }
        }
        break;
      case 9: // Group(枠)
        p5.fill('rgba(23,23,23,0.02)');
        p5.strokeWeight(2);
        p5.stroke(items[k].Color);
        p5.rect(0, 0, items[k].W, items[k].H, 8);
        if (items[k].Text) {
          p5.textSize(items[k].Size || 12);
          p5.fill(dark ? "#eee" : "#333");
          p5.noStroke();
          p5.textAlign(p5.RIGHT, p5.BOTTOM);
          p5.text(items[k].Text, items[k].W - 8, items[k].H - 8);
        }
        break;
      case 10: // Group(塗りつぶし)
        p5.fill(items[k].Color);
        p5.stroke(dark ? "rgba(255,255,255,0.08)" : "rgba(0,0,0,0.06)");
        p5.strokeWeight(1);
        p5.rect(0, 0, items[k].W, items[k].H, 8);
        if (items[k].Text) {
          p5.textSize(items[k].Size || 12);
          p5.fill(dark ? "#eee" : "#333");
          p5.noStroke();
          p5.textAlign(p5.RIGHT, p5.BOTTOM);
          p5.text(items[k].Text, items[k].W - 8, items[k].H - 8);
        }
        break
    }
    p5.pop();
  }
};

const drawNodes = (p5: P5, dark: boolean) => {
  for (const k in nodes) {
    const n = nodes[k];
    if (!n) {
      continue;
    }
    const x = Number.isFinite(n.X) ? n.X : 16;
    const y = Number.isFinite(n.Y) ? n.Y : 16;
    const icon = getIconCode(n.Icon);
    p5.push();
    try {
      p5.translate(x, y);
      if (n.Image && imageMap.has(n.Image)) {
        const img = imageMap.get(n.Image);
        const iw = selectedNodes.includes(n.ID) ? 48 : 32;
        const ih = img && img.width > 0 ? (img.height * iw) / img.width : iw;
        const w = iw + 16;
        const h = ih + 16 + fontSize + (showNodeInfo ? fontSize : 0);
        if (selectedNodes.includes(n.ID)) {
          if (dark) {
            p5.fill("rgba(23,23,23,0.9)");
          } else {
            p5.fill("rgba(252,252,252,0.9)");
          }
          p5.stroke(getStateColor(n.State));
          p5.rect(-w / 2, -ih / 2 - 8, w, h);
        }
        if (img) {
          p5.tint(getStateColor(n.State));
          p5.image(img, -iw / 2, -ih / 2, iw, ih);
          p5.noTint();
        }
        p5.textAlign(p5.CENTER, p5.CENTER);
        p5.textFont("Roboto");
        p5.textSize(fontSize);
        if (dark) {
          p5.fill(250);
        } else {
          p5.fill(23);
        }
        p5.text(n.Name || "", 0, ih / 2 + 8 + fontSize / 2);
        if (showNodeInfo) {
          p5.textSize(Math.max(fontSize - 2, 8));
          p5.text(n.IP || "", 0, ih / 2 + 8 + fontSize + fontSize / 2);
        }
      } else {
        if (selectedNodes.includes(n.ID)) {
          if (dark) {
            p5.fill("rgba(23,23,23,0.9)");
          } else {
            p5.fill("rgba(252,252,252,0.9)");
          }
          p5.stroke(getStateColor(n.State));
          const w = iconSize + 16;
          const h = iconSize + 16 + fontSize + (showNodeInfo ? fontSize : 0);
          p5.rect(-w / 2, -iconSize / 2 - 8, w, h);
        }
        p5.textFont("Material Design Icons");
        p5.textSize(iconSize);
        p5.textAlign(p5.CENTER, p5.CENTER);
        p5.fill(getStateColor(n.State));
        p5.text(icon, 0, 0);
        p5.textFont("Roboto");
        p5.textSize(fontSize);
        if (dark) {
          p5.fill(250);
        } else {
          p5.fill(23);
        }
        p5.text(n.Name || "", 0, iconSize / 2 + 8 + fontSize / 2);
        if (showNodeInfo) {
          p5.textSize(Math.max(fontSize - 2, 8));
          p5.text(n.IP || "", 0, iconSize / 2 + 8 + fontSize + fontSize / 2);
        }
      }
      if (n.PosLocked) {
        p5.noStroke();
        p5.fill("#f59e0b");
        p5.circle(iconSize / 2, -iconSize / 2, 8);
      }
    } catch (e) {
      console.error("drawNodes error:", k, e);
    } finally {
      p5.pop();
    }
  }
};

const mapMain = (p5: P5) => {
  let startMouseX = 0;
  let startMouseY = 0;
  let lastMouseX = 0;
  let lastMouseY = 0;
  let dragMode = 0; // 0 : None , 1: Select , 2 :Move
  let oldDark = isDark();
  let draggedNetwork = "";
  const draggedNodes: any = [];
  const draggedItems: any = [];
  let clickInCanvas = false;
  const clearDragState = () => {
    clickInCanvas = false;
    dragMode = 0;
    draggedNodes.length = 0;
    draggedItems.length = 0;
    draggedNetwork = "";
  };
  resetDragState = clearDragState;
  const handleCanvasMouseMove = (e: MouseEvent) => {
    if (mapLoopPaused || dragMode !== 0) {
      if (hoveredLineId) {
        hoveredLineId = "";
        mapRedraw = true;
        if (mapCallBack) {
          mapCallBack({ Cmd: "lineHover", line: null });
        }
      }
      return;
    }
    const canvasEl =
      ((p5 as any).canvas as HTMLCanvasElement) ||
      ((p5 as any)._userNode?.querySelector("canvas") as HTMLCanvasElement);
    const rect = canvasEl ? canvasEl.getBoundingClientRect() : { left: 0, top: 0 };
    const mx = (e.clientX - rect.left) / scale;
    const my = (e.clientY - rect.top) / scale;
    let nextHoveredPort: { netId: string; slot: ResolvedPortSlot } | null = null;
    for (const k in networks) {
      const net = networks[k];
      if (net && net.DisplayMode === "device") {
        const slot = hitTestDevicePanelPort(net, mx, my);
        if (slot) {
          nextHoveredPort = { netId: net.ID, slot };
          break;
        }
      }
    }
    const prevKey = hoveredDevicePort
      ? `${hoveredDevicePort.netId}:${hoveredDevicePort.slot.port?.ID || ""}`
      : "";
    const nextKey = nextHoveredPort
      ? `${nextHoveredPort.netId}:${nextHoveredPort.slot.port?.ID || ""}`
      : "";
    if (prevKey !== nextKey) {
      hoveredDevicePort = nextHoveredPort;
      mapRedraw = true;
    }
    const hit = nextHoveredPort || isPointOnNodeOrNet(mx, my) ? null : hitTestLine(mx, my);
    const hitId = hit ? hit.ID || "" : "";
    if (hitId !== hoveredLineId) {
      hoveredLineId = hitId;
      mapRedraw = true;
    }
    if (canvasEl) {
      canvasEl.style.cursor = hit || nextHoveredPort ? "pointer" : "";
    }
    if (mapCallBack) {
      mapCallBack({
        Cmd: "lineHover",
        line: hit,
        x: e.clientX,
        y: e.clientY,
      });
    }
  };

  const handleCanvasMouseLeave = () => {
    const canvasEl =
      ((p5 as any).canvas as HTMLCanvasElement) ||
      ((p5 as any)._userNode?.querySelector("canvas") as HTMLCanvasElement);
    if (canvasEl) {
      canvasEl.style.cursor = "";
    }
    if (hoveredLineId) {
      hoveredLineId = "";
      mapRedraw = true;
    }
    if (hoveredDevicePort) {
      hoveredDevicePort = null;
      mapRedraw = true;
    }
    if (mapCallBack) {
      mapCallBack({ Cmd: "lineHover", line: null });
    }
  };

  p5.setup = () => {
    const c = p5.createCanvas(mapSizeX, mapSizeY);
    c.mousePressed(canvasMousePressed);
    c.elt.addEventListener("mousemove", handleCanvasMouseMove);
    c.elt.addEventListener("mouseleave", handleCanvasMouseLeave);
    p5.frameRate(30);
    if (mapLoopPaused) {
      p5.noLoop();
    }
  };
  p5.draw = () => {
    if (mapLoopPaused) {
      return;
    }
    const dark = isDark();
    if (dark != oldDark) {
      mapRedraw = true;
      oldDark = dark;
    }
    if (!mapRedraw) {
      return;
    }
    if (scale != 1.0) {
      p5.scale(scale);
    }
    try {
      mapRedraw = false;
      p5.clear();
      p5.removeElements();
      drawBackground(p5, dark);
      drawDrawItems(p5, dark);
      drawNetworks(p5);
      drawLines(p5, dark);
      drawNodes(p5, dark);
      if (hoveredDevicePort && networks[hoveredDevicePort.netId]) {
        drawHoveredPortTooltip(
          p5,
          networks[hoveredDevicePort.netId],
          hoveredDevicePort.slot
        );
      }
      if (dragMode === 1) {
        let x = startMouseX;
        let y = startMouseY;
        let w = lastMouseX - startMouseX;
        let h = lastMouseY - startMouseY;
        if (startMouseX > lastMouseX) {
          x = lastMouseX;
          w = startMouseX - lastMouseX;
        }
        if (startMouseY > lastMouseY) {
          y = lastMouseY;
          h = startMouseY - lastMouseY;
        }
        p5.push();
        p5.fill("rgba(250,250,250,0.6)");
        p5.stroke(0);
        p5.rect(x, y, w, h);
        p5.pop();
      }
    } catch (e) {
      console.error("p5.draw error:", e);
    }
  };

  p5.mouseDragged = (e: MouseEvent) => {
    if (readOnly || !clickInCanvas) {
      return true;
    }
    if (p5.mouseButton === p5.RIGHT ) {
      return true
    }
    if (dragMode === 0) {
      if (
        selectedNodes.length > 0 ||
        selectedDrawItems.length > 0 ||
        selectedNetwork !== ""
      ) {
        dragMode = 2;
      } else {
        dragMode = 1;
      }
    }
    if (dragMode === 1) {
      dragSelectNodes();
    } else if (dragMode === 2 && lastMouseX) {
      dragMoveNodes();
    }
    lastMouseX = p5.mouseX / scale;
    lastMouseY = p5.mouseY / scale;
    return true;
  };

  let selectedNetwork2 = "";
  const checkLine = () => {
    if (!p5.keyIsDown(p5.SHIFT)) {
      return false;
    }
    if (selectedNetwork != "") {
      if (setSelectNode(true)) {
        return true;
      }
      if (setSelectNetwork(true)) {
        return true;
      }
    } else if (selectedNodes.length === 1) {
      if (setSelectNode(true)) {
        return true;
      }
      if (setSelectNetwork(false)) {
        return true;
      }
    }
    return false;
  };

  const canvasMousePressed = () => {
    if (readOnly) {
      return true;
    }
    clickInCanvas = true;
    mapRedraw = true;
    if (checkLine()) {
      editLine();
      selectedNodes.length = 0;
      selectedNetwork = "";
      selectedNetwork2 = "";
      return false;
    } else if (p5.keyIsDown(p5.ALT)) {
      setSelectNode(true);
    } else if (dragMode !== 3) {
      setSelectNode(false);
      setSelectItem();
      setSelectNetwork(false);
    }
    lastMouseX = p5.mouseX / scale;
    lastMouseY = p5.mouseY / scale;
    startMouseX = p5.mouseX / scale;
    startMouseY = p5.mouseY / scale;
    dragMode = 0;
    return false;
  };

  p5.mouseReleased = (e) => {
    if (readOnly) {
      clearDragState();
      return true;
    }
    mapRedraw = true;
    if (!clickInCanvas) {
      selectedNodes.length = 0;
      selectedDrawItems.length = 0;
      clearDragState();
      return true;
    }
    if (
      p5.mouseButton === p5.RIGHT &&
      selectedNodes.length + selectedDrawItems.length < 2
    ) {
      let handledLineMenu = false;
      if (!selectedNodes[0] && !selectedDrawItems[0] && !selectedNetwork) {
        const mx = p5.mouseX / scale;
        const my = p5.mouseY / scale;
        const hitLine = isPointOnNodeOrNet(mx, my) ? null : hitTestLine(mx, my);
        if (hitLine) {
          hoveredLineId = hitLine.ID || "";
          handledLineMenu = true;
          if (mapCallBack) {
            mapCallBack({
              Cmd: "lineContextMenu",
              line: hitLine,
              x: p5.winMouseX,
              y: p5.winMouseY,
            });
          }
        }
      }
      if (!handledLineMenu && mapCallBack) {
        mapCallBack({
          Cmd: "contextMenu",
          Node: selectedNodes[0] || "",
          DrawItem: selectedDrawItems[0] || "",
          Network: selectedNetwork || "",
          x: p5.winMouseX,
          y: p5.winMouseY,
          mapX: Math.max(16, Math.min(mapSizeX - 16, Math.trunc(p5.mouseX / scale))),
          mapY: Math.max(16, Math.min(mapSizeY - 16, Math.trunc(p5.mouseY / scale))),
        });
      }
    }
    if (p5.mouseButton === p5.RIGHT && selectedNodes.length > 1) {
      if (mapCallBack) {
        mapCallBack({
          Cmd: "formatNodes",
          Nodes: selectedNodes,
          x: p5.winMouseX,
          y: p5.winMouseY,
        });
      }
    }
    clickInCanvas = false;
    if (dragMode === 0 || dragMode === 3) {
      dragMode = 0;
      return false;
    }
    if (dragMode === 1) {
      if (selectedNodes.length > 0 || selectedDrawItems.length > 0) {
        dragMode = 3;
      } else {
        dragMode = 0;
      }
      return false;
    }
    if (draggedNodes.length > 0) {
      updateNodesPos();
    }
    if (draggedItems.length > 0) {
      updateItemsPos();
    }
    if (draggedNetwork !== "") {
      UpdateNetworkPos({
        ID: draggedNetwork,
        X: networks[draggedNetwork].X,
        Y: networks[draggedNetwork].Y,
      });
      draggedNetwork = "";
    }
    return false;
  };

  p5.keyReleased = () => {
    if (readOnly) {
      return true;
    }
    if (p5.keyCode === p5.DELETE || p5.keyCode === p5.BACKSPACE) {
      // Delete
      if (selectedNodes.length > 0) {
        deleteNodes();
      } else if (selectedDrawItems.length > 0) {
        deleteDrawItems();
      } else if (selectedNetwork != "") {
        deleteNetwork();
      }
      return true;
    }
    if (p5.keyCode === p5.ENTER) {
      p5.doubleClicked();
      return true;
    }
    switch (p5.key) {
      case "u":
      case "U":
        resizeDrawItem(1);
        break;
      case "d":
      case "D":
        resizeDrawItem(-1);
        break;
    }
    return true;
  };

  p5.doubleClicked = () => {
    if (readOnly) {
      return true;
    }
    if (selectedNodes.length === 1) {
      nodeDoubleClicked();
    } else if (selectedDrawItems.length === 1) {
      itemDoubleClicked();
    } else if (selectedNetwork !== "") {
      networkDoubleClicked();
    } else if (mapCallBack) {
      const mx = p5.mouseX / scale;
      const my = p5.mouseY / scale;
      if (!isPointOnNodeOrNet(mx, my)) {
        const hitLine = hitTestLine(mx, my);
        if (hitLine) {
          mapCallBack({
            Cmd: "lineDoubleClicked",
            line: hitLine,
          });
        }
      }
    }
    return true;
  };

  const resizeDrawItem = (add: number) => {
    if (selectedDrawItems.length < 1) {
      return;
    }
    selectedDrawItems.forEach((id: any) => {
      if (items[id]) {
        switch (items[id].Type) {
          case 2:
          case 4:
            if (items[id].Size > 1) {
              items[id].Size += add;
            }
            items[id].W = items[id].Size * items[id].Text.length;
            items[id].H = items[id].Size;
            break;
          case 5:
            if (items[id].Size > 1) {
              items[id].Size += add;
            }
            items[id].H = items[id].Size * 10;
            items[id].W = items[id].Size * 10;
            break;
          case 6: // New Gauge
            if (items[id].H > 20) {
              items[id].H += add;
            }
            items[id].W = items[id].H;
            break;
          case 7: // Bar
          case 8: // Line
            if (items[id].H > 20) {
              items[id].H += add;
            }
            items[id].W = items[id].H * 4;
            break;
          case 9: // Group
          case 10:
            items[id].W += add * 5;
            items[id].H += add * 5;
            if (items[id].W < 10) {
              items[id].W = 10;
            }
            if (items[id].H < 10) {
              items[id].H = 10;
            }
            break;
          default:
            items[id].W += add * 5;
            items[id].H += add * 5;
            items[id].Size += add;
            if (items[id].W < 10) {
              items[id].W = 10;
            }
            if (items[id].H < 10) {
              items[id].H = 10;
            }
            if (items[id].Size < 5) {
              items[id].Size = 5;
            }
        }
        UpdateDrawItem(items[id]);
      }
    });
    mapRedraw = true;
  };

  const checkNodePos = (n: any) => {
    if (n.X < 16) {
      n.X = 16;
    }
    if (n.Y < 16) {
      n.Y = 16;
    }
    if (n.X > mapSizeX) {
      n.X = mapSizeX - 16;
    }
    if (n.Y > mapSizeY) {
      n.Y = mapSizeY - 16;
    }
  };
  const checkItemPos = (i: any) => {
    if (i.X < 16) {
      i.X = 16;
    }
    if (i.Y < 16) {
      i.Y = 16;
    }
    if (i.X > mapSizeX - i.W) {
      i.X = mapSizeX - i.W;
    }
    if (i.Y > mapSizeY - i.H) {
      i.Y = mapSizeY - i.H;
    }
  };
  const dragMoveNodes = () => {
    selectedNodes.forEach((id: any) => {
      if (nodes[id]) {
        nodes[id].X += Math.trunc(p5.mouseX / scale - lastMouseX);
        nodes[id].Y += Math.trunc(p5.mouseY / scale - lastMouseY);
        checkNodePos(nodes[id]);
        if (!draggedNodes.includes(id)) {
          draggedNodes.push(id);
        }
      }
    });
    selectedDrawItems.forEach((id: any) => {
      if (items[id]) {
        items[id].X += Math.trunc(p5.mouseX / scale - lastMouseX);
        items[id].Y += Math.trunc(p5.mouseY / scale - lastMouseY);
        checkItemPos(items[id]);
        if (!draggedItems.includes(id)) {
          draggedItems.push(id);
        }
      }
    });
    if (selectedNetwork !== "" && networks[selectedNetwork]) {
      networks[selectedNetwork].X += Math.trunc(p5.mouseX / scale - lastMouseX);
      networks[selectedNetwork].Y += Math.trunc(p5.mouseY / scale - lastMouseY);
      draggedNetwork = selectedNetwork;
    }
    mapRedraw = true;
  };

  const dragSelectNodes = () => {
    selectedNodes.length = 0;
    const sx = startMouseX < lastMouseX ? startMouseX : lastMouseX;
    const sy = startMouseY < lastMouseY ? startMouseY : lastMouseY;
    const lx = startMouseX > lastMouseX ? startMouseX : lastMouseX;
    const ly = startMouseY > lastMouseY ? startMouseY : lastMouseY;
    for (const k in nodes) {
      if (
        nodes[k].X > sx &&
        nodes[k].X < lx &&
        nodes[k].Y > sy &&
        nodes[k].Y < ly
      ) {
        selectedNodes.push(nodes[k].ID);
      }
    }
    selectedDrawItems.length = 0;
    for (const k in items) {
      if (
        items[k].X > sx &&
        items[k].X < lx &&
        items[k].Y > sy &&
        items[k].Y < ly
      ) {
        selectedDrawItems.push(items[k].ID);
      }
    }
    mapRedraw = true;
  };

  const setSelectNode = (bMulti: boolean) => {
    const l = selectedNodes.length;
    const x = p5.mouseX / scale;
    const y = p5.mouseY / scale;
    for (const k in nodes) {
      if (
        nodes[k].X + 32 > x &&
        nodes[k].X - 32 < x &&
        nodes[k].Y + 32 > y &&
        nodes[k].Y - 32 < y
      ) {
        if (selectedNodes.includes(nodes[k].ID)) {
          if (bMulti) {
            const i = selectedNodes.indexOf(nodes[k].ID);
            selectedNodes.splice(i, 1);
          }
          return false;
        }
        if (!bMulti) {
          selectedNodes.length = 0;
        }
        selectedNodes.push(nodes[k].ID);
        return true;
      }
    }
    if (!bMulti) {
      selectedNodes.length = 0;
    }
    return l !== selectedNodes.length;
  };
  // 描画アイテムを選択する
  const setSelectItem = () => {
    const x = p5.mouseX / scale;
    const y = p5.mouseY / scale;
    for (const k in items) {
      const w = items[k].W + 10;
      const h = items[k].H + 10;
      if (
        items[k].X + w > x &&
        items[k].X - 10 < x &&
        items[k].Y + h > y &&
        items[k].Y - 10 < y &&
        editDrawItems
      ) {
        if (selectedDrawItems.includes(items[k].ID)) {
          return;
        }
        selectedDrawItems.push(items[k].ID);
        return;
      }
    }
    selectedDrawItems.length = 0;
  };
  // Networkを選択する
  const setSelectNetwork = (second: boolean) => {
    const x = p5.mouseX / scale;
    const y = p5.mouseY / scale;
    for (const k in networks) {
      const bounds = getNetworkBounds(networks[k]);
      const w = bounds.w + 10;
      const h = bounds.h;
      if (
        networks[k].X + w > x &&
        networks[k].X - 10 < x &&
        networks[k].Y + h > y &&
        networks[k].Y - 10 < y
      ) {
        if (second) {
          selectedNetwork2 = networks[k].ID;
        } else {
          selectedNetwork = networks[k].ID;
        }
        return true;
      }
    }
    selectedNetwork = "";
    return false;
  };
  // ノードを削除する
  const deleteNodes = () => {
    if (mapCallBack) {
      mapCallBack({
        Cmd: "deleteNodes",
        Param: selectedNodes,
      });
      selectedNodes.length = 0;
    }
  };
  // 描画アイテムを削除する
  const deleteDrawItems = () => {
    if (mapCallBack) {
      mapCallBack({
        Cmd: "deleteDrawItems",
        Param: selectedDrawItems,
      });
      selectedDrawItems.length = 0;
    }
  };
  // ネットワークを削除する
  const deleteNetwork = () => {
    if (mapCallBack) {
      mapCallBack({
        Cmd: "deleteNetwork",
        Param: selectedNetwork,
      });
      selectedNetwork = "";
    }
  };
  // Nodeの位置を保存する
  const updateNodesPos = () => {
    const list: any = [];
    draggedNodes.forEach((id: any) => {
      if (nodes[id]) {
        // 位置を保存するノード
        list.push({
          ID: id,
          X: Math.trunc(nodes[id].X),
          Y: Math.trunc(nodes[id].Y),
        });
      }
    });
    UpdateNodePos(list);
    draggedNodes.length = 0;
  };
  // 描画アイテムの位置を保存する
  const updateItemsPos = () => {
    const list: any = [];
    draggedItems.forEach((id: any) => {
      if (items[id]) {
        // 位置を保存するノード
        list.push({
          ID: id,
          X: Math.trunc(items[id].X),
          Y: Math.trunc(items[id].Y),
        });
      }
    });
    UpdateDrawItemPos(list);
    draggedItems.length = 0;
  };
  // nodeをダブルクリックした場合
  const nodeDoubleClicked = () => {
    if (mapCallBack) {
      mapCallBack({
        Cmd: "nodeDoubleClicked",
        Param: selectedNodes[0],
      });
    }
  };
  // itemをダブルクリックした場合
  const itemDoubleClicked = () => {
    if (mapCallBack) {
      mapCallBack({
        Cmd: "itemDoubleClicked",
        Param: selectedDrawItems[0],
      });
    }
  };
  // networkをダブルクリックした場合
  const networkDoubleClicked = () => {
    if (mapCallBack) {
      mapCallBack({
        Cmd: "networkDoubleClicked",
        Param: selectedNetwork,
      });
    }
  };
  // lineの編集
  const editLine = () => {
    if (selectedNetwork != "") {
      selectedNodes.push("NET:" + selectedNetwork);
    }
    if (selectedNetwork2 != "") {
      selectedNodes.push("NET:" + selectedNetwork2);
    }
    if (selectedNodes.length !== 2) {
      return;
    }
    if (mapCallBack) {
      mapCallBack({
        Cmd: "editLine",
        Param: selectedNodes,
      });
    }
    selectedNodes.length = 0;
    mapRedraw = true;
  };
};
