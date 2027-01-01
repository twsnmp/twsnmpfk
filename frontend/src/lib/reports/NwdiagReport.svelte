<script lang="ts">
  import { onMount } from "svelte";
  import { _ } from "svelte-i18n";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import {
    Button,
    ButtonGroup,
    Badge,
    Select,
    Checkbox,
    Spinner,
    Input,
  } from "flowbite-svelte";
  import {
    GetNwdiagData,
    RenderNwdiagPlantUML,
    ExportNwdiagPlantUML,
    ExportNwdiagSVG,
    ExportNwdiagPNG,
  } from "../../../wailsjs/go/main/App";
  import { backend } from "../../../wailsjs/go/models";
  import {
    computeNwdiagLayout,
    stateDotColor,
    truncateLabel,
    type NwdiagLayoutResult,
    type PositionedNode,
  } from "./nwdiagLayout";
  import { isDarkMode } from "./utils";

  type ViewTab = "diagram" | "plantuml" | "subnets";

  let activeTab = $state<ViewTab>("diagram");
  let loading = $state(false);
  let errorMsg = $state("");
  let statusMsg = $state("");
  let copied = $state(false);

  // Query options
  let prefixLen = $state<number>(24);
  let groupByVLAN = $state<boolean>(false);
  let includeARP = $state<boolean>(false);
  let includeLineBridges = $state<boolean>(true);
  let collapseLeafRanges = $state<boolean>(true);
  let shortIP = $state<boolean>(true);
  let showState = $state<boolean>(true);

  // Diagram state
  let model = $state<backend.NwdiagModel | null>(null);
  let plantUML = $state<string>("");
  let dark = $state<boolean>(false);
  let zoom = $state<number>(1);
  let selectedNode = $state<backend.NwdiagNode | null>(null);
  let hoveredNodeID = $state<string>("");
  let svgEl = $state<SVGSVGElement | null>(null);

  // Panning state
  let isPanning = $state(false);
  let panStartX = 0;
  let panStartY = 0;
  let panOffsetX = $state(0);
  let panOffsetY = $state(0);

  const colorPresets = [
    { fill: "#dbeafe", border: "#2563eb", label: "Blue" },
    { fill: "#ccfbf1", border: "#0d9488", label: "Teal" },
    { fill: "#e2e8f0", border: "#475569", label: "Slate" },
    { fill: "#fef3c7", border: "#d97706", label: "Amber" },
    { fill: "#ede9fe", border: "#7c3aed", label: "Violet" },
    { fill: "#fce7f3", border: "#db2777", label: "Pink" },
    { fill: "#dcfce7", border: "#16a34a", label: "Green" },
    { fill: "#ffedd5", border: "#ea580c", label: "Orange" },
  ];

  const prefixItems = [
    { value: 24, name: "/24 (Class C)" },
    { value: 16, name: "/16 (Class B)" },
  ];

  const layout = $derived<NwdiagLayoutResult>(
    computeNwdiagLayout(model, { shortIP, showState })
  );

  const loadData = async () => {
    loading = true;
    errorMsg = "";
    statusMsg = "";
    try {
      dark = isDarkMode();
      const opts = new backend.NwdiagOptions({
        PrefixLen: Number(prefixLen),
        GroupByVLAN: groupByVLAN,
        IncludeARP: includeARP,
        IncludeLineBridges: includeLineBridges,
        CollapseLeafRanges: collapseLeafRanges,
        CollapseThreshold: 5,
        ShortIP: shortIP,
      });
      const res = await GetNwdiagData(opts);
      model = res;
      plantUML = res?.PlantUML || "";
      selectedNode = null;
      resetView();
    } catch (e: any) {
      errorMsg = String(e?.message || e);
    } finally {
      loading = false;
    }
  };

  const syncPlantUML = async () => {
    if (!model) return;
    try {
      const updated = await RenderNwdiagPlantUML(model);
      plantUML = updated;
      model = { ...model, PlantUML: updated };
    } catch (e: any) {
      errorMsg = String(e?.message || e);
    }
  };

  const resetView = () => {
    zoom = 1;
    panOffsetX = 0;
    panOffsetY = 0;
  };

  const zoomIn = () => {
    zoom = Math.min(2.5, Math.round((zoom + 0.15) * 100) / 100);
  };

  const zoomOut = () => {
    zoom = Math.max(0.35, Math.round((zoom - 0.15) * 100) / 100);
  };

  const onPointerDown = (e: MouseEvent) => {
    if (e.button !== 0) return;
    // Ignore clicks on node boxes so node selection works cleanly
    if ((e.target as HTMLElement)?.closest?.("[data-nwdiag-node]")) return;
    isPanning = true;
    panStartX = e.clientX - panOffsetX;
    panStartY = e.clientY - panOffsetY;
  };

  const onPointerMove = (e: MouseEvent) => {
    if (!isPanning) return;
    panOffsetX = e.clientX - panStartX;
    panOffsetY = e.clientY - panStartY;
  };

  const onPointerUp = () => {
    isPanning = false;
  };

  const onWheel = (e: WheelEvent) => {
    if (!e.ctrlKey && !e.metaKey) return;
    e.preventDefault();
    if (e.deltaY < 0) zoomIn();
    else zoomOut();
  };

  const moveSubnet = async (index: number, delta: number) => {
    if (!model || !model.Subnets) return;
    const target = index + delta;
    if (target < 0 || target >= model.Subnets.length) return;
    const list = [...model.Subnets];
    const tmp = list[index];
    list[index] = list[target];
    list[target] = tmp;
    model = { ...model, Subnets: list };
    await syncPlantUML();
  };

  const updateSubnetField = async (
    index: number,
    patch: Partial<backend.NwdiagSubnet>
  ) => {
    if (!model || !model.Subnets) return;
    const list = model.Subnets.map((s, i) => (i === index ? { ...s, ...patch } : s));
    model = { ...model, Subnets: list };
    await syncPlantUML();
  };

  const copyPlantUML = async () => {
    if (!plantUML) return;
    errorMsg = "";
    try {
      await navigator.clipboard.writeText(plantUML);
      copied = true;
      setTimeout(() => {
        copied = false;
      }, 2000);
    } catch (e: any) {
      errorMsg = String(e?.message || e);
    }
  };

  const handleExportPlantUML = async () => {
    if (!plantUML) return;
    errorMsg = "";
    statusMsg = "";
    try {
      const saved = await ExportNwdiagPlantUML(plantUML);
      if (saved) {
        statusMsg = `${$_("Nwdiag.ExportSuccess") || "保存しました"}: ${saved}`;
      }
    } catch (e: any) {
      errorMsg = String(e?.message || e);
    }
  };

  const serializeSVG = (): string => {
    if (!svgEl) return "";
    const clone = svgEl.cloneNode(true) as SVGSVGElement;
    clone.setAttribute("xmlns", "http://www.w3.org/2000/svg");
    clone.setAttribute("width", String(layout.width));
    clone.setAttribute("height", String(layout.height));
    clone.removeAttribute("style");
    return `<?xml version="1.0" encoding="UTF-8"?>\n` + new XMLSerializer().serializeToString(clone);
  };

  const handleExportSVG = async () => {
    const svgText = serializeSVG();
    if (!svgText) return;
    errorMsg = "";
    statusMsg = "";
    try {
      const saved = await ExportNwdiagSVG(svgText);
      if (saved) {
        statusMsg = `${$_("Nwdiag.ExportSuccess") || "保存しました"}: ${saved}`;
      }
    } catch (e: any) {
      errorMsg = String(e?.message || e);
    }
  };

  const handleExportPNG = async () => {
    const svgText = serializeSVG();
    if (!svgText) return;
    errorMsg = "";
    statusMsg = "";
    try {
      const scale = 2;
      const canvas = document.createElement("canvas");
      canvas.width = Math.max(1, Math.round(layout.width * scale));
      canvas.height = Math.max(1, Math.round(layout.height * scale));
      const ctx = canvas.getContext("2d");
      if (!ctx) return;

      const svgBlob = new Blob([svgText], { type: "image/svg+xml;charset=utf-8" });
      const url = URL.createObjectURL(svgBlob);
      const img = new Image();
      await new Promise<void>((resolve, reject) => {
        img.onload = () => resolve();
        img.onerror = (err) => reject(err);
        img.src = url;
      });
      ctx.fillStyle = dark ? "#0f172a" : "#ffffff";
      ctx.fillRect(0, 0, canvas.width, canvas.height);
      ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
      URL.revokeObjectURL(url);

      const pngBase64 = canvas.toDataURL("image/png");
      const saved = await ExportNwdiagPNG(pngBase64);
      if (saved) {
        statusMsg = `${$_("Nwdiag.ExportSuccess") || "保存しました"}: ${saved}`;
      }
    } catch (e: any) {
      errorMsg = String(e?.message || e);
    }
  };

  const selectNode = (pn: PositionedNode) => {
    selectedNode = pn.node;
  };

  onMount(() => {
    dark = isDarkMode();
    loadData();
    const obs = new MutationObserver(() => {
      dark = isDarkMode();
    });
    obs.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });
    return () => obs.disconnect();
  });
</script>

<div class="flex flex-col gap-2">
  <!-- Header & Action Toolbar -->
  <div class="flex flex-wrap items-center justify-between gap-2 p-2.5 bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 shadow-sm">
    <div class="flex flex-wrap items-center gap-2">
      <ButtonGroup>
        <Button
          size="xs"
          color={activeTab === "diagram" ? "blue" : "alternative"}
          onclick={() => (activeTab = "diagram")}
        >
          <Icon path={icons.mdiSitemap} size={0.85} class="mr-1" />
          {$_("Nwdiag.TabDiagram") || "構成図"}
        </Button>
        <Button
          size="xs"
          color={activeTab === "plantuml" ? "blue" : "alternative"}
          onclick={() => (activeTab = "plantuml")}
        >
          <Icon path={icons.mdiCodeBraces} size={0.85} class="mr-1" />
          {$_("Nwdiag.TabPlantUML") || "PlantUML"}
        </Button>
        <Button
          size="xs"
          color={activeTab === "subnets" ? "blue" : "alternative"}
          onclick={() => (activeTab = "subnets")}
        >
          <Icon path={icons.mdiTune} size={0.85} class="mr-1" />
          {$_("Nwdiag.TabSubnets") || "サブネット設定"}
        </Button>
      </ButtonGroup>

      {#if model}
        <div class="flex items-center gap-1.5 ml-1">
          <Badge color="blue">{$_("Nwdiag.Subnets") || "サブネット"}: {model.TotalSubnets}</Badge>
          <Badge color="green">{$_("Nwdiag.Nodes") || "ノード"}: {model.TotalNodes}</Badge>
          <Badge color="purple">{$_("Nwdiag.Bridges") || "ブリッジ"}: {model.TotalBridges}</Badge>
        </div>
      {/if}
    </div>

    <div class="flex flex-wrap items-center gap-1.5">
      <Button size="xs" color="alternative" onclick={loadData} disabled={loading}>
        <Icon path={icons.mdiRefresh} size={0.85} class="mr-1" />
        {$_("Nwdiag.Refresh") || "再読込"}
      </Button>
      <Button size="xs" color="alternative" onclick={copyPlantUML} disabled={!plantUML}>
        <Icon path={copied ? icons.mdiCheck : icons.mdiContentCopy} size={0.85} class="mr-1" />
        {copied ? ($_("Nwdiag.Copied") || "コピー済") : ($_("Nwdiag.CopyPUML") || "PUMLコピー")}
      </Button>
      <Button size="xs" color="alternative" onclick={handleExportPlantUML} disabled={!plantUML}>
        <Icon path={icons.mdiFileCodeOutline} size={0.85} class="mr-1" />
        PlantUML (.puml)
      </Button>
      {#if activeTab === "diagram"}
        <Button size="xs" color="alternative" onclick={handleExportSVG} disabled={!model || layout.subnets.length === 0}>
          <Icon path={icons.mdiSvg} size={0.85} class="mr-1" />
          SVG
        </Button>
        <Button size="xs" color="alternative" onclick={handleExportPNG} disabled={!model || layout.subnets.length === 0}>
          <Icon path={icons.mdiFileImageOutline} size={0.85} class="mr-1" />
          PNG
        </Button>
      {/if}
    </div>
  </div>

  <!-- Filter & Options Bar -->
  <div class="flex flex-wrap items-center gap-x-4 gap-y-2 px-3 py-2 bg-gray-50 dark:bg-gray-800/70 rounded-lg border border-gray-200 dark:border-gray-700 text-xs">
    <div class="flex items-center gap-1.5">
      <span class="font-medium text-gray-600 dark:text-gray-300">{$_("Nwdiag.Prefix") || "集約プレフィックス"}:</span>
      <Select
        size="sm"
        class="!py-1 !px-2 !text-xs w-36"
        items={prefixItems}
        bind:value={prefixLen}
        onchange={loadData}
      />
    </div>

    <label class="flex items-center gap-1.5 cursor-pointer text-gray-700 dark:text-gray-200">
      <Checkbox bind:checked={groupByVLAN} onchange={loadData} />
      <span>{$_("Nwdiag.GroupByVLAN") || "VLAN別に分割"}</span>
    </label>

    <label class="flex items-center gap-1.5 cursor-pointer text-gray-700 dark:text-gray-200">
      <Checkbox bind:checked={includeLineBridges} onchange={loadData} />
      <span>{$_("Nwdiag.IncludeLineBridges") || "ラインからブリッジ推定"}</span>
    </label>

    <label class="flex items-center gap-1.5 cursor-pointer text-gray-700 dark:text-gray-200">
      <Checkbox bind:checked={includeARP} onchange={loadData} />
      <span>{$_("Nwdiag.IncludeARP") || "ARPホストを含める"}</span>
    </label>

    <label class="flex items-center gap-1.5 cursor-pointer text-gray-700 dark:text-gray-200">
      <Checkbox bind:checked={collapseLeafRanges} onchange={loadData} />
      <span>{$_("Nwdiag.CollapseLeafRanges") || "クライアント/ARPをレンジ集約"}</span>
    </label>

    <label class="flex items-center gap-1.5 cursor-pointer text-gray-700 dark:text-gray-200">
      <Checkbox bind:checked={shortIP} />
      <span>{$_("Nwdiag.ShortIP") || "短縮IP表記 (.x)"}</span>
    </label>

    <label class="flex items-center gap-1.5 cursor-pointer text-gray-700 dark:text-gray-200">
      <Checkbox bind:checked={showState} />
      <span>{$_("Nwdiag.ShowState") || "ステート表示"}</span>
    </label>
  </div>

  {#if errorMsg}
    <div class="px-3 py-2 text-xs text-red-700 bg-red-50 dark:bg-red-900/30 dark:text-red-300 rounded border border-red-200 dark:border-red-800 flex items-center justify-between gap-2">
      <span class="break-all">{errorMsg}</span>
      <button type="button" class="text-xs underline shrink-0" onclick={() => (errorMsg = "")}>OK</button>
    </div>
  {/if}
  {#if statusMsg}
    <div class="px-3 py-2 text-xs text-emerald-700 bg-emerald-50 dark:bg-emerald-900/30 dark:text-emerald-300 rounded border border-emerald-200 dark:border-emerald-800 flex items-center justify-between">
      <span>{statusMsg}</span>
      <button class="text-xs underline ml-2" onclick={() => (statusMsg = "")}>OK</button>
    </div>
  {/if}

  {#if loading}
    <div class="flex items-center justify-center py-20 text-gray-500">
      <Spinner size="6" class="mr-2" />
      <span>{$_("Nwdiag.Loading") || "構成図を生成中..."}</span>
    </div>
  {:else if !model || model.Subnets.length === 0}
    <div class="flex flex-col items-center justify-center py-20 text-gray-500 dark:text-gray-400 bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700">
      <Icon path={icons.mdiLanDisconnect} size={2.2} class="mb-2 opacity-60" />
      <p class="text-sm">{$_("Nwdiag.NoData") || "表示可能なIPv4サブネットデータがありません。"}</p>
    </div>
  {:else if activeTab === "diagram"}
    <!-- Diagram Canvas + Optional Inspector -->
    <div class="relative bg-white dark:bg-slate-900 rounded-lg border border-gray-200 dark:border-gray-700 overflow-hidden shadow-sm">
      <!-- Floating Zoom Controls -->
      <div class="absolute top-3 right-3 z-10 flex items-center gap-1 bg-white/90 dark:bg-slate-800/90 backdrop-blur px-1.5 py-1 rounded-md border border-gray-200 dark:border-gray-700 shadow-sm">
        <Button size="xs" color="alternative" class="!px-1.5 !py-1" onclick={zoomOut} title="Zoom Out">
          <Icon path={icons.mdiMagnifyMinusOutline} size={0.85} />
        </Button>
        <span class="text-[11px] font-mono w-10 text-center text-gray-700 dark:text-gray-200">
          {Math.round(zoom * 100)}%
        </span>
        <Button size="xs" color="alternative" class="!px-1.5 !py-1" onclick={zoomIn} title="Zoom In">
          <Icon path={icons.mdiMagnifyPlusOutline} size={0.85} />
        </Button>
        <Button size="xs" color="alternative" class="!px-1.5 !py-1" onclick={resetView} title="Reset View">
          <Icon path={icons.mdiFitToScreenOutline} size={0.85} />
        </Button>
      </div>

      <!-- Interactive SVG Viewport -->
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div
        class="w-full overflow-auto select-none"
        style="height: calc(100vh - 265px); min-height: 420px; cursor: {isPanning ? 'grabbing' : 'grab'};"
        onmousedown={onPointerDown}
        onmousemove={onPointerMove}
        onmouseup={onPointerUp}
        onmouseleave={onPointerUp}
        onwheel={onWheel}
      >
        <div
          class="inline-block origin-top-left transition-transform duration-75"
          style="transform: translate({panOffsetX}px, {panOffsetY}px) scale({zoom});"
        >
          <svg
            bind:this={svgEl}
            viewBox="0 0 {layout.width} {layout.height}"
            width={layout.width}
            height={layout.height}
            style="background-color: {dark ? '#0f172a' : '#ffffff'}; font-family: ui-sans-serif, system-ui, -apple-system, sans-serif;"
          >
            <!-- Subtle Title -->
            <text
              x={36}
              y={28}
              fill={dark ? "#f1f5f9" : "#0f172a"}
              font-size="16"
              font-weight="700"
            >
              {layout.title}
            </text>

            <!-- Connectors (drawn behind nodes and buses) -->
            {#each layout.connectors as conn (conn.id)}
              {@const isHighlighted = hoveredNodeID === conn.nodeID || selectedNode?.ID === conn.nodeID}
              <line
                x1={conn.x1}
                y1={conn.y1}
                x2={conn.x2}
                y2={conn.y2}
                stroke={isHighlighted ? "#2563eb" : dark ? "#64748b" : "#334155"}
                stroke-width={isHighlighted ? 2.4 : 1.6}
                stroke-dasharray={conn.dashed ? "5,4" : undefined}
              />
              {#if conn.label}
                <text
                  x={conn.labelX}
                  y={conn.labelY}
                  fill={isHighlighted ? (dark ? "#93c5fd" : "#1d4ed8") : dark ? "#94a3b8" : "#475569"}
                  font-size="12"
                  font-family="ui-monospace, SFMono-Regular, Menlo, monospace"
                >
                  {conn.label}
                </text>
              {/if}
            {/each}

            <!-- Horizontal Subnet Buses -->
            {#each layout.subnets as sub (sub.subnet.ID)}
              <g>
                <!-- Left Subnet Name & CIDR -->
                <text
                  x={sub.labelX}
                  y={sub.labelY + 2}
                  fill={dark ? sub.subnet.Color : sub.subnet.BorderColor}
                  font-size="14"
                  font-weight="700"
                  font-family="ui-monospace, SFMono-Regular, Menlo, monospace"
                >
                  {truncateLabel(sub.subnet.Name, 20)}
                </text>
                <text
                  x={sub.labelX}
                  y={sub.labelY + 20}
                  fill={dark ? "#94a3b8" : "#475569"}
                  font-size="12"
                  font-family="ui-monospace, SFMono-Regular, Menlo, monospace"
                >
                  {sub.subnet.CIDR}
                </text>

                <!-- Horizontal Bus Bar -->
                <rect
                  x={sub.busX}
                  y={sub.busY}
                  width={sub.busW}
                  height={sub.busH}
                  rx="4"
                  ry="4"
                  fill={dark ? sub.subnet.BorderColor : sub.subnet.Color}
                  fill-opacity={dark ? "0.35" : "1"}
                  stroke={sub.subnet.BorderColor}
                  stroke-width="1.8"
                />
              </g>
            {/each}

            <!-- Collapsed Leaf / ARP Groups -->
            {#each layout.collapsed as col (col.group.ID)}
              <g>
                <line
                  x1={col.stubX}
                  y1={col.stubY1}
                  x2={col.stubX}
                  y2={col.stubY2}
                  stroke={dark ? "#64748b" : "#334155"}
                  stroke-width="1.6"
                />
                <text
                  x={col.labelX}
                  y={col.labelY}
                  text-anchor="middle"
                  fill={dark ? "#cbd5e1" : "#1e293b"}
                  font-size="13"
                  font-family="ui-monospace, SFMono-Regular, Menlo, monospace"
                >
                  {col.group.Label}
                </text>
                <title>{col.group.IPs?.join(", ")}</title>
              </g>
            {/each}

            <!-- Node Boxes -->
            {#each layout.nodes as pn (pn.node.ID)}
              {@const isSelected = selectedNode?.ID === pn.node.ID}
              {@const isHovered = hoveredNodeID === pn.node.ID}
              <!-- svelte-ignore a11y_click_events_have_key_events -->
              <!-- svelte-ignore a11y_no_static_element_interactions -->
              <g
                data-nwdiag-node="true"
                style="cursor: pointer;"
                onmouseenter={() => (hoveredNodeID = pn.node.ID)}
                onmouseleave={() => (hoveredNodeID = "")}
                onclick={() => selectNode(pn)}
              >
                <rect
                  x={pn.x}
                  y={pn.y}
                  width={pn.w}
                  height={pn.h}
                  rx="7"
                  ry="7"
                  fill={dark ? "#1e293b" : "#ffffff"}
                  stroke={isSelected ? "#2563eb" : isHovered ? "#3b82f6" : dark ? "#94a3b8" : "#0f172a"}
                  stroke-width={isSelected ? 2.4 : 1.7}
                />
                {#if showState && pn.node.State}
                  <circle
                    cx={pn.x + pn.w - 11}
                    cy={pn.y + 11}
                    r="4"
                    fill={stateDotColor(pn.node.State)}
                  />
                {/if}
                <text
                  x={pn.cx}
                  y={pn.y + pn.h / 2 + 5}
                  text-anchor="middle"
                  fill={dark ? "#f8fafc" : "#0f172a"}
                  font-size="13.5"
                  font-weight={pn.isBold ? "700" : "400"}
                  font-family="ui-monospace, SFMono-Regular, Menlo, monospace"
                >
                  {truncateLabel(pn.node.Name, 16)}
                </text>
                <title>
                  {pn.node.Name} ({pn.node.PrimaryIP}){pn.node.Role ? ` [${pn.node.Role}]` : ""}{pn.node.Descr ? `\n${pn.node.Descr}` : ""}
                </title>
              </g>
            {/each}
          </svg>
        </div>
      </div>

      <!-- Selected Node Detail Bar -->
      {#if selectedNode}
        <div class="border-t border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-800 px-3 py-2 flex flex-wrap items-center justify-between gap-2 text-xs">
          <div class="flex flex-wrap items-center gap-3">
            <span class="font-bold text-gray-900 dark:text-white flex items-center gap-1.5">
              <span
                class="inline-block w-2.5 h-2.5 rounded-full"
                style="background-color: {stateDotColor(selectedNode.State)};"
              ></span>
              {selectedNode.Name}
            </span>
            <span class="font-mono text-gray-600 dark:text-gray-300">IP: {selectedNode.PrimaryIP}</span>
            {#if selectedNode.MAC}
              <span class="font-mono text-gray-600 dark:text-gray-300">MAC: {selectedNode.MAC}</span>
            {/if}
            {#if selectedNode.Role}
              <Badge color="indigo">{selectedNode.Role}</Badge>
            {/if}
            {#if selectedNode.VLAN > 0}
              <Badge color="teal">VLAN {selectedNode.VLAN}</Badge>
            {/if}
            {#if selectedNode.IsBridge}
              <Badge color="purple">{$_("Nwdiag.BridgeDevice") || "ブリッジ機器"}</Badge>
            {/if}
            {#if selectedNode.Descr}
              <span class="text-gray-500 dark:text-gray-400 truncate max-w-md">{selectedNode.Descr}</span>
            {/if}
          </div>
          <Button size="xs" color="alternative" class="!py-0.5 !px-2" onclick={() => (selectedNode = null)}>
            <Icon path={icons.mdiClose} size={0.75} />
          </Button>
        </div>
      {/if}
    </div>
  {:else if activeTab === "plantuml"}
    <!-- PlantUML Source View -->
    <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-3 shadow-sm">
      <div class="flex items-center justify-between mb-2">
        <span class="text-xs font-semibold text-gray-700 dark:text-gray-200">
          PlantUML (`nwdiag`) Source
        </span>
        <div class="flex items-center gap-1.5">
          <Button size="xs" color="alternative" onclick={copyPlantUML}>
            <Icon path={copied ? icons.mdiCheck : icons.mdiContentCopy} size={0.85} class="mr-1" />
            {copied ? ($_("Nwdiag.Copied") || "コピー済") : ($_("Nwdiag.CopyPUML") || "コピー")}
          </Button>
          <Button size="xs" color="alternative" onclick={handleExportPlantUML}>
            <Icon path={icons.mdiDownload} size={0.85} class="mr-1" />
            {$_("Nwdiag.DownloadPUML") || ".puml 保存"}
          </Button>
        </div>
      </div>
      <pre class="w-full overflow-auto p-3 rounded-md bg-slate-900 text-slate-100 text-xs font-mono leading-relaxed" style="max-height: calc(100vh - 300px);">{plantUML}</pre>
    </div>
  {:else if activeTab === "subnets"}
    <!-- Subnet Customization Table (rename, color, reorder, show/hide) -->
    <div class="bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 p-3 shadow-sm">
      <p class="text-xs text-gray-500 dark:text-gray-400 mb-3">
        {$_("Nwdiag.SubnetSettingsDesc") || "サブネット名・カラー・表示順を編集すると、構成図および PlantUML 出力に即時反映されます。"}
      </p>
      <div class="overflow-x-auto">
        <table class="w-full text-xs text-left text-gray-700 dark:text-gray-200">
          <thead class="text-[11px] uppercase bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-300">
            <tr>
              <th class="px-3 py-2">{$_("Nwdiag.ColVisible") || "表示"}</th>
              <th class="px-3 py-2">{$_("Nwdiag.ColOrder") || "順序"}</th>
              <th class="px-3 py-2">{$_("Nwdiag.ColSubnetName") || "サブネット名"}</th>
              <th class="px-3 py-2">CIDR</th>
              <th class="px-3 py-2">{$_("Nwdiag.ColColor") || "バス色"}</th>
              <th class="px-3 py-2">{$_("Nwdiag.ColMembers") || "機器数"}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
            {#each model.Subnets as sub, idx (sub.ID)}
              <tr class="hover:bg-gray-50 dark:hover:bg-gray-700/40">
                <td class="px-3 py-2">
                  <Checkbox
                    checked={!sub.Hidden}
                    onchange={(e: Event) =>
                      updateSubnetField(idx, { Hidden: !(e.target as HTMLInputElement).checked })}
                  />
                </td>
                <td class="px-3 py-2 whitespace-nowrap">
                  <div class="flex items-center gap-1">
                    <Button
                      size="xs"
                      color="alternative"
                      class="!p-1"
                      disabled={idx === 0}
                      onclick={() => moveSubnet(idx, -1)}
                    >
                      <Icon path={icons.mdiArrowUp} size={0.75} />
                    </Button>
                    <Button
                      size="xs"
                      color="alternative"
                      class="!p-1"
                      disabled={idx === model.Subnets.length - 1}
                      onclick={() => moveSubnet(idx, 1)}
                    >
                      <Icon path={icons.mdiArrowDown} size={0.75} />
                    </Button>
                  </div>
                </td>
                <td class="px-3 py-2">
                  <Input
                    size="sm"
                    class="!py-1 !text-xs w-48"
                    value={sub.Name}
                    onchange={(e: Event) =>
                      updateSubnetField(idx, { Name: (e.target as HTMLInputElement).value })}
                  />
                </td>
                <td class="px-3 py-2 font-mono">{sub.CIDR}</td>
                <td class="px-3 py-2">
                  <div class="flex items-center gap-1.5">
                    {#each colorPresets as preset}
                      <button
                        type="button"
                        class="w-5 h-5 rounded border-2 transition-transform hover:scale-110"
                        style="background-color: {preset.fill}; border-color: {preset.border}; outline: {sub.BorderColor === preset.border ? '2px solid #2563eb' : 'none'}; outline-offset: 1px;"
                        title={preset.label}
                        onclick={() =>
                          updateSubnetField(idx, { Color: preset.fill, BorderColor: preset.border })}
                      ></button>
                    {/each}
                  </div>
                </td>
                <td class="px-3 py-2 font-mono">
                  {(sub.Members?.length || 0) +
                    (sub.Collapsed || []).reduce((acc, g) => acc + (g.Count || 0), 0)}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {/if}
</div>
