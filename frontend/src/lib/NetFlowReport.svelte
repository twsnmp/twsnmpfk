<script lang="ts">
  import "maplibre-gl/dist/maplibre-gl.css";
  import { Map as MapGl, NavigationControl, Marker,Popup } from "maplibre-gl";
  import {
    Modal,
    GradientButton,
    Tabs,
    TabItem,
    Select,
  } from "flowbite-svelte";
  import { tick } from "svelte";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import {GetLocConf} from "../../wailsjs/go/main/App";
  import {
    getNetFlowFlowList,
    getNetFlowSenderList,
    getNetFlowServiceList,
    getNetFlowFumbleList,
    showNetFlowHistogram,
    showNetFlowTop,
    showNetFlowTraffic,
    showNetFlowGraph,
    showNetFlowSender3D,
    showNetFlowService3D,
    showNetFlowFlow3D,
    getNetFlowFFTMap,
    showNetFlowFFT,
    showNetFlowFFT3D,
  } from "./chart/netflow";
  import { showLogHeatmap } from "./chart/eventlog";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import { getTableLang,renderBytes,renderCount,renderSpeed } from "./common";
  import { _ } from "svelte-i18n";
  import { copyText } from "svelte-copy";
  import { GetMapConf, LLMExplainNetFlowReport } from "../../wailsjs/go/main/App";
  import ReportAIDialog from "./ReportAIDialog.svelte";

  export let show: boolean = false;
  export let logs: any = undefined;

  let hasAI = false;
  let showAIReport = false;
  let chart: any = undefined;
  let topList: any = [];
  let fftMap: any = undefined;
  let tab: string = "heatmap";
  let tableTop: any = undefined;
  let selectedCountTop = 0;
  let tableFlow: any = undefined;
  let selectedCountFlow = 0;
  let locConf :any = undefined;
  let summaryTable: any = undefined;

  let kpi = {
    totalFlows: 0,
    totalBytes: 0,
    totalPackets: 0,
    uniqueSrcIPs: 0,
    uniqueDstIPs: 0,
  };
  let protoRows: any[] = [];

  const calcNetFlowStats = () => {
    const list = Array.isArray(logs) ? logs : [];
    let totalBytes = 0;
    let totalPackets = 0;
    const srcSet = new Set<string>();
    const dstSet = new Set<string>();
    const protoMap = new Map<string, { proto: string; flows: number; bytes: number; packets: number }>();

    for (const l of list) {
      const b = l.Bytes || 0;
      const p = l.Packets || 0;
      totalBytes += b;
      totalPackets += p;
      if (l.SrcAddr) srcSet.add(l.SrcAddr);
      if (l.DstAddr) dstSet.add(l.DstAddr);

      const pr = l.Protocol || "-";
      let pe = protoMap.get(pr);
      if (!pe) {
        pe = { proto: pr, flows: 0, bytes: 0, packets: 0 };
        protoMap.set(pr, pe);
      }
      pe.flows++;
      pe.bytes += b;
      pe.packets += p;
    }

    const totalFlows = list.length;
    protoRows = Array.from(protoMap.values())
      .map((e) => ({
        ...e,
        ratio: totalFlows > 0 ? ((e.flows / totalFlows) * 100).toFixed(1) + "%" : "0.0%",
      }))
      .sort((a, b) => b.bytes - a.bytes);

    kpi = {
      totalFlows,
      totalBytes,
      totalPackets,
      uniqueSrcIPs: srcSet.size,
      uniqueDstIPs: dstSet.size,
    };
  };

  const destroySummaryTable = () => {
    if (summaryTable) {
      try {
        summaryTable.destroy();
      } catch {
        // ignore
      }
      summaryTable = undefined;
    }
  };

  const initSummaryTable = async () => {
    await tick();
    if (!document.getElementById("netflowSummaryTable")) return;
    summaryTable = new DataTable("#netflowSummaryTable", {
      destroy: true,
      paging: protoRows.length > 10,
      pageLength: 10,
      searching: true,
      info: false,
      scrollY: "300px",
      scrollCollapse: false,
      language: getTableLang(),
      data: protoRows,
      order: [[2, "desc"]],
      columns: [
        { data: "proto", title: $_("NetFlowReport.Protocol") || "Protocol" },
        {
          data: "flows",
          title: $_("NetFlowReport.Flows") || "Flows",
          render: renderCount,
        },
        {
          data: "bytes",
          title: $_("NetFlowReport.Bytes") || "Bytes",
          render: renderBytes,
        },
        {
          data: "packets",
          title: $_("NetFlowReport.Packets") || "Packets",
          render: renderCount,
        },
        { data: "ratio", title: $_("NetFlowReport.Ratio") || "Ratio" },
      ],
    });
  };

  const onOpen = async () => {
    chart = undefined;
    destroySummaryTable();
    calcNetFlowStats();
    topList = [];
    fftMap = undefined;
    tab = "heatmap";
    tableTop = undefined;
    selectedCountTop = 0;
    tableFlow = undefined;
    selectedCountFlow = 0;
    locConf = undefined;
    flowList = [];
    try {
      const conf = await GetMapConf();
      hasAI = !!(conf && conf.LLMProvider && conf.LLMProvider !== "none");
    } catch (e) {
      hasAI = false;
    }
    locConf = await GetLocConf();
    showHeatmap();
  };

  const close = () => {
    destroySummaryTable();
    show = false;
  };

  const resizeChart = () => {
    if (chart) {
      chart.resize();
    }
  };

  const showHeatmap = async () => {
    destroySummaryTable();
    await tick();
    tab = "heatmap";
    chart = showLogHeatmap("heatmap", logs);
    await initSummaryTable();
    if (chart) {
      chart.resize();
    }
  };

  let histogramType: string = "size";
  const histogramTypes = [
    { value: "size", name: $_('NetFlowReport.Size') },
    { value: "dur", name: $_('NetFlowReport.Dur') },
    { value: "speed", name: $_('NetFlowReport.Speed') },
  ];

  const showHistogram = async () => {
    await tick();
    tab = "histogram";
    chart = showNetFlowHistogram("histogram", logs, histogramType);
  };

  let trafficType: string = "bytes";
  const trafficTypes = [
    { value: "bytes", name: $_('NetFlowReport.Bytes') },
    { value: "packets", name: $_('NetFlowReport.Packets') },
    { value: "bps", name: $_('NetFlowReport.BPS') },
    { value: "pps", name: $_('NetFlowReport.PPS') },
  ];

  const showTraffic = async () => {
    await tick();
    tab = "traffic";
    chart = showNetFlowTraffic("traffic", logs, trafficType);
  };

  let topListType: string = "sender";
  const topListTypes = [
    { value: "sender", name: $_('NetFlowReport.Sender') },
    { value: "sender_mac", name: $_('NetFlowReport.SenderMAC') },
    { value: "service", name: $_('NetFlowReport.Service') },
    { value: "flow", name: $_('NetFlowReport.Flow') },
    { value: "flow_mac", name: $_('NetFlowReport.MACFlow') },
    { value: "fumble_src", name: $_('NetFlowReport.FumbleSrc')},
    { value: "fumble_flow", name: $_('NetFlowReport.FumbleFlow')},
  ];

  let topListDataType: string = "bytes";
  const topListDataTypes = [
    { value: "bytes", name: $_('NetFlowReport.Bytes') },
    { value: "packets", name: $_('NetFlowReport.Packets') },
    { value: "dur", name: $_('NetFlowReport.Dur') },
    { value: "bps", name: $_('NetFlowReport.BPS') },
    { value: "pps", name: $_('NetFlowReport.PPS') },
  ];

  const getColumnsTop = () => [
    {
      data: "Name",
      title: $_('NetFlowReport.Name'),
      width: "30%",
    },
    {
      data: "Bytes",
      title: $_('NetFlowReport.Bytes'),
      render: renderBytes,
      "className": "dt-right",
    },
    {
      data: "Packets",
      title: $_('NetFlowReport.Packets'),
      render: renderCount,
      "className": "dt-right",
    },
    {
      data: "Dur",
      title: $_('NetFlowReport.Dur'),
      "className": "dt-right",
    },
    {
      data: "bps",
      title: $_('NetFlowReport.BPS'),
      render: renderSpeed,
      "className": "dt-right",
    },
    {
      data: "pps",
      title: $_('NetFlowReport.PPS'),
      render: renderCount,
      "className": "dt-right",
    },
  ];

  const showTopTable = () => {
    const el = document.getElementById("topTable");
    if (!el) return;
    if (tableTop && DataTable.isDataTable("#topTable")) {
      tableTop.off("select");
      tableTop.off("deselect");
      tableTop.destroy();
      tableTop = undefined;
    }
    el.innerHTML = "";
    let order = [[1, "desc"]];
    selectedCountTop = 0;
    tableTop = new DataTable("#topTable", {
      destroy: true,
      columns: getColumnsTop(),
      data: topList,
      pageLength: window.innerHeight > 1000 ? 25 : 10,
      order,
      language: getTableLang(),
      select: {
        style: "multi+shift",
      },
    });
    tableTop.on("select", () => {
      if (!tableTop) return;
      selectedCountTop = tableTop.rows({ selected: true }).count();
    });
    tableTop.on("deselect", () => {
      if (!tableTop) return;
      selectedCountTop = tableTop.rows({ selected: true }).count();
    });
  };

  const showTopList = async () => {
    tab = "topList";
    switch (topListType) {
      case "sender":
        topList = getNetFlowSenderList(logs,false);
        break;
      case "sender_mac":
        topList = getNetFlowSenderList(logs,true);
        break;
      case "service":
        topList = getNetFlowServiceList(logs);
        break;
      case "flow":
        topList = getNetFlowFlowList(logs,false);
        break;
      case "flow_mac":
        topList = getNetFlowFlowList(logs,true);
        break;
      case "fumble_src":
        topList = getNetFlowFumbleList(logs,false);
        break;
      case "fumble_flow":
        topList = getNetFlowFumbleList(logs,true);
        break;
    }
    await tick();
    showTopTable();
    chart = showNetFlowTop("topList", topList, topListDataType);
  };

  const updateTopList = async () => {
    await tick();
    chart = showNetFlowTop("topList", topList, topListDataType);
  };

  const topList3DDataTypes = [
    { value: "bytes", name: $_('NetFlowReport.Bytes') },
    { value: "packets", name: $_('NetFlowReport.Packets') },
    { value: "dur", name: $_('NetFlowReport.Dur') },
  ];

  const showTopList3D = async () => {
    tab = "topList3D";
    await tick();
    switch (topListType) {
      case "sender":
        chart = showNetFlowSender3D("topList3D", logs, topListDataType,false,false);
        break;
      case "sender_mac":
        chart = showNetFlowSender3D("topList3D", logs, topListDataType,true,false);
        break;
      case "fumble_src":
        chart = showNetFlowSender3D("topList3D", logs, topListDataType,false,true);
        break;
      case "service":
        chart = showNetFlowService3D("topList3D", logs, topListDataType);
        break;
      case "flow":
        chart = showNetFlowFlow3D("topList3D", logs, topListDataType,false,false);
        break;
      case "flow_mac":
        chart = showNetFlowFlow3D("topList3D", logs, topListDataType,true,false);
        break;
      case "fumble_flow":
        chart = showNetFlowFlow3D("topList3D", logs, topListDataType,false,true);
        break;
    }
  };

  let flowType: string = "circular";
  const flowTypes = [
    { value: "force", name: $_('NetFlowReport.Force') },
    { value: "circular", name: $_('NetFlowReport.Circular') },
    { value: "gl", name: $_('NetFlowReport.GL') },
  ];

  let flowMode: number = 0;
  const flowModes = [
    { value: 0, name: $_('NetFlowReport.SrcDstIP')},
    { value: 1, name: $_('NetFlowReport.SrcDstMac')},
    { value: 2, name: $_('NetFlowReport.SrcMacIP') },
    { value: 3, name: $_('NetFlowReport.DstMacIP') },
  ];

  let flowList :any = [];

  const showFlow = async () => {
    await tick();
    tab = "flow";
    const r = showNetFlowGraph("flow", logs, flowMode, flowType);
    chart = r.chart;
    flowList = r.edges;
    showFlowTable();
  };

  const getColumnsFlow = () => [
    {
      data: "source",
      title: "Source",
      width: "40%",
    },
    {
      data: "target",
      title: "Target",
      width: "40%",
    },
    {
      data: "value",
      title: $_('NetFlowReport.Bytes'),
      width: "20%",
      render: renderBytes,
      "className": "dt-right",
    },
  ];
 
  const showFlowTable = async () => {
    const el = document.getElementById("flowTable");
    if (!el) return;
    if (tableFlow && DataTable.isDataTable("#flowTable")) {
      tableFlow.off("select");
      tableFlow.off("deselect");
      tableFlow.destroy();
      tableFlow = undefined;
    }
    el.innerHTML = "";
    let order = [[1, "desc"]];
    selectedCountFlow = 0;
    tableFlow = new DataTable("#flowTable", {
      destroy: true,
      columns: getColumnsFlow(),
      data: flowList,
      pageLength: window.innerHeight > 1000 ? 25 : 10,
      order,
      language: getTableLang(),
      select: {
        style: "multi+shift",
      },
    });
    tableFlow.on("select", () => {
      if (!tableFlow) return;
      selectedCountFlow = tableFlow.rows({ selected: true }).count();
    });
    tableFlow.on("deselect", () => {
      if (!tableFlow) return;
      selectedCountFlow = tableFlow.rows({ selected: true }).count();
    });
  }

  let fftSrc: string = "Total";
  const fftSrcs: any = [];

  let fftType: string = "hz";
  const fftTypes = [
    { value: "hz", name: $_('NetFlowReport.HZ') },
    { value: "sec", name: $_('NetFlowReport.Sec') },
  ];

  const showFFT = async () => {
    fftMap = getNetFlowFFTMap(logs);
    fftSrcs.length = 0;
    fftSrcs.push({
      value: "Total",
      name: $_('NetFlowReport.Total'),
    });
    fftMap.forEach((v: any, k: any) => {
      fftSrcs.push({
        value: k,
        name: k,
      });
    });
    await tick();
    tab = "fft";
    chart = showNetFlowFFT("fft", fftMap, fftSrc, fftType);
  };

  const updateFFT = async () => {
    await tick();
    tab = "fft";
    chart = showNetFlowFFT("fft", fftMap, fftSrc, fftType);
  };

  const showFFT3D = async () => {
    fftMap = getNetFlowFFTMap(logs);
    await tick();
    tab = "fft3d";
    chart = showNetFlowFFT3D("fft3d", fftMap, fftType);
  };

  const updateFFT3D = async () => {
    await tick();
    tab = "fft3d";
    chart = showNetFlowFFT3D("fft3d", fftMap, fftType);
  };

  const getLngLat = (loc: string): [number, number] => {
    const a = loc.split(",");
    if (a.length < 2) {
      return [0, 0];
    }
    if (a.length == 2) {
      return [Number(a[0]), Number(a[1])];
    }
    return [Number(a[2]), Number(a[1])];
  };

  const showMap = async () => {
    await tick();
    tab = "map";
    const s = locConf.Style.startsWith("{") ? JSON.parse(locConf.Style) : locConf.Style;
    const map = new MapGl({
      container: "map",
      style: s,
      center: getLngLat(locConf.Center),
      zoom: locConf.Zoom,
    });
    const srcLocs = new Map();
    const dstLocs = new Map();
    logs.forEach((l:any) => {
      if(l.SrcLoc && !l.SrcLoc.startsWith("LOCAL") && !l.SrcLoc.startsWith(",0")) {
        srcLocs.set(l.SrcLoc,l.SrcAddr + "<br/>" +l.SrcLoc);
      }
      if(l.DstLoc && !l.DstLoc.startsWith("LOCAL") && !l.DstLoc.startsWith(",0")) {
        dstLocs.set(l.DstLoc,l.DstAddr + "<br/>" +l.DstLoc);
      }
    });
    srcLocs.forEach((v,k)=> {
      if (dstLocs.has(k)) {
        const marker = new Marker({
          color: "#00c",
        }).setLngLat(getLngLat(k))
        .setPopup(new Popup().setHTML("Both<br/>" + v))
        .addTo(map);
      } else {
        const marker = new Marker({
          color: "#cc0",
        }).setLngLat(getLngLat(k))
        .setPopup(new Popup().setHTML("Only Src<br/>" + v))
        .addTo(map);
      }
    });
    dstLocs.forEach((v,k)=> {
      if (!srcLocs.has(k)) {
        const marker = new Marker({
          color: "#c00",
        }).setLngLat(getLngLat(k))
        .setPopup(new Popup().setHTML("Only Dst<br/>" + v))
        .addTo(map);
      }
    });
    map.addControl(
      new NavigationControl({
        visualizePitch: true,
      })
    );
  }

  let copiedTop = false;
  const copyTop = () => {
    const selected = tableTop.rows({ selected: true }).data();
    const cols = getColumnsTop();
    let s: string[] = [];
    const h = cols.map((e: any) => e.title);
    s.push(h.join("\t"));
    for (let i = 0; i < selected.length; i++) {
      const row: any = [];
      for (const c of cols) {
        const d = (selected[i][c.data] || "") + "";
        row.push(d.replaceAll("\n", " "));
      }
      s.push(row.join("\t"));
    }
    copyText(s.join("\n"));
    copiedTop = true;
    setTimeout(() => (copiedTop = false), 2000);
  };

  let copiedFlow = false;
  const copyFlow = () => {
    const selected = tableFlow.rows({ selected: true }).data();
    const cols = getColumnsFlow();
    let s: string[] = [];
    const h = cols.map((e: any) => e.title);
    s.push(h.join("\t"));
    for (let i = 0; i < selected.length; i++) {
      const row: any = [];
      for (const c of cols) {
        const d = (selected[i][c.data] || "") + "";
        row.push(d.replaceAll("\n", " "));
      }
      s.push(row.join("\t"));
    }
    copyText(s.join("\n"));
    copiedFlow = true;
    setTimeout(() => (copiedFlow = false), 2000);
  };

  $: if (show) {
    onOpen();
  }
</script>

<svelte:window onresize={resizeChart} />

<Modal
  bind:open={show}
  size="xl"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[88vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
    <Tabs
      style="underline"
      class="shrink-0"
      classes={{
        divider: "shrink-0",
        content: "flex-1 min-h-0 overflow-y-auto overflow-x-hidden p-2 pt-3 bg-transparent mt-0",
      }}
    >
      <TabItem
        open
        onclick={() => {
          showHeatmap();
        }}
      >
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiChartBox} size={1} />
          {$_("TrapReport.Heatmap")}
        </div>
      {/snippet}
        <div class="flex flex-col space-y-3">
          <!-- KPI Summary Cards -->
          <div class="grid grid-cols-2 md:grid-cols-4 gap-3">
            <div class="rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800/80 p-3 shadow-sm">
              <div class="flex items-center gap-2 text-xs font-medium text-gray-500 dark:text-gray-400">
                <Icon path={icons.mdiLanConnect} size={0.9} class="text-cyan-500" />
                {$_("NetFlowReport.TotalFlows") || "総フロー数"}
              </div>
              <div class="mt-1 text-2xl font-bold">{kpi.totalFlows.toLocaleString()}</div>
            </div>

            <div class="rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800/80 p-3 shadow-sm">
              <div class="flex items-center gap-2 text-xs font-medium text-gray-500 dark:text-gray-400">
                <Icon path={icons.mdiDatabaseOutline} size={0.9} class="text-blue-500" />
                {$_("NetFlowReport.TotalBytes") || "総データ量"}
              </div>
              <div class="mt-1 text-2xl font-bold text-blue-500 dark:text-blue-400">
                {renderBytes(kpi.totalBytes, "")}
              </div>
            </div>

            <div class="rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800/80 p-3 shadow-sm">
              <div class="flex items-center gap-2 text-xs font-medium text-gray-500 dark:text-gray-400">
                <Icon path={icons.mdiPackageVariant} size={0.9} class="text-emerald-500" />
                {$_("NetFlowReport.TotalPackets") || "総パケット数"}
              </div>
              <div class="mt-1 text-2xl font-bold">{kpi.totalPackets.toLocaleString()}</div>
            </div>

            <div class="rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800/80 p-3 shadow-sm">
              <div class="flex items-center gap-2 text-xs font-medium text-gray-500 dark:text-gray-400">
                <Icon path={icons.mdiIpNetworkOutline} size={0.9} class="text-amber-500" />
                {$_("NetFlowReport.UniqueIPs") || "ユニークIP (Src / Dst)"}
              </div>
              <div class="mt-1 text-2xl font-bold">
                {kpi.uniqueSrcIPs.toLocaleString()}
                <span class="text-xs font-normal text-gray-400">
                  / {kpi.uniqueDstIPs.toLocaleString()}
                </span>
              </div>
            </div>
          </div>

          <div class="grid grid-cols-1 lg:grid-cols-12 gap-3 w-full items-start">
            <div class="lg:col-span-6 w-full bg-gray-900 rounded-lg p-2 border border-gray-800">
              <div id="heatmap" class="w-full h-[380px]"></div>
            </div>
            <div class="lg:col-span-6 w-full bg-gray-900 rounded-lg p-2 border border-gray-800 overflow-x-auto">
              <div>
                <table id="netflowSummaryTable" class="display compact w-full text-xs text-left text-gray-300"></table>
              </div>
            </div>
          </div>
        </div>
      </TabItem>
      <TabItem
        onclick={() => {
          showHistogram();
        }}
      >
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiChartHistogram} size={1} />
          {$_('PollingReport.Histogram')}
        </div>
      {/snippet}
        <div id="histogram"></div>
      </TabItem>
      <TabItem
        onclick={() => {
          showTraffic();
        }}
      >
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiTrafficCone} size={1} />
          {$_('NetFlowReport.Traffic')}
        </div>
      {/snippet}
        <div id="traffic"></div>
      </TabItem>
      <TabItem
        onclick={() => {
          showTopList();
        }}
      >
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiFormatListNumbered} size={1} />
          {$_('NetFlowReport.TopLIst')}
        </div>
      {/snippet}
        <div class="grid gap-2 grid-cols-2">
          <div id="topList"></div>
          <div>
            <table id="topTable" class="display compact" style="width:99%"></table>
          </div>
        </div>
      </TabItem>
      <TabItem
        onclick={() => {
          showTopList3D();
        }}
      >
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiFormatListNumbered} size={1} />
          {$_('NetFlowReport.TopList3D')}
        </div>
      {/snippet}
        <div id="topList3D"></div>
      </TabItem>
      <TabItem
        onclick={() => {
          showFlow();
        }}
      >
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiFormatListNumbered} size={1} />
          {$_('NetFlowReport.FlowGraph')}
        </div>
      {/snippet}
        <div class="grid gap-2 grid-cols-5">
          <div id="flow" class="col-span-3"></div>
          <div class="col-span-2">
            <table id="flowTable" class="display compact" style="width:99%"></table>
          </div>
        </div>
      </TabItem>
      <TabItem
        onclick={() => {
          showFFT();
        }}
      >
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiWaveform} size={1} />
          {$_('NetFlowReport.FFT')}
        </div>
      {/snippet}
        <div id="fft"></div>
      </TabItem>
      <TabItem
        onclick={() => {
          showFFT3D();
        }}
      >
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiWaveform} size={1} />
          {$_('NetFlowReport.FFT3D')}
        </div>
      {/snippet}
        <div id="fft3d"></div>
      </TabItem>
      {#if locConf && locConf.Style}
        <TabItem
          onclick={() => {
            showMap();
          }}
        >
          {#snippet titleSlot()}
        <div class="flex items-center gap-2">
            <Icon path={icons.mdiMapMarker} size={1} />
            {$_('NetFlowReport.Map')}
          </div>
      {/snippet}
          <div id="map"></div>
        </TabItem>
      {/if}
    </Tabs>
    <div class="shrink-0 flex flex-wrap justify-end items-center gap-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700 min-h-[42px]">
      {#if tab == "histogram"}
        <Select
          placeholder={$_('NetFlowReport.DataType')}
          class="ml-10 w-48"
          items={histogramTypes}
          bind:value={histogramType}
          size="sm"
          onchange={() => {
            showHistogram();
          }}
        />
      {/if}
      {#if tab == "traffic"}
        <Select
          placeholder={$_('NetFlowReport.DataType')}
          class="ml-10 w-48"
          items={trafficTypes}
          bind:value={trafficType}
          size="sm"
          onchange={() => {
            showTraffic();
          }}
        />
      {/if}
      {#if tab == "topList"}
        <Select
          placeholder={$_('NetFlowReport.SumType')}
          class="ml-10 w-48"
          items={topListTypes}
          bind:value={topListType}
          size="sm"
          onchange={() => {
            showTopList();
          }}
        />
        <Select
          placeholder={$_('NetFlowReport.DataType')}
          class="ml-10 w-48"
          items={topListDataTypes}
          bind:value={topListDataType}
          size="sm"
          onchange={() => {
            updateTopList();
          }}
        />
        {#if selectedCountTop > 0}
          <GradientButton
            shadow
            color="cyan"
            type="button"
            onclick={copyTop}
            size="xs"
          >
            {#if copiedTop}
              <Icon path={icons.mdiCheck} size={1} />
            {:else}
              <Icon path={icons.mdiContentCopy} size={1} />
            {/if}
            Copy
          </GradientButton>
        {/if}
      {/if}
      {#if tab == "topList3D"}
        <Select
          placeholder={$_('NetFlowReport.SumType')}
          class="ml-10 w-48"
          items={topListTypes}
          bind:value={topListType}
          size="sm"
          onchange={() => {
            showTopList3D();
          }}
        />
        <Select
          placeholder={$_('NetFlowReport.DataType')}
          class="ml-10 w-48"
          items={topList3DDataTypes}
          bind:value={topListDataType}
          size="sm"
          onchange={() => {
            showTopList3D();
          }}
        />
      {/if}
      {#if tab == "flow"}
        <Select
          placeholder={$_('NetFlowReport.FlowMode')}
          class="ml-10 w-48"
          items={flowModes}
          bind:value={flowMode}
          size="sm"
          onchange={() => {
            showFlow();
          }}
        />
        <Select
          placeholder={$_('NetFlowReport.FlowType')}
          class="ml-10 w-48"
          items={flowTypes}
          bind:value={flowType}
          size="sm"
          onchange={() => {
            showFlow();
          }}
        />
        {#if selectedCountFlow > 0}
          <GradientButton
            shadow
            color="cyan"
            type="button"
            onclick={copyFlow}
            size="xs"
          >
            {#if copiedFlow}
              <Icon path={icons.mdiCheck} size={1} />
            {:else}
              <Icon path={icons.mdiContentCopy} size={1} />
            {/if}
            Copy
          </GradientButton>
        {/if}
      {/if}
      {#if tab == "fft"}
        <Select
          placeholder={$_('NetFlow.SrcAddr')}
          class="ml-10 w-48"
          items={fftSrcs}
          bind:value={fftSrc}
          size="sm"
          onchange={() => {
            updateFFT();
          }}
        />
        <Select
          placeholder={$_('NetFlowReport.DIspType')}
          class="ml-10 w-48"
          items={fftTypes}
          bind:value={fftType}
          size="sm"
          onchange={() => {
            updateFFT();
          }}
        />
      {/if}
      {#if tab == "fft3d"}
        <Select
          placeholder={$_('NetFlowReport.DIspType')}
          class="ml-10 w-48"
          items={fftTypes}
          bind:value={fftType}
          size="sm"
          onchange={() => {
            updateFFT3D();
          }}
        />
      {/if}
      {#if hasAI}
        <GradientButton
          shadow
          type="button"
          color="pink"
          onclick={() => (showAIReport = true)}
          size="xs"
        >
          <Icon path={icons.mdiBrain} size={1} />
          {$_("ReportAI.AIExplain")}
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
        {$_("TrapReport.Close")}
      </GradientButton>
    </div>
  </div>
</Modal>

<ReportAIDialog
  bind:show={showAIReport}
  title={$_("ReportAI.Title")}
  exportFilename={`netflow_${tab}_ai_explanation`}
  analyzeFunc={() => LLMExplainNetFlowReport(logs || [], tab)}
/>

<style>
  #histogram,
  #traffic,
  #topList3D,
  #fft,
  #fft3d,
  #flow {
    min-height: 400px;
    height: 66vh;
    width: 98%;
    margin: 0 auto;
  }
  #topList {
    height: 66vh;
    min-height: 400px;
    width: 98%;
    margin: 0 auto;
  }
  #map {
    height: 66vh;
    min-height: 400px;
    width: 98%;
    margin: 0 auto;
  }

</style>
