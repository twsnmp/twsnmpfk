<script lang="ts">
  import {
    Modal,
    GradientButton,
    Spinner,
    Badge,
    Alert,
  } from "flowbite-svelte";
  import { createEventDispatcher, onDestroy, tick } from "svelte";
  import {
    FindNeighborNetworksAndLines,
    FindNeighborNetworksAndLinesWithAI,
    ConnectLines,
    GetNode,
    GetPolling,
    GetNetwork,
    UpdateLine,
  } from "../../wailsjs/go/main/App";
  import { EventsOn, EventsOff } from "../../wailsjs/runtime/runtime";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { getTableLang } from "./common";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import { _ } from "svelte-i18n";
  import type { datastore } from "wailsjs/go/models";

  export let show: boolean = false;
  export let id: string = "";

  let networkData: any = [];
  let lineData: any = [];
  let rawLines: any = [];
  let networkTable: any = undefined;
  let lineTable: any = undefined;
  let networkSelectedCount = 0;
  let lineSelectedCount = 0;
  let wait = false;
  let resp: any = undefined;
  let isNodeMode = false;
  let progressLogs: any[] = [];
  let currentStatusText = "";
  let diagnostics: any[] = [];
  let showDiagDetails = false;

  const formatDiagHint = (diag: any): string => {
    const msg = String(diag?.Message || "");
    const lower = msg.toLowerCase();
    if (
      lower.includes("unauthenticated") ||
      lower.includes("unable to authenticate") ||
      lower.includes("permission denied") ||
      lower.includes("permissiondenied") ||
      lower.includes("no ssh authentication")
    ) {
      return $_("NeighborNetworksAndLines.HintAuthError");
    }
    if (lower.includes("connection refused") || lower.includes("unavailable")) {
      return $_("NeighborNetworksAndLines.HintConnectRefused");
    }
    if (lower.includes("timeout") || lower.includes("deadline exceeded")) {
      return $_("NeighborNetworksAndLines.HintTimeout");
    }
    if (lower.includes("host key") || lower.includes("keys are insecure")) {
      return $_("NeighborNetworksAndLines.HintHostKey");
    }
    return "";
  };

  const handleProgress = (ev: any) => {
    if (!ev) return;
    const proto = (ev.Protocol || "").toUpperCase();
    const target = ev.TargetName
      ? `${ev.TargetName}${ev.TargetIP ? ` (${ev.TargetIP})` : ""}`
      : ev.TargetIP || "";
    if (ev.Phase === "infer") {
      currentStatusText = $_("NeighborNetworksAndLines.PhaseInfer");
    } else if (ev.Phase === "done") {
      currentStatusText = $_("NeighborNetworksAndLines.PhaseDone");
      return;
    } else if (ev.Status === "running") {
      currentStatusText = target
        ? `${target} — ${proto}: ${ev.Message || ""}`
        : `${proto}: ${ev.Message || ""}`;
    }
    // Keep completed/error/skipped events and latest running event in the log
    if (ev.Status !== "running") {
      progressLogs = [...progressLogs, ev];
    }
  };

  onDestroy(() => {
    EventsOff("topology_progress");
  });

  const dispatch = createEventDispatcher();

  const parseLines = async (lines: any[]) => {
    rawLines = lines || [];
    const data = [];
    for (let i = 0; i < rawLines.length; i++) {
      const l = rawLines[i];
      const n1 = l.NodeID1.startsWith("NET:")
        ? await GetNetwork(l.NodeID1.replace("NET:", ""))
        : await GetNode(l.NodeID1);
      const n2 = l.NodeID2.startsWith("NET:")
        ? await GetNetwork(l.NodeID2.replace("NET:", ""))
        : await GetNode(l.NodeID2);
      let p1 = l.PollingID1;
      let p2 = l.PollingID2;

      if (!l.NodeID1.startsWith("NET:")) {
        const p = await GetPolling(p1);
        if (p) {
          p1 = p.Name;
        }
      } else if (n1) {
        for (const p of (n1 as datastore.NetworkEnt).Ports || []) {
          if (p.ID === p1) {
            p1 = p.Name;
            break;
          }
        }
      }

      if (!l.NodeID2.startsWith("NET:")) {
        const p = await GetPolling(p2);
        if (p) {
          p2 = p.Name;
        }
      } else if (n2) {
        for (const p of (n2 as datastore.NetworkEnt).Ports || []) {
          if (p.ID === p2) {
            p2 = p.Name;
            break;
          }
        }
      }

      data.push({
        Index: i,
        Node1: n1 ? n1.Name : "",
        Node2: n2 ? n2.Name : "",
        Polling1: p1,
        Polling2: p2,
        Confidence: l.Confidence || "strict",
        Reason: l.Reason || l.Info || "",
      });
    }
    return data;
  };

  const onOpen = async () => {
    wait = true;
    networkData = [];
    lineData = [];
    rawLines = [];
    progressLogs = [];
    diagnostics = [];
    showDiagDetails = false;
    currentStatusText = $_("NeighborNetworksAndLines.PhaseStart");

    EventsOff("topology_progress");
    EventsOn("topology_progress", handleProgress);

    if (id.startsWith("NODE:")) {
      isNodeMode = true;
    } else if (id.startsWith("NET:")) {
      isNodeMode = false;
    } else {
      const node = await GetNode(id);
      isNodeMode = !!node;
    }

    const cleanID = id.replace(/^(NODE:|NET:)/, "");
    try {
      resp = await FindNeighborNetworksAndLines(
        isNodeMode ? "NODE:" + cleanID : cleanID,
      );
      if (resp && resp.Diagnostics) {
        diagnostics = resp.Diagnostics;
        if (diagnostics.some((d: any) => d.Status === "error")) {
          showDiagDetails = true;
        }
      }
      if (!isNodeMode && resp && resp.Networks) {
        for (let i = 0; i < resp.Networks.length; i++) {
          const n = resp.Networks[i];
          networkData.push({
            Index: i,
            Name: n.Name,
            IP: n.IP,
            SystemID: n.SystemID,
            Descr: n.Descr,
          });
        }
      }
      if (resp && resp.Lines) {
        lineData = await parseLines(resp.Lines);
      }
    } finally {
      EventsOff("topology_progress");
      wait = false;
    }
    if (!isNodeMode) {
      showNetworkTable();
    }
    showLineTable();
  };

  const runAI = async () => {
    wait = true;
    progressLogs = [];
    currentStatusText = $_("NeighborNetworksAndLines.PhaseAI");
    EventsOff("topology_progress");
    EventsOn("topology_progress", handleProgress);
    const cleanID = id.replace(/^(NODE:|NET:)/, "");
    try {
      resp = await FindNeighborNetworksAndLinesWithAI(isNodeMode ? ("NODE:" + cleanID) : ("NET:" + cleanID));
      if (resp && resp.Diagnostics && resp.Diagnostics.length > 0) {
        diagnostics = resp.Diagnostics;
        if (diagnostics.some((d: any) => d.Status === "error")) {
          showDiagDetails = true;
        }
      }
      if (resp && resp.Lines) {
        lineData = await parseLines(resp.Lines);
      }
    } finally {
      EventsOff("topology_progress");
      wait = false;
    }
    showLineTable();
  };

  const close = () => {
    EventsOff("topology_progress");
    show = false;
    dispatch("close", {});
  };

  const networkColumns = [
    {
      data: "Name",
      title: $_("NodeList.Name"),
      width: "30%",
    },
    {
      data: "IP",
      title: "IP",
      width: "10%",
    },
    {
      data: "SystemID",
      title: "ID",
      width: "10%",
    },
    {
      data: "Descr",
      title: $_("NeighborNetworksAndLines.Descr"),
      width: "50%",
    },
  ];

  const showNetworkTable = async () => {
    if (isNodeMode) return;
    await tick();
    if (networkTable && DataTable.isDataTable("#networkTable")) {
      networkTable.off("select");
      networkTable.off("deselect");
      networkTable.destroy();
      networkTable = undefined;
    }
    networkSelectedCount = 0;
    networkTable = new DataTable("#networkTable", {
      destroy: true,
      columns: networkColumns,
      data: networkData,
      paging: false,
      searching: false,
      ordering: false,
      info: false,
      scrollY: "25vh",
      language: getTableLang(),
      select: {
        style: "single",
      },
    });
    networkTable.on("select", () => {
      if (!networkTable) return;
      networkSelectedCount = networkTable.rows({ selected: true }).count();
    });
    networkTable.on("deselect", () => {
      if (!networkTable) return;
      networkSelectedCount = networkTable.rows({ selected: true }).count();
    });
  };

  const lineColumns = [
    {
      data: "Confidence",
      title: $_("NeighborNetworksAndLines.Confidence"),
      width: "10%",
      render: (data: string) => {
        if (data === "strict") {
          return `<span class="bg-blue-100 text-blue-800 text-xs font-semibold px-2 py-0.5 rounded dark:bg-blue-900 dark:text-blue-200">${$_("NeighborNetworksAndLines.Strict")}</span>`;
        }
        return `<span class="bg-amber-100 text-amber-800 text-xs font-semibold px-2 py-0.5 rounded dark:bg-amber-900 dark:text-amber-200">${$_("NeighborNetworksAndLines.Speculative")}</span>`;
      },
    },
    {
      data: "Reason",
      title: $_("NeighborNetworksAndLines.Reason"),
      width: "15%",
    },
    {
      data: "Node1",
      title: $_("Line.Node1"),
      width: "20%",
    },
    {
      data: "Polling1",
      title: $_("Line.Polling1"),
      width: "18%",
    },
    {
      data: "Node2",
      title: $_("Line.Node2"),
      width: "20%",
    },
    {
      data: "Polling2",
      title: $_("Line.Polling2"),
      width: "17%",
    },
  ];

  const showLineTable = async () => {
    await tick();
    if (lineTable && DataTable.isDataTable("#lineTable")) {
      lineTable.off("select");
      lineTable.off("deselect");
      lineTable.destroy();
      lineTable = undefined;
    }
    lineSelectedCount = 0;
    lineTable = new DataTable("#lineTable", {
      destroy: true,
      columns: lineColumns,
      data: lineData,
      paging: false,
      searching: false,
      ordering: false,
      info: false,
      scrollY: isNodeMode ? "50vh" : "35vh",
      language: getTableLang(),
      select: {
        style: "single",
      },
    });
    lineTable.on("select", () => {
      if (!lineTable) return;
      lineSelectedCount = lineTable.rows({ selected: true }).count();
    });
    lineTable.on("deselect", () => {
      if (!lineTable) return;
      lineSelectedCount = lineTable.rows({ selected: true }).count();
    });
  };

  const addNetwork = () => {
    if (networkSelectedCount != 1) {
      return;
    }
    const sels = networkTable.rows({ selected: true }).data();
    const i = networkData.indexOf(sels[0]);
    if (i < 0 || !resp || !resp.Networks || i >= resp.Networks.length) {
      return;
    }
    show = false;
    dispatch("addNetwork", resp.Networks[i]);
  };

  const connectLine = async () => {
    if (lineSelectedCount != 1) {
      return;
    }
    const sels = lineTable.rows({ selected: true }).data();
    if (sels.length != 1) {
      return;
    }
    const i = lineData.indexOf(sels[0]);
    const j = sels[0].Index;
    if (i < 0 || j >= rawLines.length) {
      return;
    }
    const l = rawLines[j];
    await UpdateLine(l);
    lineData.splice(i, 1);
    rawLines.splice(j, 1);
    // update indices
    for (let k = 0; k < lineData.length; k++) {
      lineData[k].Index = k;
    }
    showLineTable();
  };

  const connectAllStrict = async () => {
    const toConnect: any[] = [];
    const remainingLineData: any[] = [];
    const remainingRawLines: any[] = [];

    for (let i = 0; i < lineData.length; i++) {
      if (lineData[i].Confidence === "strict") {
        toConnect.push(rawLines[lineData[i].Index]);
      } else {
        remainingLineData.push(lineData[i]);
        remainingRawLines.push(rawLines[lineData[i].Index]);
      }
    }

    if (toConnect.length > 0) {
      await ConnectLines(toConnect);
      lineData = remainingLineData;
      rawLines = remainingRawLines;
      for (let k = 0; k < lineData.length; k++) {
        lineData[k].Index = k;
      }
      showLineTable();
    }
  };

  const connectAll = async () => {
    if (rawLines.length > 0) {
      await ConnectLines(rawLines);
      lineData = [];
      rawLines = [];
      showLineTable();
    }
  };

  $: if (show) {
    onOpen();
  }
</script>

<Modal
  bind:open={show}
  size="xl"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[84vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  {#if wait}
    <div class="flex-1 min-h-0 flex flex-col items-center justify-center p-6 space-y-4">
      <Spinner size="12" />
      <div class="text-sm font-medium text-gray-800 dark:text-gray-200 text-center">
        {currentStatusText || $_("NeighborNetworksAndLines.PhaseStart")}
      </div>
      {#if progressLogs.length > 0}
        <div class="w-full max-w-2xl max-h-56 overflow-y-auto rounded-lg border border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-900/60 p-3 space-y-1.5 text-xs">
          {#each progressLogs as ev}
            <div class="flex items-start gap-2">
              {#if ev.Status === "ok"}
                <Badge color="green" class="shrink-0 uppercase">{ev.Protocol}</Badge>
              {:else if ev.Status === "error"}
                <Badge color="red" class="shrink-0 uppercase">{ev.Protocol}</Badge>
              {:else}
                <Badge color="dark" class="shrink-0 uppercase">{ev.Protocol}</Badge>
              {/if}
              <div class="min-w-0 flex-1 text-gray-700 dark:text-gray-300 break-all">
                <span class="font-semibold">{ev.TargetName || ev.TargetIP}</span>
                {#if ev.TargetIP && ev.TargetName}
                  <span class="text-gray-400">({ev.TargetIP})</span>
                {/if}
                : {ev.Message}
                {#if ev.DurationMs > 0}
                  <span class="text-gray-400 ml-1">({ev.DurationMs}ms)</span>
                {/if}
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {:else}
    <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
      <div class="shrink-0 flex items-center justify-between mb-2">
        <h3 class="font-medium text-gray-900 dark:text-white">
          {isNodeMode ? $_("NeighborNetworksAndLines.NodeTitle") : $_("NeighborNetworksAndLines.Title")}
        </h3>
        {#if diagnostics.length > 0}
          <div class="flex flex-wrap items-center gap-1.5 text-xs">
            {#if diagnostics.length <= 3}
              {#each diagnostics as d}
                {#if d.Status === "ok"}
                  <Badge color="green" class="cursor-pointer" onclick={() => (showDiagDetails = !showDiagDetails)}>
                    {d.Protocol.toUpperCase()}: {d.Message}
                  </Badge>
                {:else if d.Status === "error"}
                  <Badge color="red" class="cursor-pointer" onclick={() => (showDiagDetails = !showDiagDetails)}>
                    {d.Protocol.toUpperCase()}: {$_("NeighborNetworksAndLines.DiagError")}
                  </Badge>
                {:else}
                  <Badge color="dark" class="cursor-pointer" onclick={() => (showDiagDetails = !showDiagDetails)}>
                    {d.Protocol.toUpperCase()}: {d.Message}
                  </Badge>
                {/if}
              {/each}
            {:else}
              {@const okCount = diagnostics.filter((d) => d.Status === "ok").length}
              {@const errCount = diagnostics.filter((d) => d.Status === "error").length}
              {@const skipCount = diagnostics.filter((d) => d.Status !== "ok" && d.Status !== "error").length}
              {#if okCount > 0}
                <Badge color="green" class="cursor-pointer" onclick={() => (showDiagDetails = !showDiagDetails)}>
                  OK: {okCount}
                </Badge>
              {/if}
              {#if errCount > 0}
                <Badge color="red" class="cursor-pointer" onclick={() => (showDiagDetails = !showDiagDetails)}>
                  {$_("NeighborNetworksAndLines.DiagError")}: {errCount}
                </Badge>
              {/if}
              {#if skipCount > 0}
                <Badge color="dark" class="cursor-pointer" onclick={() => (showDiagDetails = !showDiagDetails)}>
                  SKIP: {skipCount}
                </Badge>
              {/if}
            {/if}
          </div>
        {/if}
      </div>
      {#if diagnostics.some((d) => d.Status === "error") || showDiagDetails}
        <div class="shrink-0 mb-2 max-h-36 overflow-y-auto space-y-1.5 px-1">
          {#each diagnostics.filter((d) => d.Status === "error" || showDiagDetails) as d}
            {#if d.Status === "error"}
              <Alert color="red" class="py-2 px-3 text-xs">
                <div class="font-semibold">
                  [{d.Protocol.toUpperCase()}] {d.TargetName || d.TargetIP}
                  {#if d.TargetIP && d.TargetName}({d.TargetIP}){/if}
                  {#if formatDiagHint(d)}
                    — {formatDiagHint(d)}
                  {/if}
                </div>
                <div class="mt-0.5 font-mono text-[11px] opacity-90 break-all">{d.Message}</div>
              </Alert>
            {:else if showDiagDetails}
              <div class="flex items-center gap-2 text-xs text-gray-600 dark:text-gray-300 px-2 py-1 rounded bg-gray-50 dark:bg-gray-800/60">
                <Badge color={d.Status === "ok" ? "green" : "dark"} class="uppercase">{d.Protocol}</Badge>
                <span class="font-medium">{d.TargetName || d.TargetIP}</span>
                <span>{d.Message}</span>
                {#if d.DurationMs > 0}
                  <span class="text-gray-400">({d.DurationMs}ms)</span>
                {/if}
              </div>
            {/if}
          {/each}
        </div>
      {/if}
      <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden space-y-4 px-2">
        {#if !isNodeMode}
          <div>
            <table id="networkTable" class="display compact" style="width:99%"></table>
          </div>
        {/if}
        <div>
          <table id="lineTable" class="display compact" style="width:99%"></table>
        </div>
      </div>
      <div class="shrink-0 flex justify-between items-center pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
        <div class="flex space-x-2">
          <GradientButton
            shadow
            color="purple"
            type="button"
            onclick={runAI}
            size="xs"
          >
            <Icon path={icons.mdiAutoFix} size={1} />
            {$_("NeighborNetworksAndLines.InferAI")}
          </GradientButton>
          {#if lineData.some((l) => l.Confidence === "strict")}
            <GradientButton
              shadow
              color="cyan"
              type="button"
              onclick={connectAllStrict}
              size="xs"
            >
              <Icon path={icons.mdiLanCheck} size={1} />
              {$_("NeighborNetworksAndLines.ConnectAllStrict")}
            </GradientButton>
          {/if}
          {#if lineData.length > 1}
            <GradientButton
              shadow
              color="blue"
              type="button"
              onclick={connectAll}
              size="xs"
            >
              <Icon path={icons.mdiLanConnect} size={1} />
              {$_("NeighborNetworksAndLines.ConnectAll")}
            </GradientButton>
          {/if}
        </div>
        <div class="flex space-x-2">
          {#if networkSelectedCount > 0}
            <GradientButton
              shadow
              color="blue"
              type="button"
              onclick={addNetwork}
              size="xs"
            >
              <Icon path={icons.mdiPlus} size={1} />
              {$_("NeighborNetworksAndLines.AddNetwork")}
            </GradientButton>
          {/if}
          {#if lineSelectedCount > 0}
            <GradientButton
              shadow
              color="blue"
              type="button"
              onclick={connectLine}
              size="xs"
            >
              <Icon path={icons.mdiLanConnect} size={1} />
              {$_("NeighborNetworksAndLines.ConnectLine")}
            </GradientButton>
          {/if}
          <GradientButton
            shadow
            type="button"
            color="teal"
            onclick={close}
            size="xs"
          >
            <Icon path={icons.mdiCancel} size={1} />
            {$_("Config.Close")}
          </GradientButton>
        </div>
      </div>
    </form>
  {/if}
</Modal>
