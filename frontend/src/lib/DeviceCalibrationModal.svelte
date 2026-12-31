<script lang="ts">
  import {
    Modal,
    GradientButton,
    Label,
    Input,
    Select,
    Alert,
  } from "flowbite-svelte";
  import { createEventDispatcher } from "svelte";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { _ } from "svelte-i18n";
  import {
    GetDeviceImage,
    SelectDeviceImageForPreview,
    SaveUserDeviceModel,
  } from "../../wailsjs/go/main/App";
  import { normalizePortName } from "./devicePanel";

  export let show = false;
  // Pass undefined to create a new custom model, or an existing custom model object to edit.
  export let deviceDef: any = undefined;
  export let networkPorts: any[] = [];

  const dispatch = createEventDispatcher();

  let isNew = false;
  let draft: any = undefined;
  let imageUrl = "";
  let pendingImagePath = "";
  let removeImage = false;

  let canvasEl: HTMLDivElement | undefined = undefined;
  let selectedIdx = -1;
  let draggingIdx = -1;

  // Two-point grid placement state
  let gridMode = false;
  let gridStep = 0; // 0: waiting start, 1: waiting end
  let gridStartPt: { x: number; y: number } | null = null;
  let gridFromIdx = 0;
  let gridToIdx = 0;
  let gridRows = 1; // 1 or 2 (zigzag top/bottom)

  let aliasesText = "";
  let statusMsg = "";
  let errorMsg = "";

  // Auto-detection match rule fields
  let showMatchRules = false;
  let matchSysObjectIDsText = "";
  let matchSysDescrText = "";
  let matchEntModelText = "";
  let matchMinPorts = 0;
  let matchMaxPorts = 0;

  const splitCSV = (s: string): string[] =>
    s
      .split(",")
      .map((v) => v.trim())
      .filter((v) => v.length > 0);

  const portTypeOptions = [
    { name: "1000BASE-T (RJ45)", value: "1000base-t" },
    { name: "1000BASE-X (SFP)", value: "1000base-x-sfp" },
    { name: "10GBASE-X (SFP+)", value: "10gbase-x-sfpp" },
    { name: "25GBASE-X (SFP28)", value: "25gbase-x-sfp28" },
    { name: "Console", value: "console" },
  ];

  const rowOptions = [
    { name: "bottom", value: "bottom" },
    { name: "top", value: "top" },
  ];

  const gridRowOptions = [
    { name: "1", value: 1 },
    { name: "2", value: 2 },
  ];

  const clamp01 = (v: number) => Math.max(0, Math.min(1, Math.round(v * 1000) / 1000));

  const buildPortsFromNetwork = (srcPorts: any[]): any[] => {
    const seen = new Set<string>();
    const list: any[] = [];
    for (const np of srcPorts || []) {
      if (!np || np.IsLAG) continue;
      const name = String(np.Name || np.ID || "").trim();
      const norm = normalizePortName(name);
      if (!norm || seen.has(norm)) continue;
      if (norm.startsWith("po") || norm.startsWith("vlan")) continue;
      if (norm.includes(".") && !norm.startsWith("port") && !norm.startsWith("lan")) continue;
      seen.add(norm);
      const aliases = [name];
      if (np.ID && String(np.ID) !== name) {
        aliases.push(String(np.ID));
      }
      list.push({
        id: norm,
        label: name.length > 8 ? name.slice(-4) : name,
        aliases,
        type: "1000base-t",
        x: 0.2,
        y: 0.5,
        row: "bottom",
        coordinatesVerified: false,
      });
    }
    for (let i = 0; i < list.length; i++) {
      const f = list.length === 1 ? 0.5 : i / (list.length - 1);
      list[i].x = clamp01(0.2 + f * 0.65);
    }
    return list;
  };

  const initDraft = async () => {
    statusMsg = "";
    errorMsg = "";
    gridMode = false;
    gridStep = 0;
    gridStartPt = null;
    draggingIdx = -1;
    imageUrl = "";
    pendingImagePath = "";
    removeImage = false;

    if (!deviceDef) {
      isNew = true;
      const initialPorts = buildPortsFromNetwork(networkPorts);
      draft = {
        schemaVersion: 1,
        id: "",
        vendor: "",
        model: "",
        category: "switch",
        rackUnits: 1,
        aspectRatio: 8.5,
        style: {
          chassisColor: "#2b3038",
          bezelColor: "#1c2026",
          accentColor: "#0ea5e9",
          rackEars: true,
          labelText: "",
        },
        match: {
          snmp: {
            sysObjectIDs: [],
            entPhysicalModelName: [],
            sysDescr: [],
            minPorts: 0,
            maxPorts: 0,
          },
        },
        ports: initialPorts,
      };
    } else {
      isNew = false;
      draft = JSON.parse(JSON.stringify(deviceDef));
      if (!Array.isArray(draft.ports)) {
        draft.ports = [];
      }
      if (!draft.style) {
        draft.style = {
          chassisColor: "#2b3038",
          bezelColor: "#1c2026",
          accentColor: "#0ea5e9",
          rackEars: true,
          labelText: draft.model || "",
        };
      }
      if (!draft.match) {
        draft.match = {};
      }
      if (!draft.match.snmp) {
        draft.match.snmp = {};
      }
    }

    const snmp = draft.match?.snmp || {};
    matchSysObjectIDsText = (snmp.sysObjectIDs || []).join(", ");
    matchSysDescrText = (snmp.sysDescr || []).join(", ");
    matchEntModelText = (snmp.entPhysicalModelName || []).join(", ");
    matchMinPorts = Number(snmp.minPorts) || 0;
    matchMaxPorts = Number(snmp.maxPorts) || 0;
    showMatchRules = Boolean(
      matchSysObjectIDsText ||
        matchSysDescrText ||
        matchEntModelText ||
        matchMinPorts > 0 ||
        matchMaxPorts > 0
    );

    selectedIdx = draft.ports.length > 0 ? 0 : -1;
    gridFromIdx = 0;
    gridToIdx = Math.max(0, draft.ports.length - 1);
    syncAliasesFromSelected();

    if (!isNew && draft.id) {
      try {
        imageUrl = (await GetDeviceImage(draft.id)) || "";
      } catch {
        imageUrl = "";
      }
    }
  };

  let prevShow = false;
  $: {
    if (show && !prevShow) {
      initDraft();
    }
    prevShow = show;
  }

  const syncAliasesFromSelected = () => {
    if (draft && selectedIdx >= 0 && selectedIdx < draft.ports.length) {
      const a = draft.ports[selectedIdx].aliases || [];
      aliasesText = a.join(", ");
    } else {
      aliasesText = "";
    }
  };

  const selectPort = (idx: number) => {
    selectedIdx = idx;
    syncAliasesFromSelected();
  };

  const onAliasesChange = () => {
    if (!draft || selectedIdx < 0 || selectedIdx >= draft.ports.length) return;
    draft.ports[selectedIdx].aliases = aliasesText
      .split(",")
      .map((s) => s.trim())
      .filter((s) => s.length > 0);
    draft = draft;
  };

  const onSelectImage = async () => {
    errorMsg = "";
    statusMsg = "";
    try {
      const res = await SelectDeviceImageForPreview();
      if (!res) return;
      if (res.Error) {
        errorMsg = res.Error;
        return;
      }
      if (res.Path && res.DataURL) {
        pendingImagePath = res.Path;
        imageUrl = res.DataURL;
        removeImage = false;
      }
    } catch (e: any) {
      errorMsg = String(e || "failed to select image");
    }
  };

  const onClearImage = () => {
    pendingImagePath = "";
    imageUrl = "";
    removeImage = true;
    if (draft) {
      draft.aspectRatio = 8.5;
      draft = draft;
    }
  };

  const getNormalizedPoint = (e: MouseEvent): { x: number; y: number } | null => {
    if (!canvasEl) return null;
    const rect = canvasEl.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) return null;
    return {
      x: clamp01((e.clientX - rect.left) / rect.width),
      y: clamp01((e.clientY - rect.top) / rect.height),
    };
  };

  const onCanvasMouseDown = (e: MouseEvent) => {
    if (!gridMode || !draft || draft.ports.length === 0) return;
    const pt = getNormalizedPoint(e);
    if (!pt) return;
    if (gridStep === 0) {
      gridStartPt = pt;
      gridStep = 1;
      statusMsg = $_("Network.CalibClickEnd");
    } else {
      applyTwoPointGrid(gridStartPt!, pt);
      gridStep = 0;
      gridStartPt = null;
      gridMode = false;
    }
  };

  const applyTwoPointGrid = (p1: { x: number; y: number }, p2: { x: number; y: number }) => {
    if (!draft) return;
    const from = Math.max(0, Math.min(draft.ports.length - 1, Number(gridFromIdx) || 0));
    const to = Math.max(from, Math.min(draft.ports.length - 1, Number(gridToIdx) || 0));
    const count = to - from + 1;
    if (count <= 0) return;

    if (gridRows === 2 && count >= 2) {
      const cols = Math.ceil(count / 2);
      for (let k = 0; k < count; k++) {
        const col = Math.floor(k / 2);
        const row = k % 2;
        const fx = cols === 1 ? 0 : col / (cols - 1);
        draft.ports[from + k].x = clamp01(p1.x + (p2.x - p1.x) * fx);
        draft.ports[from + k].y = clamp01(row === 0 ? p1.y : p2.y);
        draft.ports[from + k].row = row === 0 ? "top" : "bottom";
        draft.ports[from + k].coordinatesVerified = true;
      }
    } else {
      for (let k = 0; k < count; k++) {
        const f = count === 1 ? 0 : k / (count - 1);
        draft.ports[from + k].x = clamp01(p1.x + (p2.x - p1.x) * f);
        draft.ports[from + k].y = clamp01(p1.y + (p2.y - p1.y) * f);
        draft.ports[from + k].coordinatesVerified = true;
      }
    }
    draft = draft;
    statusMsg = $_("Network.CalibGridApplied", { values: { count } });
  };

  const onPinMouseDown = (e: MouseEvent, idx: number) => {
    if (gridMode) return;
    e.stopPropagation();
    selectPort(idx);
    draggingIdx = idx;
  };

  const onWindowMouseMove = (e: MouseEvent) => {
    if (draggingIdx < 0 || !draft) return;
    const pt = getNormalizedPoint(e);
    if (!pt) return;
    draft.ports[draggingIdx].x = pt.x;
    draft.ports[draggingIdx].y = pt.y;
    draft.ports[draggingIdx].coordinatesVerified = true;
    draft = draft;
  };

  const onWindowMouseUp = () => {
    draggingIdx = -1;
  };

  const onImageLoad = (e: Event) => {
    const img = e.target as HTMLImageElement;
    if (img && img.naturalWidth > 0 && img.naturalHeight > 0 && draft) {
      draft.aspectRatio = Math.round((img.naturalWidth / img.naturalHeight) * 100) / 100;
      draft = draft;
    }
  };

  const toggleGridMode = () => {
    gridMode = !gridMode;
    gridStep = 0;
    gridStartPt = null;
    statusMsg = gridMode ? $_("Network.CalibClickStart") : "";
  };

  const addPort = () => {
    if (!draft) return;
    const n = draft.ports.length + 1;
    draft.ports = [
      ...draft.ports,
      {
        id: `port${n}`,
        label: String(n),
        aliases: [],
        type: "1000base-t",
        x: 0.5,
        y: 0.5,
        row: "bottom",
        coordinatesVerified: false,
      },
    ];
    selectPort(draft.ports.length - 1);
    gridToIdx = draft.ports.length - 1;
  };

  const deleteSelectedPort = () => {
    if (!draft || selectedIdx < 0 || selectedIdx >= draft.ports.length) return;
    draft.ports.splice(selectedIdx, 1);
    draft.ports = [...draft.ports];
    if (draft.ports.length === 0) {
      selectedIdx = -1;
    } else if (selectedIdx >= draft.ports.length) {
      selectedIdx = draft.ports.length - 1;
    }
    gridToIdx = Math.max(0, draft.ports.length - 1);
    syncAliasesFromSelected();
  };

  const importPortsFromNetwork = () => {
    if (!draft || !networkPorts || networkPorts.length === 0) return;
    const existing = new Set<string>();
    for (const p of draft.ports) {
      existing.add(normalizePortName(p.id));
      for (const a of p.aliases || []) {
        existing.add(normalizePortName(a));
      }
    }
    const candidates = buildPortsFromNetwork(networkPorts).filter(
      (p) => !existing.has(normalizePortName(p.id))
    );
    if (candidates.length === 0) {
      statusMsg = $_("Network.CalibNoNewPorts");
      return;
    }
    const startIdx = draft.ports.length;
    draft.ports = [...draft.ports, ...candidates];
    gridFromIdx = startIdx;
    gridToIdx = draft.ports.length - 1;
    selectPort(startIdx);
    statusMsg = $_("Network.CalibImportedPorts", { values: { count: candidates.length } });
  };

  const save = async () => {
    if (!draft) return;
    errorMsg = "";
    const modelName = String(draft.model || "").trim();
    if (!modelName) {
      errorMsg = $_("Network.CustomModelNameRequired");
      return;
    }
    draft.model = modelName;
    draft.vendor = String(draft.vendor || "").trim();
    draft.aspectRatio = Number(draft.aspectRatio) || 8.0;
    if (draft.style && !draft.style.labelText) {
      draft.style.labelText = modelName;
    }
    if (!draft.match) {
      draft.match = {};
    }
    draft.match.snmp = {
      sysObjectIDs: splitCSV(matchSysObjectIDsText),
      entPhysicalModelName: splitCSV(matchEntModelText),
      sysDescr: splitCSV(matchSysDescrText),
      minPorts: Math.max(0, Number(matchMinPorts) || 0),
      maxPorts: Math.max(0, Number(matchMaxPorts) || 0),
    };
    const res = await SaveUserDeviceModel(draft, pendingImagePath, removeImage);
    if (res && res.Error) {
      errorMsg = res.Error;
      return;
    }
    dispatch("saved", { id: res?.ID || draft.id });
    show = false;
  };

  const close = () => {
    show = false;
    dispatch("close");
  };
</script>

<svelte:window on:mousemove={onWindowMouseMove} on:mouseup={onWindowMouseUp} />

<Modal
  bind:open={show}
  size="xl"
  dismissable={false}
  outsideclose={false}
  class="w-full max-w-5xl"
>
  {#if draft}
    <div class="space-y-3">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiCrosshairsGps} size={1} class="text-cyan-500" />
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
            {isNew ? $_("Network.CustomModelCreateTitle") : $_("Network.CustomModelEditTitle")}
          </h3>
        </div>
      </div>

      {#if errorMsg}
        <Alert color="red" dismissable>{errorMsg}</Alert>
      {/if}
      {#if statusMsg}
        <div class="text-xs px-2 py-1 rounded bg-cyan-950/50 text-cyan-300 border border-cyan-800">
          {statusMsg}
        </div>
      {/if}

      <!-- Model Name + Vendor + Image Picker -->
      <div class="grid gap-3 md:grid-cols-12 items-end bg-gray-50 dark:bg-gray-800/50 p-2.5 rounded-lg border border-gray-200 dark:border-gray-700">
        <Label class="space-y-1 text-xs md:col-span-4">
          <span>{$_("Network.CustomModelName")} *</span>
          <Input
            class="h-8 text-xs"
            bind:value={draft.model}
            placeholder="RTX5000 / C9200L-24P ..."
            size="sm"
          />
        </Label>
        <Label class="space-y-1 text-xs md:col-span-3">
          <span>{$_("Network.CustomModelVendor")}</span>
          <Input
            class="h-8 text-xs"
            bind:value={draft.vendor}
            placeholder="Yamaha / Cisco ..."
            size="sm"
          />
        </Label>
        <div class="md:col-span-5 flex flex-wrap items-center justify-end gap-2">
          <GradientButton type="button" size="xs" color="blue" onclick={onSelectImage}>
            <Icon path={icons.mdiImagePlus} size={0.8} class="mr-1" />
            {$_("Network.SetDeviceImage")}
          </GradientButton>
          {#if imageUrl}
            <GradientButton type="button" size="xs" color="pink" onclick={onClearImage}>
              <Icon path={icons.mdiImageRemove} size={0.8} class="mr-1" />
              {$_("Network.ClearDeviceImage")}
            </GradientButton>
          {/if}
        </div>
      </div>

      <!-- Collapsible Auto-Detection Match Rules -->
      <div class="rounded-lg border border-gray-200 dark:border-gray-700 bg-gray-50/60 dark:bg-gray-800/40">
        <button
          type="button"
          on:click={() => (showMatchRules = !showMatchRules)}
          class="w-full px-3 py-2 flex items-center justify-between text-xs font-medium text-gray-700 dark:text-gray-200 hover:bg-gray-100/70 dark:hover:bg-gray-800/70 rounded-lg"
        >
          <span class="flex items-center gap-1.5">
            <Icon path={showMatchRules ? icons.mdiChevronDown : icons.mdiChevronRight} size={0.9} />
            {$_("Network.MatchRulesTitle")}
          </span>
          <span class="text-[11px] text-gray-400">
            {$_("Network.MatchRulesOptional")}
          </span>
        </button>
        {#if showMatchRules}
          <div class="px-3 pb-3 pt-1 border-t border-gray-200 dark:border-gray-700 grid gap-2 md:grid-cols-12">
            <Label class="space-y-1 text-xs md:col-span-4">
              <span>sysObjectID</span>
              <Input
                class="h-8 text-xs"
                bind:value={matchSysObjectIDsText}
                placeholder=".1.3.6.1.4.1.1182.1.148"
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs md:col-span-4">
              <span>{$_("Network.MatchSysDescr")}</span>
              <Input
                class="h-8 text-xs"
                bind:value={matchSysDescrText}
                placeholder="(?i)RTX5000"
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs md:col-span-4">
              <span>{$_("Network.MatchEntModel")}</span>
              <Input
                class="h-8 text-xs"
                bind:value={matchEntModelText}
                placeholder="(?i)^C9200L-24P"
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs md:col-span-3">
              <span>{$_("Network.MatchMinPorts")}</span>
              <Input
                class="h-8 text-xs text-right"
                type="number"
                min="0"
                max="256"
                bind:value={matchMinPorts}
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs md:col-span-3">
              <span>{$_("Network.MatchMaxPorts")}</span>
              <Input
                class="h-8 text-xs text-right"
                type="number"
                min="0"
                max="256"
                bind:value={matchMaxPorts}
                size="sm"
              />
            </Label>
            <div class="md:col-span-6 flex items-end text-[11px] text-gray-500 dark:text-gray-400 pb-1">
              {$_("Network.MatchRulesHint")}
            </div>
          </div>
        {/if}
      </div>

      <!-- Port Calibration Toolbar -->
      <div class="flex flex-wrap items-center gap-2 text-xs bg-gray-100 dark:bg-gray-800/70 p-2 rounded-lg border border-gray-200 dark:border-gray-700">
        <GradientButton
          type="button"
          size="xs"
          color={gridMode ? "pink" : "blue"}
          onclick={toggleGridMode}
        >
          <Icon path={icons.mdiGrid} size={0.8} class="mr-1" />
          {gridMode ? $_("Network.CalibGridCancel") : $_("Network.CalibGridMode")}
        </GradientButton>

        {#if gridMode}
          <div class="flex items-center gap-1.5">
            <span>#</span>
            <Input class="h-7 w-14 text-xs text-right" type="number" min="0" max={Math.max(0, draft.ports.length - 1)} bind:value={gridFromIdx} size="sm" />
            <span>〜</span>
            <Input class="h-7 w-14 text-xs text-right" type="number" min="0" max={Math.max(0, draft.ports.length - 1)} bind:value={gridToIdx} size="sm" />
            <span>{$_("Network.CalibRows")}:</span>
            <Select items={gridRowOptions} bind:value={gridRows} classes={{ select: "h-7 py-0.5 text-xs w-16" }} />
          </div>
        {/if}

        <GradientButton type="button" size="xs" color="teal" onclick={addPort}>
          <Icon path={icons.mdiPlus} size={0.8} class="mr-1" />
          {$_("Network.CalibAddPort")}
        </GradientButton>

        {#if networkPorts && networkPorts.length > 0}
          <GradientButton type="button" size="xs" color="lime" onclick={importPortsFromNetwork}>
            <Icon path={icons.mdiImport} size={0.8} class="mr-1" />
            {$_("Network.CalibImportNodePorts")}
          </GradientButton>
        {/if}

        <span class="ml-auto text-[11px] text-gray-500 dark:text-gray-400">
          {$_("Network.CalibHint")}
        </span>
      </div>

      <!-- Interactive Canvas -->
      <div class="rounded-lg border border-gray-300 dark:border-gray-600 bg-slate-950 p-3 overflow-x-auto">
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
          bind:this={canvasEl}
          on:mousedown={onCanvasMouseDown}
          class="relative mx-auto select-none rounded overflow-hidden border border-slate-700 {gridMode ? 'cursor-crosshair' : ''}"
          style="width: 100%; max-width: 860px; aspect-ratio: {draft.aspectRatio || 8}; background: #1e293b;"
        >
          {#if imageUrl}
            <img
              src={imageUrl}
              alt={draft.model || "Device"}
              on:load={onImageLoad}
              draggable="false"
              class="w-full h-full object-fill pointer-events-none block"
            />
          {:else}
            <div class="w-full h-full flex items-center justify-center text-slate-500 text-xs pointer-events-none">
              {draft.model || "1U Panel"} (Vector Preview)
            </div>
          {/if}

          {#if gridStartPt}
            <div
              class="absolute w-3 h-3 -ml-1.5 -mt-1.5 rounded-full bg-pink-500 ring-2 ring-white pointer-events-none"
              style="left: {gridStartPt.x * 100}%; top: {gridStartPt.y * 100}%;"
            />
          {/if}

          {#each draft.ports as p, idx}
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div
              on:mousedown={(e) => onPinMouseDown(e, idx)}
              title={`#${idx} ${p.id} (${p.x.toFixed(3)}, ${p.y.toFixed(3)})`}
              class="absolute -ml-3 -mt-3 w-6 h-6 rounded-full flex items-center justify-center text-[9px] font-bold transition-transform {gridMode ? 'pointer-events-none' : 'cursor-grab active:cursor-grabbing'} {selectedIdx === idx ? 'bg-amber-400 text-slate-950 ring-2 ring-white scale-110 z-20' : 'bg-emerald-500/85 text-slate-950 ring-1 ring-slate-900 z-10 hover:scale-110'}"
              style="left: {p.x * 100}%; top: {p.y * 100}%;"
            >
              {p.label || idx + 1}
            </div>
          {/each}
        </div>
      </div>

      <!-- Port selector strip + selected port editor -->
      <div class="grid gap-3 md:grid-cols-3">
        <div class="md:col-span-1 rounded-lg border border-gray-200 dark:border-gray-700 p-2 max-h-44 overflow-y-auto space-y-1">
          {#each draft.ports as p, idx}
            <button
              type="button"
              on:click={() => selectPort(idx)}
              class="w-full text-left px-2 py-1 rounded text-xs flex items-center justify-between {selectedIdx === idx ? 'bg-cyan-600 text-white' : 'hover:bg-gray-100 dark:hover:bg-gray-800 text-gray-800 dark:text-gray-200'}"
            >
              <span class="truncate">#{idx} {p.id} ({p.label})</span>
              <span class="text-[10px] opacity-80">{p.x.toFixed(2)},{p.y.toFixed(2)}</span>
            </button>
          {/each}
        </div>

        <div class="md:col-span-2 rounded-lg border border-gray-200 dark:border-gray-700 p-3">
          {#if selectedIdx >= 0 && draft.ports[selectedIdx]}
            <div class="grid gap-2 md:grid-cols-4">
              <Label class="space-y-1 text-xs">
                <span>ID</span>
                <Input class="h-8 text-xs" bind:value={draft.ports[selectedIdx].id} size="sm" />
              </Label>
              <Label class="space-y-1 text-xs">
                <span>Label</span>
                <Input class="h-8 text-xs" bind:value={draft.ports[selectedIdx].label} size="sm" />
              </Label>
              <Label class="space-y-1 text-xs">
                <span>Type</span>
                <Select items={portTypeOptions} bind:value={draft.ports[selectedIdx].type} classes={{ select: "h-8 py-0.5 text-xs" }} />
              </Label>
              <Label class="space-y-1 text-xs">
                <span>Row</span>
                <Select items={rowOptions} bind:value={draft.ports[selectedIdx].row} classes={{ select: "h-8 py-0.5 text-xs" }} />
              </Label>
              <Label class="space-y-1 text-xs md:col-span-2">
                <span>Aliases (comma separated)</span>
                <Input class="h-8 text-xs" bind:value={aliasesText} on:input={onAliasesChange} placeholder="GigabitEthernet0/0, Gi0/0" size="sm" />
              </Label>
              <Label class="space-y-1 text-xs">
                <span>X (0.0 - 1.0)</span>
                <Input class="h-8 text-xs text-right" type="number" step="0.005" min="0" max="1" bind:value={draft.ports[selectedIdx].x} size="sm" />
              </Label>
              <Label class="space-y-1 text-xs">
                <span>Y (0.0 - 1.0)</span>
                <Input class="h-8 text-xs text-right" type="number" step="0.005" min="0" max="1" bind:value={draft.ports[selectedIdx].y} size="sm" />
              </Label>
            </div>
            <div class="mt-2 flex justify-end">
              <GradientButton type="button" size="xs" color="red" onclick={deleteSelectedPort}>
                <Icon path={icons.mdiDelete} size={0.8} class="mr-1" />
                {$_("Network.CalibDeletePort")}
              </GradientButton>
            </div>
          {:else}
            <div class="text-xs text-gray-500 py-8 text-center">
              {$_("Network.CalibSelectPort")}
            </div>
          {/if}
        </div>
      </div>

      <!-- Footer -->
      <div class="flex justify-end gap-2 pt-2 border-t border-gray-200 dark:border-gray-700">
        <GradientButton type="button" size="xs" color="blue" onclick={save}>
          <Icon path={icons.mdiContentSave} size={0.9} class="mr-1" />
          {$_("Node.Save")}
        </GradientButton>
        <GradientButton type="button" size="xs" color="teal" onclick={close}>
          <Icon path={icons.mdiCancel} size={0.9} class="mr-1" />
          {$_("Node.Cancel")}
        </GradientButton>
      </div>
    </div>
  {/if}
</Modal>
