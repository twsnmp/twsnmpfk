<script lang="ts">
  import "../assets/css/jquery.dataTables.css";
  import {
    GradientButton,
    Modal,
    Label,
    Input,
    Spinner,
    Button,
    Checkbox,
    Dropdown,
    DropdownItem,
  } from "flowbite-svelte";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { onMount, tick } from "svelte";
  import {
    GetNetFlow,
    ExportNetFlow,
    DeleteAllNetFlow,
    LLMAskLog,
    GetMapConf,
    GetDefaultPolling,
  } from "../../wailsjs/go/main/App";
  import { renderTime, getTableLang, renderTimeMili,renderBytes,renderCount } from "./common";
  import { showLogCountChart, resizeLogCountChart } from "./chart/logcount";
  import NetFlowReport from "./NetFlowReport.svelte";
  import AddressInfo from "./AddressInfo.svelte";
  import Polling from "./Polling.svelte";
  import AIPollingAssistDialog from "./AIPollingAssistDialog.svelte";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import type { main, datastore } from "wailsjs/go/models";
  import { _ } from "svelte-i18n";
  import { currentLang } from "../i18n/i18n";
  import { get } from "svelte/store";
  import CodeJar from "./CodeJar.svelte";
  import TimeRangeFilter from "./TimeRangeFilter.svelte";
  import Prism from "prismjs";
  import "prismjs/components/prism-regex";
  import { copyText } from "svelte-copy";
  import AskLLMDialog from "./AskLLMDialog.svelte";
  import Neko from "./Neko.svelte";

  let data: any = [];
  let logs: any = [];
  let showReport = false;
  let table: any = undefined;
  let selectedCount = 0;
  let showFilter = false;
  let showPolling = false;
  let polling: datastore.PollingEnt | undefined = undefined;

  let hasAI = false;
  let showAIAssist = false;
  let aiPrompt = "";
  let aiNodeID = "";
  const filter: main.NetFlowFilterEnt = {
    Start: "",
    End: "",
    Single: true,
    SrcAddr: "",
    SrcPort: 0,
    SrcLoc: "",
    SrcMAC: "",
    DstAddr: "",
    DstPort: 0,
    DstLoc: "",
    DstMAC: "",
    TCPFlags: "",
    Protocol: "",
  };

  let showLoading = false;
  let addrInfoOpen = false;
  let showAddrInfo = false;
  let address = "";
  let addrList :any = [];
  let showNeko = false;
  let nekoStatus: "" | "waiting" | "ok" | "ng" = "";

  const showTable = async () => {
    await tick();
    const el = document.getElementById("netFlowTable");
    if (!el) {
      return;
    }
    if (table && DataTable.isDataTable("#netFlowTable")) {
      table.off("select");
      table.off("deselect");
      table.destroy();
      table = undefined;
    }
    el.innerHTML = "";
    selectedCount = 0;
    table = new DataTable("#netFlowTable", {
      destroy: true,
      columns: getColumns(),
      pageLength: window.innerHeight > 1000 ? 25 : 10,
      stateSave: true,
      data: data,
      order: [[0, "desc"]],
      language: getTableLang(),
      select: {
        style: "multi+shift",
      },
    });
    table.on("select", () => {
      if (!table) return;
      selectedCount = table.rows({ selected: true }).count();
      updateAddrList();
    });
    table.on("deselect", () => {
      if (!table) return;
      selectedCount = table.rows({ selected: true }).count();
      updateAddrList();
    });
    selectedCount = table.rows({ selected: true }).count();
    updateAddrList();
  };

  const updateAddrList = () => {
    const selected = table.rows({ selected: true }).data();
    addrList = [];
    const m = new Map();
    for (let i = 0; i < selected.length; i++) {
      for(const k of ["SrcAddr","SrcMAC","DstAddr","DstMAC"]) {
        const a = selected[i][k]
        if (a && !m.has(a)) {
          m.set(a,true)
          addrList.push(a);
        }
      }
      if (addrList.length > 10) {
        break;
      }
    }
  }

  const showAddrInfoFunc = (a:string) => {
    address = a;
    showAddrInfo = true;
  }

  const refresh = async () => {
    showLoading = true;
    try {
      filter.SrcPort *= 1;
      filter.DstPort *= 1;
      logs = await GetNetFlow(filter);
      data = [];
      for (let i = 0; i < logs.length; i++) {
        data.push(logs[i]);
      }
      logs.reverse();
      await showTable();
      await showChart();
    } catch (e) {
      console.error(e);
    } finally {
      showLoading = false;
    }
  };

  let chart: any = undefined;
  const showChart = async () => {
    await tick();
    if (!document.getElementById("chart")) {
      return;
    }
    chart = showLogCountChart("chart", data, zoomCallBack);
  };

  const zoomCallBack = (st: number, et: number) => {
    data = [];
    for (let i = logs.length - 1; i >= 0; i--) {
      if (logs[i].Time >= st && logs[i].Time <= et) {
        data.push(logs[i]);
      }
    }
    showTable();
  };

  const getColumns = () => [
    {
      data: "Time",
      title: $_("Trap.Time"),
      width: "13%",
      render: renderTimeMili,
    },
    {
      data: "SrcAddr",
      title: $_("NetFlow.SrcAddr"),
      width: "8%",
    },
    {
      data: "SrcPort",
      title: $_("NetFlow.Port"),
      width: "4%",
    },
    {
      data: "SrcLoc",
      title: $_("NetFlow.Loc"),
      width: "8%",
    },
    {
      data: "SrcMAC",
      title: "MAC",
      width: "6%",
    },
    {
      data: "DstAddr",
      title: $_("NetFlow.DstAddr"),
      width: "8%",
    },
    {
      data: "DstPort",
      title: $_("NetFlow.Port"),
      width: "4%",
    },
    {
      data: "DstLoc",
      title: $_("NetFlow.Loc"),
      width: "8%",
    },
    {
      data: "DstMAC",
      title: "MAC",
      width: "6%",
    },
    {
      data: "Protocol",
      title: $_("NetFlow.Protocol"),
      width: "7%",
    },
    {
      data: "TCPFlags",
      title: $_("NetFlow.TCPFlags"),
      width: "8%",
    },
    {
      data: "Packets",
      title: $_("NetFlow.Packets"),
      width: "5%",
      render: renderCount,
      "className": "dt-right",
    },
    {
      data: "Bytes",
      title: $_("NetFlow.Bytes"),
      width: "5%",
      render: renderBytes,
      "className": "dt-right",
    },
    {
      data: "Dur",
      title: $_("NetFlow.Dur"),
      width: "5%",
      "className": "dt-right",
    },
  ];

  onMount(async () => {
    const conf = await GetMapConf();
    hasAI = !!(conf && conf.LLMProvider && conf.LLMProvider !== "none");
    refresh();
  });

  let prevLang = "";
  $: {
    const lang = $currentLang;
    if (prevLang && prevLang !== lang && table) {
      showTable();
      showChart();
    }
    prevLang = lang;
  }

  const saveCSV = () => {
    ExportNetFlow("csv", filter, "");
  };

  const saveExcel = () => {
    ExportNetFlow("excel", filter, chart ? chart.getDataURL() : "");
  };

  let copied = false;
  const copy = () => {
    const selected = table.rows({ selected: true }).data();
    const cols = getColumns();
    let s: string[] = [];
    const h = cols.map((e: any) => e.title);
    s.push(h.join("\t"));
    for (let i = 0; i < selected.length; i++) {
      const row: any = [];
      for (const c of cols) {
        if (c.data == "Time") {
          row.push(renderTime(selected[i][c.data] || "", ""));
        } else {
          const d = (selected[i][c.data] || "") + "";
          row.push(d.replaceAll("\n", " "));
        }
      }
      s.push(row.join("\t"));
    }
    copyText(s.join("\n"));
    copied = true;
    setTimeout(() => (copied = false), 2000);
  };

  const watch = async () => {
    const d = table.rows({ selected: true }).data();
    if (!d || d.length != 1) {
      return;
    }
    if (hasAI) {
      aiNodeID = d[0].SrcAddr;
      aiPrompt = get(_)("AIPollingAssist.PromptNetFlow", {
        values: {
          src: `${d[0].SrcAddr}:${d[0].SrcPort} (${d[0].SrcLoc || ""})`,
          dst: `${d[0].DstAddr}:${d[0].DstPort} (${d[0].DstLoc || ""})`,
          protocol: d[0].Protocol,
          bytes: d[0].Bytes,
          packets: d[0].Packets,
        },
      });
      showAIAssist = true;
      return;
    }
    polling = await GetDefaultPolling(d[0].SrcAddr);
    polling.Name = `netflow ${d[0].SrcAddr}->${d[0].DstAddr}`;
    polling.Type = "netflow";
    polling.Mode = "traffic";
    polling.Filter = `SrcAddr = '${d[0].SrcAddr}' and DstAddr = '${d[0].DstAddr}'`;
    polling.Params = "";
    showPolling = true;
  };

  const onApplyAIAssist = async (e: CustomEvent) => {
    const aiPolling = e.detail.polling;
    if (!aiPolling) return;
    const p = await GetDefaultPolling(aiNodeID);
    p.Level = aiPolling.Level || p.Level;
    p.Type = aiPolling.Type || p.Type;
    p.Name = aiPolling.Name || p.Name;
    p.Mode = aiPolling.Mode || p.Mode;
    p.Params = aiPolling.Params || p.Params;
    p.Filter = aiPolling.Filter || p.Filter;
    p.Script = aiPolling.Script || p.Script;
    p.Extractor = aiPolling.Extractor || p.Extractor;
    if (aiPolling.PollInt) p.PollInt = aiPolling.PollInt;
    if (aiPolling.Timeout) p.Timeout = aiPolling.Timeout;
    if (aiPolling.Retry) p.Retry = aiPolling.Retry;
    polling = p;
    showPolling = true;
  };

  const deleteAll = async () => {
    if (await DeleteAllNetFlow()) {
      refresh();
    }
  };

  const highlight = (code: string, syntax: string | undefined) => {
    if (!syntax) {
      return "";
    }
    return Prism.highlight(code, Prism.languages[syntax], syntax);
  };


  const waitAnimation = (status: "waiting" | "ok" | "ng") => {
    nekoStatus = status
    if (status == "waiting") {
      showNeko = true;
    } else {
      setTimeout(() => {
        showNeko = false;
      }, 1000);
    }
  };

  let askLLMError = "";
  let askLLMResult = "";
  let askLLMDialog = false;
  const askLLM = async () => {
    askLLMError = "";
    askLLMResult = "";
    const selected = table.rows({ selected: true }).data();
    const cols = getColumns();
    let s: string[] = [];
    const h = cols.map((e: any) => e.title);
    s.push(h.join("\t"));
    for (let i = 0; i < selected.length; i++) {
      const row: any = [];
      for (const c of cols) {
        if (c.data == "Time") {
          row.push(renderTime(selected[i][c.data] || "", ""));
        } else {
          row.push(selected[i][c.data] || "");
        }
      }
      s.push(row.join("\t"));
    }
    waitAnimation("waiting");
    const r = await LLMAskLog(s.join("\n"));
    askLLMDialog = true;
    if (r.Error != "") {
      waitAnimation("ng");
      askLLMError = r.Error;
      return;
    }
    askLLMResult = r.Results;
    waitAnimation("ok");
  };

</script>

<svelte:window onresize={resizeLogCountChart} />

<div class="flex flex-col max-h-[calc(100vh-50px)] overflow-y-auto pb-2">
  <div id="chart"></div>
  <div class="mx-2 mt-2">
    <div>
      <table id="netFlowTable" class="display compact" style="width:99%"></table>
    </div>
  </div>
  <div class="flex justify-end space-x-2 mr-2 py-2">
    <GradientButton
      shadow
      color="blue"
      type="button"
      onclick={() => (showFilter = true)}
      size="xs"
    >
      <Icon path={icons.mdiFilter} size={1} />
      {$_("Trap.Filter")}
    </GradientButton>
    <GradientButton
      shadow
      color="red"
      type="button"
      onclick={deleteAll}
      size="xs"
    >
      <Icon path={icons.mdiTrashCan} size={1} />
      {$_("Traps.DeleteAllLogs")}
    </GradientButton>
    {#if logs.length > 0}
      <GradientButton
        shadow
        type="button"
        color="green"
        onclick={() => {
          showReport = true;
        }}
        size="xs"
      >
        <Icon path={icons.mdiChartPie} size={1} />
        {$_("Trap.Report")}
      </GradientButton>
      {#if selectedCount > 0}
        {#if selectedCount === 1}
          <GradientButton
            shadow
            color={hasAI ? "pink" : "blue"}
            type="button"
            onclick={watch}
            size="xs"
          >
            <Icon path={hasAI ? icons.mdiAutoFix : icons.mdiEye} size={1} />
            {hasAI ? $_("AIPollingAssist.AIAssist") : $_("Trap.Watch")}
          </GradientButton>
        {/if}
        <GradientButton
          shadow
          color="cyan"
          type="button"
          onclick={copy}
          size="xs"
        >
          {#if copied}
            <Icon path={icons.mdiCheck} size={1} />
          {:else}
            <Icon path={icons.mdiContentCopy} size={1} />
          {/if}
          Copy
        </GradientButton>
        {#if hasAI}
          <GradientButton
            shadow
            color="pink"
            type="button"
            onclick={askLLM}
            size="xs"
          >
            <Icon path={icons.mdiBrain} size={1} />
            {$_('MIBBrowser.AIExplain')}
          </GradientButton>
        {/if}
        <GradientButton>
          {$_('Address.AddressInfo')}
          <Icon path={icons.mdiChevronDown} size={1} />
        </GradientButton>
        <Dropdown bind:isOpen={addrInfoOpen} class="w-44 bg-white dark:bg-gray-700 text-gray-900 dark:text-white list-none">
          {#each addrList as a}
            <DropdownItem class="text-gray-900 dark:text-white hover:bg-gray-100 dark:hover:bg-gray-600" onclick={() => showAddrInfoFunc(a)}>{a}</DropdownItem>
          {/each}
        </Dropdown>
      {/if}
    {/if}
    <GradientButton
      shadow
      color="lime"
      type="button"
      onclick={saveCSV}
      size="xs"
    >
      <Icon path={icons.mdiFileDelimited} size={1} />
      CSV
    </GradientButton>
    <GradientButton
      shadow
      color="lime"
      type="button"
      onclick={saveExcel}
      size="xs"
    >
      <Icon path={icons.mdiFileExcel} size={1} />
      Excel
    </GradientButton>
    <GradientButton
      shadow
      type="button"
      color="teal"
      onclick={refresh}
      size="xs"
    >
      <Icon path={icons.mdiRecycle} size={1} />
      {$_("Trap.Reload")}
    </GradientButton>
  </div>
</div>

<NetFlowReport bind:show={showReport} {logs} />

<Polling bind:show={showPolling} pollingTmp={polling} />
<AIPollingAssistDialog
  bind:show={showAIAssist}
  nodeID={aiNodeID}
  initialPrompt={aiPrompt}
  autoAnalyze={false}
  on:apply={onApplyAIAssist}
/>

<Modal
  bind:open={showFilter}
  size="md"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[64vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#" onsubmit={(e) => { e.preventDefault(); showFilter = false; refresh(); }}>
    <h3 class="shrink-0 mb-3 font-medium text-gray-900 dark:text-white">
      {$_("Trap.Filter")}
    </h3>
    <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 space-y-4">
    <TimeRangeFilter bind:start={filter.Start} bind:end={filter.End} />
    <Checkbox bind:checked={filter.Single}>{$_("NetFlow.Single")}</Checkbox>
    {#if filter.Single}
      <div class="grid gap-2 grid-cols-2">
        <Label class="space-y-1 text-xs">
          <span>IP</span>
          <CodeJar
            class="h-9 text-xs"
            singleLine
            syntax="regex"
            {highlight}
            bind:value={filter.SrcAddr}
          />
        </Label>
        <Label class="space-y-1 text-xs">
          <span>{$_("NetFlow.Port")}</span>
          <Input
            class="h-9 w-24 text-right text-xs"
            type="number"
            min="0"
            max="65554"
            bind:value={filter.SrcPort}
            size="sm"
          />
        </Label>
      </div>
      <div class="grid gap-2 grid-cols-2">
        <Label class="space-y-1 text-xs">
          <span>{$_("NetFlow.Loc")}</span>
          <CodeJar
            class="h-9 text-xs"
            singleLine
            syntax="regex"
            {highlight}
            bind:value={filter.SrcLoc}
          />
        </Label>
        <Label class="space-y-1 text-xs">
          <span>MAC</span>
          <CodeJar
            class="h-9 text-xs"
            singleLine
            syntax="regex"
            {highlight}
            bind:value={filter.SrcMAC}
          />
        </Label>
      </div>
    {:else}
      <div class="grid gap-2 grid-cols-2">
        <Label class="space-y-1 text-xs">
          <span>{$_("NetFlow.SrcAddr")}</span>
          <CodeJar
            class="h-9 text-xs"
            singleLine
            syntax="regex"
            {highlight}
            bind:value={filter.SrcAddr}
          />
        </Label>
        <Label class="space-y-1 text-xs">
          <span>{$_("NetFlow.Port")}</span>
          <Input
            class="h-9 w-24 text-right text-xs"
            type="number"
            min="0"
            max="65554"
            bind:value={filter.SrcPort}
            size="sm"
          />
        </Label>
      </div>
      <div class="grid gap-2 grid-cols-2">
        <Label class="space-y-1 text-xs">
          <span>{$_("NetFlow.Loc")}</span>
          <CodeJar
            class="h-9 text-xs"
            singleLine
            syntax="regex"
            {highlight}
            bind:value={filter.SrcLoc}
          />
        </Label>
        <Label class="space-y-1 text-xs">
          <span>MAC</span>
          <CodeJar
            class="h-9 text-xs"
            singleLine
            syntax="regex"
            {highlight}
            bind:value={filter.SrcMAC}
          />
        </Label>
      </div>
      <div class="grid gap-2 grid-cols-2">
        <Label class="space-y-1 text-xs">
          <span>{$_("NetFlow.DstAddr")}</span>
          <CodeJar
            class="h-9 text-xs"
            singleLine
            syntax="regex"
            {highlight}
            bind:value={filter.DstAddr}
          />
        </Label>
        <Label class="space-y-1 text-xs">
          <span>{$_("NetFlow.Port")}</span>
          <Input
            class="h-9 w-24 text-right text-xs"
            type="number"
            min="0"
            max="65554"
            bind:value={filter.DstPort}
            size="sm"
          />
        </Label>
      </div>
      <div class="grid gap-2 grid-cols-2">
        <Label class="space-y-1 text-xs">
          <span>{$_("NetFlow.Loc")}</span>
          <CodeJar
            class="h-9 text-xs"
            singleLine
            syntax="regex"
            {highlight}
            bind:value={filter.DstLoc}
          />
        </Label>
        <Label class="space-y-1 text-xs">
          <span>MAC</span>
          <CodeJar
            class="h-9 text-xs"
            singleLine
            syntax="regex"
            {highlight}
            bind:value={filter.DstMAC}
          />
        </Label>
      </div>
    {/if}
    <div class="grid gap-2 grid-cols-2">
      <Label class="space-y-1 text-xs">
        <span>{$_("NetFlow.Protocol")}</span>
        <CodeJar
          class="h-9 text-xs"
          singleLine
          syntax="regex"
          {highlight}
          bind:value={filter.Protocol}
        />
      </Label>
      <Label class="space-y-1 text-xs">
        <span>{$_("NetFlow.TCPFlags")}</span>
        <CodeJar
          class="h-9 text-xs"
          singleLine
          syntax="regex"
          {highlight}
          bind:value={filter.TCPFlags}
        />
      </Label>
    </div>
    </div>
    <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-3 border-t border-gray-200 dark:border-gray-700">
      <GradientButton
        shadow
        color="blue"
        type="button"
        onclick={() => {
          showFilter = false;
          refresh();
        }}
        size="xs"
      >
        <Icon path={icons.mdiSearchWeb} size={1} />
        {$_("Trap.Search")}
      </GradientButton>
      <GradientButton
        shadow
        color="teal"
        type="button"
        onclick={() => {
          showFilter = false;
        }}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_("Trap.Cancel")}
      </GradientButton>
    </div>
  </form>
</Modal>

<Modal bind:open={showLoading} size="sm" dismissable={false} outsideclose={false} class="w-full" transitionParams={{ duration: 0 }}>
  <div>
    <Spinner />
    <span class="ml-2"> {$_("Syslog.Loading")} </span>
  </div>
</Modal>

<AddressInfo
  bind:show = {showAddrInfo}
  {address}
/>

<AskLLMDialog bind:show={askLLMDialog} content={askLLMResult}  error={askLLMError}/>

<Neko bind:show={showNeko} status={nekoStatus} />

<style>
  #chart {
    min-height: 250px;
    height: 25vh;
    width: 95vw;
    margin: 0 auto;
  }
</style>
