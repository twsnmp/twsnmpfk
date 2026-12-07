<script lang="ts">
  import "maplibre-gl/dist/maplibre-gl.css";
  import { Map, NavigationControl, Marker } from "maplibre-gl";
  import { GradientButton, Modal, Label, Select} from "flowbite-svelte";
  import { getIcon, getStateColor } from "./common";
  import {Icon} from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { onMount, onDestroy } from "svelte";
  import {
    GetNodes,
    GetLines,
    GetLocConf,
    UpdateLocConf,
    UpdateNodeLoc,
    GetSettings,
  } from "../../wailsjs/go/main/App";
  import Node from "./Node.svelte";
  import NodeReport from "./NodeReport.svelte";
  import NodePolling from "./NodePolling.svelte";
  import { _ } from "svelte-i18n";

  let showEditNode = false;
  let showNodeReport = false;
  let showPolling = false;
  let selectedNode = "";
  let nodes: any = undefined;
  let lines: any[] = [];
  let showLinks = true;
  let linkSvg: SVGSVGElement | null = null;
  let linkSegments: { c1: [number, number]; c2: [number, number]; color: string; width: number }[] = [];
  let map :any= undefined;
  let markers: any = [];
  let locConf: any = undefined;
  let nodeList: any = undefined;
  let showAddNode = false;
  let addNodeID = "";
  let lastLoc = "";
  let timer: any = undefined;
  let lock = false;

  $: hasOpenDialog = showEditNode || showNodeReport || showPolling || showAddNode;

  let prevHasOpenDialog = false;
  $: {
    if (prevHasOpenDialog && !hasOpenDialog) {
      refresh();
    } else if (!prevHasOpenDialog && hasOpenDialog) {
      if (timer) {
        clearTimeout(timer);
        timer = undefined;
      }
    }
    prevHasOpenDialog = hasOpenDialog;
  }

  const refresh = async () => {
    if (timer) {
      clearTimeout(timer);
      timer = undefined;
    }
    if (hasOpenDialog) {
      return;
    }
    if (!map) {
      await makeMap();
    }
    if (!map) {
      return;
    }
    if (markers && Array.isArray(markers)) {
      for (const m of markers) {
        if (m && typeof m.remove === "function") {
          m.remove();
        }
      }
    }
    markers = [];
    nodeList = [];
    const [loadedNodes, loadedLines] = await Promise.all([
      GetNodes(),
      GetLines().catch(() => []),
    ]);
    nodes = loadedNodes;
    lines = Array.isArray(loadedLines) ? loadedLines : [];
    for (const k in nodes) {
      if (getValidLngLat(nodes[k].Loc)) {
        addNodeMarker(nodes[k]);
      } else {
        nodeList.push({
          name: nodes[k].Name,
          value: k,
        });
      }
    }
    syncTopologyLinksLayer();
    timer = setTimeout(refresh, 1000 * 30);
  };

  const getValidLngLat = (loc: string): [number, number] | null => {
    if (!loc) {
      return null;
    }
    const a = loc.split(",");
    if (a.length < 2) {
      return null;
    }
    const lng = Number(a[0].trim());
    const lat = Number(a[1].trim());
    if (isNaN(lng) || isNaN(lat)) {
      return null;
    }
    if (lng < -180 || lng > 180 || lat < -90 || lat > 90) {
      return null;
    }
    if (lng === 0 && lat === 0) {
      return null;
    }
    return [lng, lat];
  };

  const getLngLat = (loc: string): [number, number] => {
    return getValidLngLat(loc) || [0, 0];
  };

  const renderSvgLinks = () => {
    if (!map) {
      return;
    }
    if (!linkSvg) {
      const container = typeof map.getCanvasContainer === "function" ? map.getCanvasContainer() : null;
      if (!container) {
        return;
      }
      linkSvg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
      linkSvg.style.position = "absolute";
      linkSvg.style.top = "0";
      linkSvg.style.left = "0";
      linkSvg.style.width = "100%";
      linkSvg.style.height = "100%";
      linkSvg.style.pointerEvents = "none";
      linkSvg.style.zIndex = "1";
      container.appendChild(linkSvg);
    }
    if (!showLinks || linkSegments.length === 0) {
      linkSvg.replaceChildren();
      return;
    }
    const frag = document.createDocumentFragment();
    for (const seg of linkSegments) {
      const p1 = map.project(seg.c1);
      const p2 = map.project(seg.c2);
      const lineEl = document.createElementNS("http://www.w3.org/2000/svg", "line");
      lineEl.setAttribute("x1", String(p1.x));
      lineEl.setAttribute("y1", String(p1.y));
      lineEl.setAttribute("x2", String(p2.x));
      lineEl.setAttribute("y2", String(p2.y));
      lineEl.setAttribute("stroke", seg.color);
      lineEl.setAttribute("stroke-width", String(seg.width));
      lineEl.setAttribute("stroke-opacity", "0.85");
      lineEl.setAttribute("stroke-linecap", "round");
      frag.appendChild(lineEl);
    }
    linkSvg.replaceChildren(frag);
  };

  const syncTopologyLinksLayer = () => {
    if (!map) {
      return;
    }
    const nodeCoordMap = new globalThis.Map<string, [number, number]>();
    if (nodes) {
      for (const k in nodes) {
        const coords = getValidLngLat(nodes[k]?.Loc);
        if (coords) {
          nodeCoordMap.set(nodes[k].ID || k, coords);
        }
      }
    }

    const segments: { c1: [number, number]; c2: [number, number]; color: string; width: number }[] = [];
    if (showLinks) {
      for (const l of lines) {
        const id1 = l.NodeID1 || "";
        const id2 = l.NodeID2 || "";
        const c1 = nodeCoordMap.get(id1);
        const c2 = nodeCoordMap.get(id2);
        if (c1 && c2) {
          const st = (l.State || "normal").toLowerCase();
          const color = getStateColor(st);
          const width = Math.max(2, Math.min(8, l.Width || 2));
          segments.push({ c1, c2, color, width });
        }
      }
    }

    linkSegments = segments;
    renderSvgLinks();
  };

  const addNodeMarker = (n:any) => {
    if (!map) {
      return;
    }
    const icon = getIcon(n.Icon);
    const color = getStateColor(n.State);
    const divSize = (locConf?.IconSize || 24) + 8;
    const iconSize = locConf?.IconSize || 24;
    const nodeDiv = document.createElement("div");
    nodeDiv.classList.add("node");
    nodeDiv.style.width = `${divSize}px`;
    nodeDiv.style.height = `${divSize}px`;
    nodeDiv.innerHTML = `
    <div class="icon" style="height: ${divSize}px;width: ${divSize}px;background-color: ${color}; color: white;font-size: ${
      iconSize
    }px;text-align: center;line-height: ${divSize}px;">
			<span class="mdi ${icon}"></span>
		</div>
		<div style="position: absolute; top: ${divSize + 2}px; left: 50%; transform: translateX(-50%); white-space: nowrap; font-size: ${iconSize / 2}px; text-align: center;">${
      n.Name
    }</div>`;
    nodeDiv.onclick = () => {
      if(lock) {
        return;
      }
      if (nodeDiv.classList.contains("selected")) {
        nodeDiv.classList.remove("selected");
        selectedNode = "";
      } else {
        for (const e of document.getElementsByClassName("node")) {
          e.classList.remove("selected");
        }
        nodeDiv.classList.add("selected");
        selectedNode = n.ID;
      }
    };

    const marker = new Marker({ draggable: true, element: nodeDiv })
      .setLngLat(getLngLat(n.Loc))
      .addTo(map);
    marker.on("drag", (e: any) => {
      if (lock) {
        return;
      }
      const loc = e.target.getLngLat();
      n.Loc = loc.lng + "," + loc.lat;
      syncTopologyLinksLayer();
    });
    marker.on("dragend", (e: any) => {
      if (lock) {
        return;
      }
      const loc = e.target.getLngLat();
      const newLoc = loc.lng + "," + loc.lat;
      n.Loc = newLoc;
      UpdateNodeLoc(n.ID, newLoc);
      syncTopologyLinksLayer();
    });
    markers.push(marker);
  };

  const makeMap = async () => {
    // style: "https://tile.openstreetmap.jp/styles/osm-bright-ja/style.json",
    locConf = await GetLocConf();
    if (!locConf || !locConf.Style || !locConf.Style.trim()) {
      return;
    }
    let s = locConf.Style;
    if (locConf.Style && locConf.Style.trim().startsWith("{")) {
      try {
        s = JSON.parse(locConf.Style);
      } catch (e) {
        console.error("Failed to parse map style JSON", e);
        return;
      }
    }
    try {
      linkSvg = null;
      map = new Map({
        container: "map",
        style: s,
        center: getLngLat(locConf.Center),
        zoom: locConf.Zoom,
      });
      map.on("move", renderSvgLinks);
      map.on("zoom", renderSvgLinks);
      map.on("resize", renderSvgLinks);
      map.on("load", renderSvgLinks);
      map.on("contextmenu", (e: any) => {
        if(lock) {
          return;
        }
        lastLoc = e.lngLat.lng + "," + e.lngLat.lat;
        if (lastLoc != "") {
          showAddNode = true;
        }
      });
      map.addControl(
        new NavigationControl({
          visualizePitch: true,
        })
      );
    } catch (e) {
      console.error("Failed to initialize map", e);
      map = undefined;
      return;
    }
    const setting = await GetSettings();
    lock = setting.Lock != "";
  };

  const edit = () => {
    if (!selectedNode || lock) {
      return;
    }
    showEditNode = true;
  };

  const report = () => {
    if (!selectedNode) {
      return;
    }
    showNodeReport = true;
  };

  const polling = () => {
    if (!selectedNode) {
      return;
    }
    showPolling = true;
  };

  const add = async () => {
    if (!addNodeID || !lastLoc) {
      return;
    }
    await UpdateNodeLoc(addNodeID, lastLoc);
    showAddNode = false;
    refresh();
  };

  const del = async () => {
    if (!selectedNode || lock) {
      return;
    }
    await UpdateNodeLoc(selectedNode, "");
    refresh();
  };

  let inSaveDef = false;
  const saveDef = async() => {
    if (!map || lock) {
      return;
    }
    inSaveDef = true;
    const c = map.getCenter();
    locConf.Zoom = map.getZoom();
    locConf.Center = c.lng + "," + c.lat;
    await UpdateLocConf(locConf);
    inSaveDef = false;
  };

  onMount(() => {
    refresh();
  });

  onDestroy(() => {
    if (markers && Array.isArray(markers)) {
      for (const m of markers) {
        if (m && typeof m.remove === "function") {
          m.remove();
        }
      }
    }
    markers = [];
    if (linkSvg) {
      linkSvg.remove();
      linkSvg = null;
    }
    if (map) {
      map.remove();
      map = undefined;
    }
    if (timer) {
      clearTimeout(timer);
      timer = undefined;
    }
  });
</script>

<div class="flex flex-col max-h-[calc(100vh-50px)] overflow-y-auto pb-2">
  <div class="mx-2 mt-2">
    <div id="map"></div>
  </div>
  <div class="flex justify-end space-x-2 mr-2 py-2">
    {#if selectedNode != ""}
      {#if !lock}
        <GradientButton
          shadow
          color="blue"
          type="button"
          onclick={edit}
          size="xs"
        >
          <Icon path={icons.mdiPencil} size={1} />
          {$_('Location.Edit')}
        </GradientButton>
        <GradientButton
          shadow
          color="blue"
          type="button"
          onclick={polling}
          size="xs"
        >
          <Icon path={icons.mdiLanCheck} size={1} />
          {$_('Location.Polling')}
        </GradientButton>
        <GradientButton
          shadow
          color="red"
          type="button"
          onclick={del}
          size="xs"
        >
          <Icon path={icons.mdiTrashCan} size={1} />
          {$_('Location.Del')}
        </GradientButton>
      {/if}
      <GradientButton
        shadow
        color="green"
        type="button"
        onclick={report}
        size="xs"
      >
        <Icon path={icons.mdiChartBar} size={1} />
        {$_('Location.Report')}
      </GradientButton>
    {/if}
    {#if !lock}
      <GradientButton
        shadow
        type="button"
        color="red"
        disabled={inSaveDef}
        onclick={saveDef}
        size="xs"
      >
        <Icon path={icons.mdiContentSave} size={1} />
        {$_('Location.SaveDef')}
      </GradientButton>
    {/if}
    <GradientButton
      shadow
      type="button"
      color={showLinks ? "green" : "alternative"}
      onclick={() => {
        showLinks = !showLinks;
        syncTopologyLinksLayer();
      }}
      size="xs"
    >
      <Icon path={icons.mdiShareVariant} size={1} />
      {$_("Location.ShowLinks") || "リンク表示"}
    </GradientButton>
    <GradientButton
      shadow
      type="button"
      color="teal"
      onclick={refresh}
      size="xs"
    >
      <Icon path={icons.mdiRecycle} size={1} />
      {$_('Location.Reload')}
    </GradientButton>
  </div>
</div>

<Node bind:show={showEditNode}
  nodeID={selectedNode}
  on:close={(e) => {
    refresh();
  }}
/>

<NodeReport bind:show={showNodeReport} id={selectedNode} />
<NodePolling bind:show={showPolling} nodeID={selectedNode} />


<Modal bind:open={showAddNode} size="sm" dismissable={false} outsideclose={false}>
  <form class="flex flex-col space-y-4" action="#">
    <h3 class="mb-1 font-medium text-gray-900 dark:text-white">{$_('Location.SelectNode')}</h3>
    <Label class="space-y-2 text-xs">
      <span> {$_('Location.Node')} </span>
      <Select
        items={nodeList}
        bind:value={addNodeID}
        placeholder="{$_('Location.SelectNode')}"
        size="sm"
      />
    </Label>
    <div class="flex justify-end space-x-2 mr-2">
      <GradientButton
        shadow
        color="blue"
        type="button"
        onclick={add}
        size="xs"
      >
        <Icon path={icons.mdiContentSave} size={1} />
        {$_('Location.Add')}
      </GradientButton>
      <GradientButton
        shadow
        type="button"
        color="teal"
        onclick={() => {
          showAddNode = false;
        }}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_('Location.Cancel')}
      </GradientButton>
    </div>
  </form>
</Modal>

<style>
  #map {
    height: 80vh;
    max-height: calc(100vh - 120px);
    width: 95vw;
    margin: 0 auto;
  }
  :global(div.node.selected div.icon) {
    border: 2px solid #00f;
  }
  :global(.maplibregl-marker) {
    z-index: 2;
  }
</style>
