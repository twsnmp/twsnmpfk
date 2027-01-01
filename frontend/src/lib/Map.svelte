<script lang="ts">
  import {
    initMAP,
    updateMAP,
    resetMap,
    deleteMap,
    grid,
    setEditDrawItems,
    setShowNodeInfo,
    zoom,
    horizontal,
    vertical,
    circle,
    setMapReadOnly,
    setMapLoopPaused,
  } from "./map";
  import { onMount, onDestroy } from "svelte";
  import { Modal, GradientButton, Label, Input, Button } from "flowbite-svelte";
  import * as icons from "@mdi/js";
  import { Icon } from "mdi-svelte-ts";
  import Discover from "./Discover.svelte";
  import Node from "./Node.svelte";
  import Line from "./Line.svelte";
  import DrawItem from "./DrawItem.svelte";
  import NodeReport from "./NodeReport.svelte";
  import NodePolling from "./NodePolling.svelte";
  import Ping from "./Ping.svelte";
  import Network from "./Network.svelte";
  import NetworkReport from "./NetworkReport.svelte";
  import NetworkLines from "./NetworkLines.svelte";
  import NeighborNetworksAndLines from "./NeighborNetworksAndLines.svelte";
  import BackImageModal from "./BackImageModal.svelte";
  import {
    CheckPolling,
    DeleteDrawItems,
    DeleteNodes,
    CopyNode,
    CopyDrawItem,
    WakeOnLan,
    GetNode,
    ImportV4Map,
    DeleteNetwork,
    CheckNetwork,
    ExportMap,
    GetMapConf,
    AutoConnectLines,
    AutoLayout,
    UndoAutoLayout,
    HasUndoAutoLayout,
    ApproveLine,
    RejectLine,
    ToggleNodePosLock,
    ToggleNetworkPosLock,
  } from "../../wailsjs/go/main/App";
  import { BrowserOpenURL } from "../../wailsjs/runtime";
  import MIBBrowser from "./MIBBrowser.svelte";
  import GNMITool from "./GNMITool.svelte";
  import NodeDiagnoseDialog from "./NodeDiagnoseDialog.svelte";
  import PollingReport from "./PollingReport.svelte";
  import Correlation from "./Correlation.svelte";
  import { getStateColor, formatLineDisplayInfo } from "./common";
  import { _ } from "svelte-i18n";
  import {
    GetNodes,
    GetNetworks,
    GetPollings,
    DeleteLine,
    GetSettings,
  } from "../../wailsjs/go/main/App";
  import type { datastore } from "wailsjs/go/models";

  let map: any;
  let posX: number = 0;
  let posY: number = 0;
  let showMapMenu: boolean = false;
  let showNodeMenu: boolean = false;
  let showDrawItemMenu: boolean = false;
  let showNetworkMenu: boolean = false;
  let showFormatNodesMenu: boolean = false;
  let showLineMenu: boolean = false;
  let confirmDisconnectLine: boolean = false;
  let contextTargetLine: any = null;
  let hoveredLine: any = null;
  let hoverX: number = 0;
  let hoverY: number = 0;
  let isLocked: boolean = false;
  let nodeMap: Record<string, any> = {};
  let networkMap: Record<string, any> = {};
  let pollingMap: Record<string, any> = {};
  let showPollingReport: boolean = false;
  let detailPollingID: string = "";
  let showCorrelationModal: boolean = false;
  let corrPollingID1: string = "";
  let corrPollingID2: string = "";
  let showEditNode: boolean = false;
  let selectedNode: string = "";
  let showAIDiagnose: boolean = false;
  let hasAI: boolean = false;
  let showEditLine: boolean = false;
  let selectedLineNode1: string = "";
  let selectedLineNode2: string = "";
  let selectedLineID: string = "";
  let showEditDrawItem: boolean = false;
  let selectedDrawItem: string = "";
  let showEditNetwork: boolean = false;
  let selectedNetwork: string = "";
  let selectedNeighborTarget: string = "";
  let networkTemplate: any = undefined;
  let showNetworkLines: boolean = false;
  let showNeighborNetworksAndLines: boolean = false;
  let showDiscover: boolean = false;
  let showGrid: boolean = false;
  let gridSize: number = 40;
  let showNodeReport: boolean = false;
  let showNetworkReport: boolean = false;
  let showPolling: boolean = false;
  let showPing: boolean = false;
  let showMibBr: boolean = false;
  let editDrawItems: boolean = false;
  let showNodeInfo: boolean = false;

  let showGNMITool: boolean = false;
  let showExportModal = false;
  let showEditBackImage = false;
  let exporting = false;

  $: hasOpenDialog =
    showEditNode ||
    showEditLine ||
    showEditDrawItem ||
    showEditNetwork ||
    showNetworkReport ||
    showNetworkLines ||
    showNeighborNetworksAndLines ||
    showNodeReport ||
    showAIDiagnose ||
    showPolling ||
    showPing ||
    showMibBr ||
    showGNMITool ||
    showDiscover ||
    showGrid ||
    showExportModal ||
    showEditBackImage ||
    showPollingReport ||
    showCorrelationModal;

  let prevHasOpenDialog = false;
  $: {
    if (prevHasOpenDialog && !hasOpenDialog) {
      setMapReadOnly(false);
      setMapLoopPaused(typeof document !== "undefined" && document.hidden);
      refreshCount = 0;
      refreshMap();
    } else if (!prevHasOpenDialog && hasOpenDialog) {
      setMapReadOnly(true);
      setMapLoopPaused(true);
      if (timer) {
        clearTimeout(timer);
        timer = undefined;
      }
      hasPendingRefresh = false;
    }
    prevHasOpenDialog = hasOpenDialog;
  }

  let timer: any = undefined;
  let urls: any = [];
  let refreshCount = 0;

  let hasUndo: boolean = false;
  let showToast: boolean = false;
  let toastMessage: string = "";
  let toastTimer: any = undefined;

  const checkUndo = async () => {
    hasUndo = await HasUndoAutoLayout();
  };

  const applyAutoConnect = async (mode: number) => {
    showMapMenu = false;
    const res = await AutoConnectLines(mode);
    await refreshMap();
    const strict = res?.strict || 0;
    const speculative = res?.speculative || 0;
    toastMessage = `${$_("Map.AutoConnectDone")} (${strict} / ${speculative})`;
    showToast = true;
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      showToast = false;
    }, 6000);
  };

  const applyAutoLayout = async (mode: number) => {
    showMapMenu = false;
    const ok = await AutoLayout(mode);
    if (ok) {
      await refreshMap();
      hasUndo = true;
      toastMessage = $_("Map.LayoutApplied");
      showToast = true;
      if (toastTimer) clearTimeout(toastTimer);
      toastTimer = setTimeout(() => {
        showToast = false;
      }, 6000);
    }
  };

  const doUndoAutoLayout = async () => {
    showMapMenu = false;
    showToast = false;
    const ok = await UndoAutoLayout();
    if (ok) {
      await refreshMap();
      hasUndo = false;
    }
  };

  const checkAI = async () => {
    const conf = await GetMapConf();
    hasAI = !!(conf && conf.LLMProvider && conf.LLMProvider !== "none");
  };

  const handleVisibilityChange = () => {
    if (typeof document === "undefined") {
      return;
    }
    if (document.hidden) {
      setMapLoopPaused(true);
    } else {
      setMapLoopPaused(hasOpenDialog);
      if (!hasOpenDialog) {
        refreshCount = 0;
        refreshMap();
      }
    }
  };

  onMount(async () => {
    try {
      const s = await GetSettings();
      isLocked = !!(s && s.Lock);
    } catch {
      isLocked = false;
    }
    await checkAI();
    refreshCount = 0;
    await initMAP(map, callBack);
    document.addEventListener("visibilitychange", handleVisibilityChange);
    refreshMap();
  });

  onDestroy(() => {
    if (timer) {
      clearTimeout(timer);
      timer = undefined;
    }
    if (toastTimer) {
      clearTimeout(toastTimer);
      toastTimer = undefined;
    }
    document.removeEventListener("visibilitychange", handleVisibilityChange);
    deleteMap();
  });

  const showNodeMenuFunc = async (id: string) => {
    await checkAI();
    selectedNode = id;
    urls = [];
    const n = await GetNode(id);
    urls = n.URL.split(",");
    showNodeMenu = true;
  };

  let selectedNodes :any = [];
  let mapPosX = 0;
  let mapPosY = 0;

  const hideAllMenus = () => {
    showMapMenu = false;
    showNetworkMenu = false;
    showNodeMenu = false;
    showDrawItemMenu = false;
    showFormatNodesMenu = false;
    showLineMenu = false;
    confirmDisconnectLine = false;
  };

  const getLineEndpointName = (id?: string): string => {
    if (!id) return "-";
    if (id.startsWith("NET:")) {
      const nid = id.slice(4);
      return networkMap[nid]?.Name || nid;
    }
    return nodeMap[id]?.Name || id;
  };

  const getLinePollingLabel = (endpointId?: string, pollingId?: string): string => {
    if (!pollingId) return "-";
    if (endpointId?.startsWith("NET:")) {
      const nid = endpointId.slice(4);
      const pt = networkMap[nid]?.Ports?.find((item: any) => item.ID === pollingId);
      return pt ? pt.Name : pollingId;
    }
    const p = pollingMap[pollingId];
    return p ? `${p.Name} (${p.Type})` : pollingId;
  };

  const openLinePollingDetail = (pid?: string) => {
    if (!pid) return;
    detailPollingID = pid;
    showPollingReport = true;
    showLineMenu = false;
    confirmDisconnectLine = false;
  };

  const openLineCorrelation = () => {
    if (!contextTargetLine) return;
    corrPollingID1 = contextTargetLine.PollingID1 || "";
    corrPollingID2 = contextTargetLine.PollingID2 || "";
    showCorrelationModal = true;
    showLineMenu = false;
    confirmDisconnectLine = false;
  };

  const handleEditTargetLine = () => {
    if (!contextTargetLine || isLocked) return;
    selectedLineID = contextTargetLine.ID || "";
    selectedLineNode1 = contextTargetLine.NodeID1 || "";
    selectedLineNode2 = contextTargetLine.NodeID2 || "";
    showEditLine = true;
    setMapReadOnly(true);
    showLineMenu = false;
    confirmDisconnectLine = false;
  };

  const execDisconnectLine = async () => {
    const lid = contextTargetLine?.ID || "";
    showLineMenu = false;
    confirmDisconnectLine = false;
    contextTargetLine = null;
    if (!lid || isLocked) return;
    await DeleteLine(lid).catch(console.error);
    refreshMap();
  };

  const handleApproveLine = async () => {
    const lid = contextTargetLine?.ID || "";
    showLineMenu = false;
    confirmDisconnectLine = false;
    contextTargetLine = null;
    if (!lid || isLocked) return;
    await ApproveLine(lid).catch(console.error);
    refreshMap();
  };

  const handleRejectLine = async () => {
    const lid = contextTargetLine?.ID || "";
    showLineMenu = false;
    confirmDisconnectLine = false;
    contextTargetLine = null;
    if (!lid || isLocked) return;
    await RejectLine(lid).catch(console.error);
    refreshMap();
  };

  const handleToggleNodeLock = async () => {
    const nid = selectedNode;
    showNodeMenu = false;
    if (!nid || isLocked) return;
    await ToggleNodePosLock(nid).catch(console.error);
    refreshMap();
  };

  const handleToggleNetworkLock = async () => {
    const nid = selectedNetwork;
    showNetworkMenu = false;
    if (!nid || isLocked) return;
    await ToggleNetworkPosLock(nid).catch(console.error);
    refreshMap();
  };

  const callBack = (p: any) => {
    if (p.Cmd === "lineHover") {
      hoveredLine = p.line || null;
      if (p.line) {
        hoverX = Math.min((p.x ?? 0) + 14, window.innerWidth - 290);
        hoverY = Math.min((p.y ?? 0) + 14, window.innerHeight - 170);
      }
      return;
    }
    refreshCount = 0;
    switch (p.Cmd) {
      case "lineContextMenu":
        hoveredLine = null;
        hideAllMenus();
        contextTargetLine = p.line || null;
        if (!contextTargetLine) break;
        if (map) {
          const bcr = map.getBoundingClientRect();
          const menuWidth = 220;
          const menuHeight = 250;
          const relX = p.x - bcr.left;
          const relY = p.y - bcr.top;
          posX = relX + menuWidth > bcr.width ? Math.max(10, relX - menuWidth) : relX;
          posY = relY + menuHeight > bcr.height ? Math.max(10, relY - menuHeight) : relY;
        } else {
          posX = p.x;
          posY = p.y;
        }
        showLineMenu = true;
        break;
      case "lineDoubleClicked":
        if (!isLocked && p.line?.ID) {
          hoveredLine = null;
          selectedLineID = p.line.ID;
          selectedLineNode1 = p.line.NodeID1 || "";
          selectedLineNode2 = p.line.NodeID2 || "";
          showEditLine = true;
          setMapReadOnly(true);
        }
        break;
      case "contextMenu":
        hoveredLine = null;
        hideAllMenus();
        if (map) {
          const bcr = map.getBoundingClientRect();
          const menuWidth = 190;
          let menuHeight = 360;
          if (p.Node) {
            menuHeight = 400;
          } else if (p.DrawItem) {
            menuHeight = 110;
          } else if (p.Network) {
            menuHeight = 270;
          }
          const relX = p.x - bcr.left;
          const relY = p.y - bcr.top;
          posX = relX + menuWidth > bcr.width ? Math.max(10, relX - menuWidth) : relX;
          posY = relY + menuHeight > bcr.height ? Math.max(10, relY - menuHeight) : relY;
        } else {
          posX = p.x;
          posY = p.y;
        }
        if (p.Node) {
          showNodeMenuFunc(p.Node);
        } else if (p.DrawItem) {
          showDrawItemMenu = true;
          selectedDrawItem = p.DrawItem;
        } else if (p.Network) {
          selectedNetwork =  p.Network;
          networkTemplate = undefined;
          showNetworkMenu = true;
        } else {
          checkUndo();
          showMapMenu = true;
          if (typeof p.mapX === "number" && typeof p.mapY === "number") {
            mapPosX = p.mapX;
            mapPosY = p.mapY;
          } else {
            const bcr = map ? map.getBoundingClientRect() : { left: 0, top: 0 };
            mapPosX = Math.trunc(p.x - bcr.left + (map ? map.scrollLeft : 0));
            mapPosY = Math.trunc(p.y - bcr.top + (map ? map.scrollTop : 0));
          }
        }
        break;
      case "editLine":
        if (p.Param) {
          selectedLineNode1 = p.Param[0];
          selectedLineNode2 = p.Param[1];
          selectedLineID = "";
          showEditLine = true;
          setMapReadOnly(true);
        }
        break;
      case "nodeDoubleClicked":
        selectedNode = p.Param;
        showNodeReport = true;
        break;
      case "itemDoubleClicked":
        selectedDrawItem = p.Param;
        showEditDrawItem = true;
        setMapReadOnly(true);
        break;
      case "networkDoubleClicked":
        selectedNetwork = p.Param;
        showEditNetwork = true;
        setMapReadOnly(true);
        break;
      case "deleteNodes":
        deleteNodes(p.Param);
        break;
      case "formatNodes":
        hoveredLine = null;
        hideAllMenus();
        if (map) {
          const bcr = map.getBoundingClientRect();
          const menuWidth = 180;
          const menuHeight = 140;
          const relX = p.x - bcr.left;
          const relY = p.y - bcr.top;
          posX = relX + menuWidth > bcr.width ? Math.max(10, relX - menuWidth) : relX;
          posY = relY + menuHeight > bcr.height ? Math.max(10, relY - menuHeight) : relY;
        } else {
          posX = p.x;
          posY = p.y;
        }
        selectedNodes = [];
        for(const id of p.Nodes) {
          selectedNodes.push(id);
        }
        showFormatNodesMenu = true;
        break;
      case "deleteDrawItems":
        deleteDrawItems(p.Param);
        break;
      case "deleteNetwork":
        deleteNetwork(p.Param);
        break;
    }
  };

  let isRefreshing = false;
  let hasPendingRefresh = false;

  const refreshMap = async () => {
    if (timer) {
      clearTimeout(timer);
      timer = undefined;
    }
    if (hasOpenDialog) {
      return;
    }
    if (isRefreshing) {
      hasPendingRefresh = true;
      return;
    }
    isRefreshing = true;

    refreshCount++;
    let t = 10;
    if (refreshCount > 6) {
      t = 60;
    } else if (refreshCount == 1) {
      t = 2;
    }

    try {
      await updateMAP();
      const [ns, nws, ps] = await Promise.all([
        GetNodes().catch(() => ({})),
        GetNetworks().catch(() => ({})),
        GetPollings("").catch(() => []),
      ]);
      nodeMap = ns || {};
      networkMap = nws || {};
      const nextPollingMap: Record<string, any> = {};
      if (Array.isArray(ps)) {
        for (const item of ps) {
          if (item && item.ID) {
            nextPollingMap[item.ID] = item;
          }
        }
      }
      pollingMap = nextPollingMap;
    } catch (e) {
      console.error("refreshMap error:", e);
    } finally {
      isRefreshing = false;
      if (hasOpenDialog) {
        hasPendingRefresh = false;
        return;
      }
      if (hasPendingRefresh) {
        hasPendingRefresh = false;
        timer = setTimeout(refreshMap, Math.max(1000 * t, 2000));
      } else {
        timer = setTimeout(refreshMap, 1000 * t);
      }
    }
  };

  const deleteNodes = async (ids: string[]) => {
    await DeleteNodes(ids);
    showNodeMenu = false;
    refreshMap();
  };

  const deleteDrawItems = async (ids: string[]) => {
    await DeleteDrawItems(ids);
    showDrawItemMenu = false;
    refreshMap();
  };

  const deleteNetwork = async (id:string) => {
    await DeleteNetwork(id);
    showNetworkMenu = false;
    refreshMap();
  };

  const showEditBackImageDlg = () => {
    showMapMenu = false;
    showEditBackImage = true;
  };
  const saveMap = () => {
    showExportModal = true;
  };
  const handleExport = async (format: string) => {
    showExportModal = false;
    exporting = true;
    try {
      let pngBase64 = "";
      if (format === "png" || format === "pdf" || format === "excel") {
        const canvas = document.getElementById("defaultCanvas0") as HTMLCanvasElement | undefined;
        if (canvas) {
          pngBase64 = canvas.toDataURL("image/png");
        }
      }
      await ExportMap(format, pngBase64);
    } catch (err) {
      console.error(err);
    } finally {
      exporting = false;
    }
  };
</script>

<div bind:this={map} class="h-full w-full overflow-scroll"></div>

<Button
  color="alternative"
  class="!p-2 absolute end-6 bottom-16"
  onclick={saveMap}
>
  <Icon path={icons.mdiContentSave}></Icon>
</Button>

<Button
  color="alternative"
  class="!p-2 absolute end-20 bottom-6"
  onclick={() => zoom(true)}
>
  <Icon path={icons.mdiMagnifyPlus}></Icon>
</Button>

<Button
  color="alternative"
  class="!p-2 absolute end-6 bottom-6"
  onclick={() => zoom(false)}
>
  <Icon path={icons.mdiMagnifyMinus}></Icon>
</Button>

{#if showMapMenu}
  <!-- svelte-ignore a11y-click-events-have-key-events -->
  <div class="block z-50" style="position: absolute; left:{posX}px;top: {posY}px">
    <div
      class="bg-slate-800/95 text-slate-200 border border-slate-700/80 shadow-2xl backdrop-blur-md rounded-xl p-1.5 min-w-[180px] space-y-0.5 select-none text-xs"
    >
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          selectedNode = "";
          showEditNode = true;
          showMapMenu = false;
          setMapReadOnly(true);
        }}
      >
        <span class="text-sky-400"><Icon path={icons.mdiPlus} size={0.7} /></span>
        <div>
          {$_("Map.AddNode")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          selectedDrawItem = "";
          showEditDrawItem = true;
          showMapMenu = false;
          setMapReadOnly(true);
        }}
      >
        <span class="text-sky-400"><Icon path={icons.mdiDrawing} size={0.7} /></span>
        <div>
          {$_("Map.AddDrawItem")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          selectedNetwork = "";
          showEditNetwork = true;
          showMapMenu = false;
          setMapReadOnly(true);
        }}
      >
        <span class="text-sky-400"><Icon path={icons.mdiDrawing} size={0.7} /></span>
        <div>
          {$_('Map.AddNetwork')}
        </div>
      </div>

      <div class="border-t border-slate-700/60 my-1"></div>

      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={async () => {
          showMapMenu = false;
          await CheckPolling("all");
          refreshMap();
        }}
      >
        <span class="text-emerald-400"><Icon path={icons.mdiCached} size={0.7} /></span>
        <div>
          {$_("Map.CheckAll")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showMapMenu = false;
          showDiscover = true;
        }}
      >
        <span class="text-indigo-400"><Icon path={icons.mdiFileFind} size={0.7} /></span>
        <div>
          {$_("Map.Discover")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div class="relative group">
        <div
          class="flex items-center justify-between px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        >
          <div class="flex items-center space-x-2.5">
            <span class="text-emerald-400"><Icon path={icons.mdiLanConnect} size={0.7} /></span>
            <div>{$_("Map.AutoConnect")}</div>
          </div>
          <span class="text-slate-400"><Icon path={icons.mdiChevronRight} size={0.7} /></span>
        </div>

        <div
          class="hidden group-hover:block absolute left-full top-0 ml-1 bg-slate-800/95 text-slate-200 border border-slate-700/80 shadow-2xl backdrop-blur-md rounded-xl p-1.5 min-w-[160px] space-y-0.5 select-none text-xs z-50 whitespace-nowrap"
        >
          <div
            class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
            onclick={() => applyAutoConnect(1)}
          >
            <span class="text-emerald-400"><Icon path={icons.mdiCheckDecagram} size={0.7} /></span>
            <div>{$_("Map.AutoConnectStrict")}</div>
          </div>
          <div
            class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
            onclick={() => applyAutoConnect(2)}
          >
            <span class="text-amber-400"><Icon path={icons.mdiAutoFix} size={0.7} /></span>
            <div>{$_("Map.AutoConnectSpeculative")}</div>
          </div>
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div class="relative group">
        <div
          class="flex items-center justify-between px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        >
          <div class="flex items-center space-x-2.5">
            <span class="text-cyan-400"><Icon path={icons.mdiAutoFix} size={0.7} /></span>
            <div>{$_("Map.AutoLayout")}</div>
          </div>
          <span class="text-slate-400"><Icon path={icons.mdiChevronRight} size={0.7} /></span>
        </div>

        <div
          class="hidden group-hover:block absolute left-full top-0 ml-1 bg-slate-800/95 text-slate-200 border border-slate-700/80 shadow-2xl backdrop-blur-md rounded-xl p-1.5 min-w-[150px] space-y-0.5 select-none text-xs z-50 whitespace-nowrap"
        >
          <div
            class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
            onclick={() => applyAutoLayout(1)}
          >
            <span class="text-emerald-400"><Icon path={icons.mdiFileTree} size={0.7} /></span>
            <div>{$_("Map.AutoLayoutHierarchical")}</div>
          </div>
          <div
            class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
            onclick={() => applyAutoLayout(2)}
          >
            <span class="text-indigo-400"><Icon path={icons.mdiHubspot} size={0.7} /></span>
            <div>{$_("Map.AutoLayoutCluster")}</div>
          </div>
          <div
            class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
            onclick={() => applyAutoLayout(3)}
          >
            <span class="text-amber-400"><Icon path={icons.mdiViewGridOutline} size={0.7} /></span>
            <div>{$_("Map.AutoLayoutCategorized")}</div>
          </div>
          <div
            class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
            onclick={() => applyAutoLayout(4)}
          >
            <span class="text-sky-400"><Icon path={icons.mdiLan} size={0.7} /></span>
            <div>{$_("Map.AutoLayoutVLANCluster")}</div>
          </div>
        </div>
      </div>
      {#if hasUndo}
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-amber-300"
          onclick={doUndoAutoLayout}
        >
          <span class="text-amber-400"><Icon path={icons.mdiUndo} size={0.7} /></span>
          <div>{$_("Map.UndoAutoLayout")}</div>
        </div>
      {/if}
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={async () => {
          showMapMenu = false;
          if (await ImportV4Map()) {
            refreshMap();
          }
        }}
      >
        <span class="text-amber-400"><Icon path={icons.mdiImport} size={0.7} /></span>
        <div>
          {$_('Map.Import')}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showMapMenu = false;
          showGrid = true;
        }}
      >
        <span class="text-slate-400"><Icon path={icons.mdiGrid} size={0.7} /></span>
        <div>
          {$_("Map.Grid")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={showEditBackImageDlg}
      >
        <span class="text-slate-400"><Icon path={icons.mdiImage} size={0.7} /></span>
        <div>
          {$_("Map.BackImage")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showMapMenu = false;
          resetMap();
          refreshMap();
        }}
      >
        <span class="text-slate-400"><Icon path={icons.mdiRecycle} size={0.7} /></span>
        <div>
          {$_("Map.Reload")}
        </div>
      </div>

      <div class="border-t border-slate-700/60 my-1"></div>

      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          editDrawItems = !editDrawItems;
          setEditDrawItems(editDrawItems);
          showMapMenu = false;
        }}
      >
        {#if editDrawItems}
          <span class="text-purple-400"><Icon path={icons.mdiEye} size={0.7} /></span>
          <div>
            {$_("Map.showDrawItemNomal")}
          </div>
        {:else}
          <span class="text-purple-400"><Icon path={icons.mdiDraw} size={0.7} /></span>
          <div>
            {$_("Map.showDrawItemEdit")}
          </div>
        {/if}
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNodeInfo = !showNodeInfo;
          setShowNodeInfo(showNodeInfo);
          showMapMenu = false;
        }}
      >
        {#if showNodeInfo}
          <span class="text-purple-400"><Icon path={icons.mdiEye} size={0.7} /></span>
          <div>
           {$_('Map.ShowNodeInfo')}
          </div>
        {:else}
          <span class="text-purple-400"><Icon path={icons.mdiEyeClosed} size={0.7} /></span>
          <div>
          {$_('Map.ShowNodeInfo')}
          </div>
        {/if}
      </div>
    </div>
  </div>
{/if}

{#if showNodeMenu}
  <!-- svelte-ignore a11y-click-events-have-key-events -->
  <div class="block z-50" style="position: absolute; left:{posX}px;top: {posY}px">
    <div
      class="bg-slate-800/95 text-slate-200 border border-slate-700/80 shadow-2xl backdrop-blur-md rounded-xl p-1.5 min-w-[180px] space-y-0.5 select-none text-xs"
    >
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNodeMenu = false;
          showNodeReport = true;
        }}
      >
        <span class="text-sky-400"><Icon path={icons.mdiChartBarStacked} size={0.7} /></span>
        <div>
          {$_("Map.Report")}
        </div>
      </div>
      {#if hasAI}
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
          onclick={() => {
            showNodeMenu = false;
            showAIDiagnose = true;
          }}
        >
          <span class="text-violet-400"><Icon path={icons.mdiBrain} size={0.7} /></span>
          <div>
            {$_("Map.AIDiagnose")}
          </div>
        </div>
      {/if}
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNodeMenu = false;
          showPing = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-emerald-400"><Icon path={icons.mdiCheckNetwork} size={0.7} /></span>
        <div>PING</div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNodeMenu = false;
          showMibBr = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-teal-400"><Icon path={icons.mdiEye} size={0.7} /></span>
        <div>
          {$_("Map.MIBBrowser")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNodeMenu = false;
          showGNMITool = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-cyan-400"><Icon path={icons.mdiEye} size={0.7} /></span>
        <div>
          {$_('GNMITool.gNMITool')}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNodeMenu = false;
          WakeOnLan(selectedNode);
        }}
      >
        <span class="text-amber-400"><Icon path={icons.mdiAlarm} size={0.7} /></span>
        <div>Wake On Lan</div>
      </div>

      <div class="border-t border-slate-700/60 my-1"></div>

      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNodeMenu = false;
          showEditNode = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-blue-400"><Icon path={icons.mdiPencil} size={0.7} /></span>
        <div>
          {$_("Map.Edit")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNodeMenu = false;
          showPolling = true;
        }}
      >
        <span class="text-blue-400"><Icon path={icons.mdiLanCheck} size={0.7} /></span>
        <div>
          {$_("Map.Polling")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={async () => {
          showNodeMenu = false;
          await CheckPolling(selectedNode);
          refreshMap();
        }}
      >
        <span class="text-blue-400"><Icon path={icons.mdiCached} size={0.7} /></span>
        <div>
          {$_("Map.ReCheck")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNodeMenu = false;
          selectedNeighborTarget = "NODE:" + selectedNode;
          showNeighborNetworksAndLines = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-indigo-400"><Icon path={icons.mdiLanConnect} size={0.7} /></span>
        <div>
          {$_('Map.FindNeighbor')}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={async () => {
          showNodeMenu = false;
          await CopyNode(selectedNode);
          refreshMap();
        }}
      >
        <span class="text-blue-400"><Icon path={icons.mdiContentCopy} size={0.7} /></span>
        <div>
          {$_("Map.Copy")}
        </div>
      </div>
      {#if !isLocked}
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-amber-300"
          onclick={handleToggleNodeLock}
        >
          <span class="text-amber-400"><Icon path={nodeMap[selectedNode]?.PosLocked ? icons.mdiLockOpenOutline : icons.mdiLock} size={0.7} /></span>
          <div>
            {nodeMap[selectedNode]?.PosLocked ? $_("Map.UnlockPos") : $_("Map.LockPos")}
          </div>
        </div>
      {/if}

      <div class="border-t border-slate-700/60 my-1"></div>

      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 text-rose-400 hover:bg-rose-500/20 hover:text-rose-300"
        onclick={() => {
          deleteNodes([selectedNode]);
          refreshMap();
        }}
      >
        <span class="text-rose-400"><Icon path={icons.mdiDelete} size={0.7} /></span>
        <div>
          {$_("Map.Delete")}
        </div>
      </div>

      {#if urls.some((u: string) => u)}
        <div class="border-t border-slate-700/60 my-1"></div>
        {#each urls as url}
          {#if url}
            <!-- svelte-ignore a11y-no-static-element-interactions -->
            <div
              class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300 overflow-hidden"
              onclick={() => {
                showNodeMenu = false;
                BrowserOpenURL(url);
              }}
            >
              <div class="flex-none text-sky-400">
                <Icon path={icons.mdiLink} size={0.7} />
              </div>
              <div class="truncate">
                {url}
              </div>
            </div>
          {/if}
        {/each}
      {/if}
    </div>
  </div>
{/if}

{#if showDrawItemMenu}
  <!-- svelte-ignore a11y-click-events-have-key-events -->
  <div class="block z-50" style="position: absolute; left:{posX}px;top: {posY}px">
    <div
      class="bg-slate-800/95 text-slate-200 border border-slate-700/80 shadow-2xl backdrop-blur-md rounded-xl p-1.5 min-w-[180px] space-y-0.5 select-none text-xs"
    >
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showDrawItemMenu = false;
          showEditDrawItem = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-blue-400"><Icon path={icons.mdiPencil} size={0.7} /></span>
        <div>
          {$_("Map.Edit")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={async () => {
          showDrawItemMenu = false;
          await CopyDrawItem(selectedDrawItem);
          refreshMap();
        }}
      >
        <span class="text-blue-400"><Icon path={icons.mdiContentCopy} size={0.7} /></span>
        <div>
          {$_("Map.Copy")}
        </div>
      </div>

      <div class="border-t border-slate-700/60 my-1"></div>

      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 text-rose-400 hover:bg-rose-500/20 hover:text-rose-300"
        onclick={() => {
          deleteDrawItems([selectedDrawItem]);
          refreshMap();
        }}
      >
        <span class="text-rose-400"><Icon path={icons.mdiDelete} size={0.7} /></span>
        <div>
          {$_("Map.Delete")}
        </div>
      </div>
    </div>
  </div>
{/if}

{#if showNetworkMenu}
  <!-- svelte-ignore a11y-click-events-have-key-events -->
  <div class="block z-50" style="position: absolute; left:{posX}px;top: {posY}px">
    <div
      class="bg-slate-800/95 text-slate-200 border border-slate-700/80 shadow-2xl backdrop-blur-md rounded-xl p-1.5 min-w-[180px] space-y-0.5 select-none text-xs"
    >
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNetworkMenu = false;
          showNetworkReport = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-sky-400"><Icon path={icons.mdiChartBarStacked} size={0.7} /></span>
        <div>
          {$_("Map.Report")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNetworkMenu = false;
          CheckNetwork(selectedNetwork);
          refreshMap();
        }}
      >
        <span class="text-emerald-400"><Icon path={icons.mdiCached} size={0.7} /></span>
        <div>
          {$_("Map.ReCheck")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNetworkMenu = false;
          selectedNode = "NET:" + selectedNetwork;
          showPing = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-emerald-400"><Icon path={icons.mdiCheckNetwork} size={0.7} /></span>
        <div>PING</div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNetworkMenu = false;
          selectedNode = "NET:" + selectedNetwork;
          showMibBr = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-teal-400"><Icon path={icons.mdiEye} size={0.7} /></span>
        <div>
          {$_("Map.MIBBrowser")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNetworkMenu = false;
          selectedNode = "NET:" + selectedNetwork;
          showGNMITool = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-cyan-400"><Icon path={icons.mdiEye} size={0.7} /></span>
        <div>
          {$_('GNMITool.gNMITool')}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNetworkMenu = false;
          selectedNeighborTarget = "NET:" + selectedNetwork;
          showNeighborNetworksAndLines = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-indigo-400"><Icon path={icons.mdiLanConnect} size={0.7} /></span>
        <div>
          {$_('Map.FindNeighbor')}
        </div>
      </div>

      <div class="border-t border-slate-700/60 my-1"></div>

      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNetworkMenu = false;
          showEditNetwork = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-blue-400"><Icon path={icons.mdiPencil} size={0.7} /></span>
        <div>
          {$_("Map.Edit")}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showNetworkMenu = false;
          showNetworkLines = true;
          setMapReadOnly(true);
        }}
      >
        <span class="text-blue-400"><Icon path={icons.mdiPlaylistEdit} size={0.7} /></span>
        <div>
          {$_('Map.EditLine')}
        </div>
      </div>
      {#if !isLocked}
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-amber-300"
          onclick={handleToggleNetworkLock}
        >
          <span class="text-amber-400"><Icon path={networkMap[selectedNetwork]?.PosLocked ? icons.mdiLockOpenOutline : icons.mdiLock} size={0.7} /></span>
          <div>
            {networkMap[selectedNetwork]?.PosLocked ? $_("Map.UnlockPos") : $_("Map.LockPos")}
          </div>
        </div>
      {/if}

      <div class="border-t border-slate-700/60 my-1"></div>

      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 text-rose-400 hover:bg-rose-500/20 hover:text-rose-300"
        onclick={() => {
          deleteNetwork(selectedNetwork);
          refreshMap();
        }}
      >
        <span class="text-rose-400"><Icon path={icons.mdiDelete} size={0.7} /></span>
        <div>
          {$_("Map.Delete")}
        </div>
      </div>
    </div>
  </div>
{/if}

{#if showFormatNodesMenu}
  <!-- svelte-ignore a11y-click-events-have-key-events -->
  <div class="block z-50" style="position: absolute; left:{posX}px;top: {posY}px">
    <div
      class="bg-slate-800/95 text-slate-200 border border-slate-700/80 shadow-2xl backdrop-blur-md rounded-xl p-1.5 min-w-[180px] space-y-0.5 select-none text-xs"
    >
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showFormatNodesMenu = false;
          horizontal(selectedNodes);
          selectedNodes = [];
        }}
      >
        <span class="text-sky-400"><Icon path={icons.mdiFormatVerticalAlignCenter} size={0.7} /></span>
        <div>
          {$_('Map.Horizontal')}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showFormatNodesMenu = false;
          vertical(selectedNodes);
          selectedNodes = [];
        }}
      >
        <span class="text-sky-400"><Icon path={icons.mdiFormatHorizontalAlignCenter} size={0.7} /></span>
        <div>
          {$_('Map.Vertical')}
        </div>
      </div>
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div
        class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
        onclick={() => {
          showFormatNodesMenu = false;
          circle(selectedNodes);
          selectedNodes = [];
        }}
      >
        <span class="text-sky-400"><Icon path={icons.mdiCircleOutline} size={0.7} /></span>
        <div>
          {$_('Map.Circle')}
        </div>
      </div>
    </div>
  </div>
{/if}

{#if showLineMenu && contextTargetLine}
  {@const linePid1 = contextTargetLine.PollingID1 || ""}
  {@const linePid2 = contextTargetLine.PollingID2 || ""}
  {@const lineInfoPid = contextTargetLine.PollingID || ""}
  {@const lineNid1 = contextTargetLine.NodeID1 || ""}
  {@const lineNid2 = contextTargetLine.NodeID2 || ""}
  <!-- svelte-ignore a11y-click-events-have-key-events -->
  <div class="block z-50" style="position: absolute; left:{posX}px;top: {posY}px">
    <div
      class="bg-slate-800/95 text-slate-200 border border-slate-700/80 shadow-2xl backdrop-blur-md rounded-xl p-1.5 min-w-[205px] space-y-0.5 select-none text-xs"
    >
      {#if !isLocked && contextTargetLine.Status === "pending"}
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-emerald-500/20 text-emerald-300 font-medium"
          onclick={handleApproveLine}
        >
          <span class="text-emerald-400"><Icon path={icons.mdiCheck} size={0.7} /></span>
          <div>{$_("Line.ContextApprove") || "推測ラインを承認"}</div>
        </div>
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-amber-500/20 text-amber-300 font-medium"
          onclick={handleRejectLine}
        >
          <span class="text-amber-400"><Icon path={icons.mdiClose} size={0.7} /></span>
          <div>{$_("Line.ContextReject") || "推測ラインを却下"}</div>
        </div>
        <div class="border-t border-slate-700/60 my-1"></div>
      {/if}
      {#if !isLocked}
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-200 font-medium"
          onclick={handleEditTargetLine}
        >
          <span class="text-cyan-400"><Icon path={icons.mdiPencil} size={0.7} /></span>
          <div>{$_("Line.ContextEdit") || "ライン編集"}</div>
        </div>
      {/if}
      {#if linePid1 && !lineNid1.startsWith("NET:")}
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
          onclick={() => openLinePollingDetail(linePid1)}
        >
          <span class="text-emerald-400"><Icon path={icons.mdiLanCheck} size={0.7} /></span>
          <div>{$_("Line.ContextPollingDetail1") || "ノード1 ポーリング詳細"}</div>
        </div>
      {/if}
      {#if linePid2 && !lineNid2.startsWith("NET:")}
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
          onclick={() => openLinePollingDetail(linePid2)}
        >
          <span class="text-emerald-400"><Icon path={icons.mdiLanCheck} size={0.7} /></span>
          <div>{$_("Line.ContextPollingDetail2") || "ノード2 ポーリング詳細"}</div>
        </div>
      {/if}
      {#if lineInfoPid}
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
          onclick={() => openLinePollingDetail(lineInfoPid)}
        >
          <span class="text-sky-400"><Icon path={icons.mdiInformationOutline} size={0.7} /></span>
          <div>{$_("Line.ContextInfoPollingDetail") || "情報表示ポーリング詳細"}</div>
        </div>
      {/if}
      {#if linePid1 && linePid2 && !lineNid1.startsWith("NET:") && !lineNid2.startsWith("NET:")}
        <!-- svelte-ignore a11y-no-static-element-interactions -->
        <div
          class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 hover:bg-slate-700/80 hover:text-white text-slate-300"
          onclick={openLineCorrelation}
        >
          <span class="text-indigo-400"><Icon path={icons.mdiChartScatterPlot} size={0.7} /></span>
          <div>{$_("Line.ContextCorrelation") || "2ノード間の相関分析"}</div>
        </div>
      {/if}
      {#if !isLocked}
        <div class="border-t border-slate-700/60 my-1"></div>
        {#if !confirmDisconnectLine}
          <!-- svelte-ignore a11y-no-static-element-interactions -->
          <div
            class="flex items-center space-x-2.5 px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors duration-150 text-rose-400 hover:bg-rose-500/20 hover:text-rose-300"
            onclick={(e) => {
              e.stopPropagation();
              confirmDisconnectLine = true;
            }}
          >
            <span class="text-rose-400"><Icon path={icons.mdiLanDisconnect} size={0.7} /></span>
            <div>{$_("Line.ContextDisconnect") || "ラインを切断"}</div>
          </div>
        {:else}
          <!-- svelte-ignore a11y-no-static-element-interactions -->
          <div
            class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-rose-950/60 border border-rose-500/40"
            onclick={(e) => e.stopPropagation()}
          >
            <span class="text-rose-300 font-semibold truncate">{$_("Line.DisconnectConfirmShort") || "切断?"}</span>
            <div class="flex items-center gap-1 shrink-0">
              <button
                type="button"
                class="px-2 py-0.5 rounded bg-rose-600 hover:bg-rose-500 text-white font-semibold transition-colors"
                onclick={execDisconnectLine}
              >
                {$_("Line.Disconnect")}
              </button>
              <button
                type="button"
                class="px-2 py-0.5 rounded bg-slate-700 hover:bg-slate-600 text-slate-200 transition-colors"
                onclick={() => {
                  confirmDisconnectLine = false;
                }}
              >
                {$_("Line.Cancel")}
              </button>
            </div>
          </div>
        {/if}
      {/if}
    </div>
  </div>
{/if}

<Discover
  bind:show={showDiscover}
  posX={mapPosX}
  posY={mapPosY}
  on:close={() => {
    setMapReadOnly(false);
    refreshMap();
  }}
/>

<Node
  bind:show={showEditNode}
  nodeID={selectedNode}
  posX={mapPosX}
  posY={mapPosY}
  on:close={(e) => {
    setMapReadOnly(false);
    refreshMap();
  }}
/>

<Line
  bind:show={showEditLine}
  nodeID1={selectedLineNode1}
  nodeID2={selectedLineNode2}
  id={selectedLineID}
  on:close={(e) => {
    setMapReadOnly(false);
    refreshMap();
  }}
/>

<DrawItem
  bind:show={showEditDrawItem}
  id={selectedDrawItem}
  posX={mapPosX}
  posY={mapPosY}
  on:close={(e) => {
    setMapReadOnly(false);
    refreshMap();
  }}
/>

<Network
  bind:show={showEditNetwork}
  id={selectedNetwork}
  template={networkTemplate}
  posX={mapPosX}
  posY={mapPosY}
  on:close={(e) => {
    networkTemplate = undefined;
    setMapReadOnly(false);
    refreshMap();
  }}
/>

<NetworkReport
  bind:show={showNetworkReport}
  id={selectedNetwork}
  on:close={(e) => {
    setMapReadOnly(false);
    refreshMap();
  }}
/>

<NetworkLines
  bind:show={showNetworkLines}
  id={selectedNetwork}
  on:close={(e) => {
    setMapReadOnly(false);
    refreshMap();
  }}
  on:editLine={(e) => {
    selectedLineID = e.detail;
    selectedLineNode1= "";
    selectedLineNode2= "";
    showEditLine = true;
    setMapReadOnly(true);
  }}
/>

<NeighborNetworksAndLines
  bind:show={showNeighborNetworksAndLines}
  id={selectedNeighborTarget}
  on:close={(e) => {
    setMapReadOnly(false);
    refreshMap();
  }}
  on:addNetwork={(e) => {
    networkTemplate = e.detail;
    showEditNetwork = true;
    setMapReadOnly(true);
  }}
/>

<NodeReport bind:show={showNodeReport} id={selectedNode}
  on:close={(e) => {
    setMapReadOnly(false);
    refreshMap();
  }}
/>

<NodeDiagnoseDialog bind:show={showAIDiagnose} nodeID={selectedNode} />

<NodePolling
  bind:show={showPolling}
  nodeID={selectedNode}
  on:close={(e) => {
    setMapReadOnly(false);
    refreshMap();
  }}
/>

<Ping 
  bind:show={showPing} 
  nodeID={selectedNode}
  on:close={(e) => {
    setMapReadOnly(false);
  }}
/>

<MIBBrowser 
  bind:show={showMibBr}
  nodeID={selectedNode}
  on:close={(e) => {
    setMapReadOnly(false);
  }}
/>

<GNMITool
  bind:show={showGNMITool}
  nodeID={selectedNode}
  on:close={(e) => {
    setMapReadOnly(false);
  }}
/>

<Modal bind:open={showGrid} size="sm" dismissable={false} outsideclose={false} class="w-full">
  <form class="flex flex-col space-y-4" action="#">
    <h3 class="mb-1 font-medium text-gray-900 dark:text-white">
      {$_("Map.Grid")}
    </h3>
    <Label class="space-y-2 text-xs">
      <span>{$_("Map.GridSize")} </span>
      <Input
        class="h-9 w-24 text-right text-xs"
        type="number"
        min={20}
        max={120}
        step={1}
        bind:value={gridSize}
        size="sm"
      />
    </Label>
    <div class="flex justify-end space-x-2 mr-2">
      <GradientButton
        color="red"
        type="button"
        onclick={() => {
          showGrid = false;
          grid(gridSize, false);
        }}
        size="xs"
      >
        <Icon path={icons.mdiRun} size={1} />
        {$_("Map.Exec")}
      </GradientButton>
      <GradientButton
        shadow
        color="lime"
        type="button"
        onclick={() => {
          showGrid = false;
          grid(gridSize, true);
        }}
        size="xs"
      >
        <Icon path={icons.mdiTestTube} size={1} />
        {$_("Map.Test")}
      </GradientButton>
      <GradientButton
        shadow
        color="teal"
        type="button"
        onclick={() => {
          showGrid = false;
        }}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_("Map.Cancel")}
      </GradientButton>
    </div>
  </form>
</Modal>

<BackImageModal bind:show={showEditBackImage} onSave={refreshMap} />

<PollingReport bind:show={showPollingReport} id={detailPollingID} />

<Modal
  bind:open={showCorrelationModal}
  size="xl"
  dismissable={true}
  outsideclose={false}
  class="w-full h-[88vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <div class="flex-1 min-h-0 flex flex-col space-y-2 overflow-hidden">
    <div class="shrink-0 flex items-center justify-between border-b border-gray-200 dark:border-gray-700 pb-2">
      <span class="text-sm font-semibold text-gray-800 dark:text-gray-100">
        {$_("Correlation.ModalTitle") || "ポーリング間相関分析"}
      </span>
    </div>
    <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1">
      {#if showCorrelationModal}
        <Correlation
          modalMode={true}
          initialMode="pair"
          initialPollingID1={corrPollingID1}
          initialPollingID2={corrPollingID2}
        />
      {/if}
    </div>
  </div>
</Modal>

{#if hoveredLine && !showLineMenu && !showMapMenu && !showNodeMenu && !showDrawItemMenu && !showNetworkMenu && !showFormatNodesMenu && !hasOpenDialog}
  {@const hlNid1 = hoveredLine.NodeID1 || ""}
  {@const hlNid2 = hoveredLine.NodeID2 || ""}
  {@const hlPid1 = hoveredLine.PollingID1 || ""}
  {@const hlPid2 = hoveredLine.PollingID2 || ""}
  {@const hlInfo = formatLineDisplayInfo(hoveredLine)}
  <div
    class="pointer-events-none fixed z-40 min-w-[210px] max-w-[300px] rounded-xl border border-slate-200 dark:border-slate-700/80 bg-white/95 dark:bg-slate-900/95 px-3 py-2.5 text-[11px] shadow-xl backdrop-blur-md space-y-1.5"
    style="left: {hoverX}px; top: {hoverY}px;"
  >
    <div class="font-bold text-slate-800 dark:text-slate-100 truncate">
      {getLineEndpointName(hlNid1)} ↔ {getLineEndpointName(hlNid2)}
    </div>
    {#if hlPid1}
      <div class="flex items-center gap-1.5 text-slate-600 dark:text-slate-300 truncate">
        <span class="h-2 w-2 rounded-full shrink-0" style="background-color: {getStateColor(hoveredLine.State1 || hoveredLine.State || 'normal')}"></span>
        <span class="truncate">{getLineEndpointName(hlNid1)}: {getLinePollingLabel(hlNid1, hlPid1)}</span>
      </div>
    {/if}
    {#if hlPid2}
      <div class="flex items-center gap-1.5 text-slate-600 dark:text-slate-300 truncate">
        <span class="h-2 w-2 rounded-full shrink-0" style="background-color: {getStateColor(hoveredLine.State2 || hoveredLine.State || 'normal')}"></span>
        <span class="truncate">{getLineEndpointName(hlNid2)}: {getLinePollingLabel(hlNid2, hlPid2)}</span>
      </div>
    {/if}
    {#if hlInfo}
      <div class="pt-1 border-t border-slate-200 dark:border-slate-800 font-mono text-[10px] text-cyan-700 dark:text-cyan-300 truncate">
        {hlInfo}
      </div>
    {/if}
  </div>
{/if}

<Modal bind:open={showExportModal} size="md" dismissable={false} outsideclose={false} class="w-full">
  <div class="p-6">
    <h3 class="text-lg font-bold text-sky-400 mb-2">{$_("Map.ExportTitle")}</h3>
    <p class="text-slate-300 text-sm mb-6">{$_("Map.ExportDesc")}</p>
    
    <div class="grid grid-cols-2 gap-3 mb-6">
      <button onclick={() => handleExport('png')} class="flex flex-col items-start p-3 bg-slate-700 hover:bg-slate-650 rounded-xl transition duration-150 text-left border border-slate-600 w-full">
        <span class="text-sm font-semibold text-slate-100">{$_("Map.ExportPng")}</span>
        <span class="text-xs text-slate-400">{$_("Map.ExportPngDesc")}</span>
      </button>
      <button onclick={() => handleExport('svg')} class="flex flex-col items-start p-3 bg-slate-700 hover:bg-slate-650 rounded-xl transition duration-150 text-left border border-slate-600 w-full">
        <span class="text-sm font-semibold text-slate-100">{$_("Map.ExportSvg")}</span>
        <span class="text-xs text-slate-400">{$_("Map.ExportSvgDesc")}</span>
      </button>
      <button onclick={() => handleExport('pdf')} class="flex flex-col items-start p-3 bg-slate-700 hover:bg-slate-650 rounded-xl transition duration-150 text-left border border-slate-600 w-full">
        <span class="text-sm font-semibold text-slate-100">{$_("Map.ExportPdf")}</span>
        <span class="text-xs text-slate-400">{$_("Map.ExportPdfDesc")}</span>
      </button>
      <button onclick={() => handleExport('drawio')} class="flex flex-col items-start p-3 bg-slate-700 hover:bg-slate-650 rounded-xl transition duration-150 text-left border border-slate-600 w-full">
        <span class="text-sm font-semibold text-slate-100">{$_("Map.ExportDrawio")}</span>
        <span class="text-xs text-slate-400">{$_("Map.ExportDrawioDesc")}</span>
      </button>
      <button onclick={() => handleExport('json_map')} class="flex flex-col items-start p-3 bg-slate-700 hover:bg-slate-650 rounded-xl transition duration-150 text-left border border-slate-600 w-full">
        <span class="text-sm font-semibold text-slate-100">{$_("Map.ExportJsonMap")}</span>
        <span class="text-xs text-slate-400">{$_("Map.ExportJsonMapDesc")}</span>
      </button>
      <button onclick={() => handleExport('netjson')} class="flex flex-col items-start p-3 bg-slate-700 hover:bg-slate-650 rounded-xl transition duration-150 text-left border border-slate-600 w-full">
        <span class="text-sm font-semibold text-slate-100">{$_("Map.ExportNetJSON") || "NetJSON (OpenWISP)"}</span>
        <span class="text-xs text-slate-400">{$_("Map.ExportNetJSONDesc") || "NetworkGraph JSON 形式"}</span>
      </button>
      <button onclick={() => handleExport('plantuml')} class="flex flex-col items-start p-3 bg-slate-700 hover:bg-slate-650 rounded-xl transition duration-150 text-left border border-slate-600 w-full">
        <span class="text-sm font-semibold text-slate-100">{$_("Map.ExportPlantUML") || "PlantUML (nwdiag)"}</span>
        <span class="text-xs text-slate-400">{$_("Map.ExportPlantUMLDesc") || "サブネット構成図 .puml 形式"}</span>
      </button>
      <button onclick={() => handleExport('csv')} class="flex flex-col items-start p-3 bg-slate-700 hover:bg-slate-650 rounded-xl transition duration-150 text-left border border-slate-600 w-full">
        <span class="text-sm font-semibold text-slate-100">{$_("Map.ExportCsv")}</span>
        <span class="text-xs text-slate-400">{$_("Map.ExportCsvDesc")}</span>
      </button>
      <button onclick={() => handleExport('excel')} class="flex flex-col items-start p-3 bg-indigo-950/30 hover:bg-indigo-900/50 border border-indigo-800/50 rounded-xl transition duration-150 text-left col-span-2 w-full">
        <span class="text-sm font-semibold text-indigo-200">{$_("Map.ExportExcel")}</span>
        <span class="text-xs text-indigo-400">{$_("Map.ExportExcelDesc")}</span>
      </button>
    </div>
    
    <div class="flex justify-end">
      <GradientButton
        shadow
        color="teal"
        type="button"
        onclick={() => {
          showExportModal = false;
        }}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_("Map.Cancel")}
      </GradientButton>
    </div>
  </div>
</Modal>

{#if showToast}
  <!-- svelte-ignore a11y-no-static-element-interactions -->
  <div
    class="fixed bottom-6 left-1/2 -translate-x-1/2 z-50 flex items-center space-x-3 bg-slate-900/95 text-white px-4 py-2.5 rounded-xl shadow-2xl border border-slate-700/80 backdrop-blur-md text-xs select-none"
  >
    <span class="text-emerald-400"><Icon path={icons.mdiCheckCircleOutline} size={0.8} /></span>
    <span class="font-medium text-slate-200">{toastMessage}</span>
    <button
      type="button"
      class="px-2.5 py-1 bg-amber-500/20 hover:bg-amber-500/30 text-amber-300 rounded font-semibold border border-amber-500/30 transition duration-150"
      onclick={doUndoAutoLayout}
    >
      {$_("Map.Undo")}
    </button>
  </div>
{/if}

<svelte:window
  onclick={() => {
    hideAllMenus();
    refreshCount = 0;
  }}
/>
