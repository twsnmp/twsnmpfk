<script lang="ts">
  import "../assets/css/jquery.dataTables.css";
  import {
    GradientButton,
    Modal,
    Label,
    Input,
    Select,
    Spinner,
    Button,
    Dropdown,
    DropdownItem,
  } from "flowbite-svelte";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { onMount, tick } from "svelte";
  import {
    GetSyslogs,
    ExportSyslogs,
    GetDefaultPolling,
    AutoGrok,
    DeleteAllSyslog,
    ExportAny,
    LLMAskLog,
    GetMapConf,
  } from "../../wailsjs/go/main/App";
  import { renderState, renderTime, getTableLang, renderTimeMili } from "./common";
  import { showLogLevelChart, resizeLogLevelChart } from "./chart/loglevel";
  import {
    showLogCountChart,
    resizeLogCountChart,
    showMagicTimeChart,
    showMagicHourChart,
    showMagicSumChart,
    showMagicGraphChart,
  } from "./chart/logcount";
  import SyslogReport from "./SyslogReport.svelte";
  import Polling from "./Polling.svelte";
  import AIPollingAssistDialog from "./AIPollingAssistDialog.svelte";
  import AddressInfo from "./AddressInfo.svelte";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import type { datastore, main } from "wailsjs/go/models";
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
  let showPolling = false;
  let showFilter = false;
  let showLoading = false;
  let addrInfoOpen = false;
  let showAddrInfo = false;
  let address = "";
  let addrList: any = [];
  const filter: main.SyslogFilterEnt = {
    Start: "",
    End: "",
    Severity: 6,
    Host: "",
    Tag: "",
    Message: "",
  };
  let showNeko = false;
  let nekoStatus: "" | "waiting" | "ok" | "ng" = "";

  $: levelList = [
    { name: $_("Syslog.All"), value: 7 },
    { name: $_("Syslog.Info"), value: 6 },
    { name: $_("Syslog.Warn"), value: 4 },
    { name: $_("Syslog.Low"), value: 3 },
    { name: $_("Syslog.High"), value: 2 },
  ];

  const showTable = async () => {
    await tick();
    const el = document.getElementById("syslogTable");
    if (!el) {
      return;
    }
    if (table && DataTable.isDataTable("#syslogTable")) {
      table.off("select");
      table.off("deselect");
      table.destroy();
      table = undefined;
    }
    el.innerHTML = "";
    selectedCount = 0;
    table = new DataTable("#syslogTable", {
      destroy: true,
      columns: getColumns(),
      data: data,
      pageLength: window.innerHeight > 1000 ? 25 : 10,
      stateSave: true,
      order: [[1, "desc"]],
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
    const ipReg = /\d{1,3}(\.\d{1,3}){3}/g;
    const macReg = /[0-9a-fA-F]{2}(:[0-9a-fA-F]{2}){5}/gi;
    const m = new Map();
    for (let i = 0; i < selected.length; i++) {
      const l = selected[i].Message;
      const ips = l.match(ipReg);
      if (ips) {
        for (const ip of ips) {
          if (ip && !m.has(ip)) {
            m.set(ip, true);
            addrList.push(ip);
          }
        }
      }
      const macs = l.match(macReg);
      if (macs) {
        for (const mac of macs) {
          if (mac && !m.has(mac)) {
            m.set(mac, true);
            addrList.push(mac);
          }
        }
      }
      if (addrList.length > 10) {
        break;
      }
    }
  };
  const showAddrInfoFunc = (a: string) => {
    address = a;
    showAddrInfo = true;
  };

  const refresh = async () => {
    showLoading = true;
    try {
      filter.Severity *= 1;
      logs = await GetSyslogs(filter);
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
    chart = showLogLevelChart("chart", logs, zoomCallBack);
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
      data: "Level",
      title: $_("Syslog.Level"),
      width: "6%",
      className: "whitespace-nowrap",
      render: renderState,
    },
    {
      data: "Time",
      title: $_("Syslog.Time"),
      width: "18%",
      className: "whitespace-nowrap",
      render: renderTimeMili,
    },
    {
      data: "Host",
      title: $_("Syslog.Host"),
      width: "15%",
      className: "whitespace-nowrap",
    },
    {
      data: "Type",
      title: $_("Syslog.Type"),
      width: "9%",
      className: "whitespace-nowrap",
    },
    {
      data: "Tag",
      title: $_("Syslog.Tag"),
      width: "12%",
      className: "whitespace-nowrap",
      render: (data:any, type:any, row:any) => {
                if (type === 'display') {
                    var maxLen = 30;
                    if (data.length > maxLen) {
                        return data.substr(0, maxLen) + '...';
                    }
                }
                return data;
            }      
    },
    {
      data: "Message",
      title: $_("Syslog.Message"),
      width: "40%",
      render: (data:any, type:any, row:any) => {
                if (type === 'display') {
                    var maxLen = 200;
                    if (data.length > maxLen) {
                        return data.substr(0, maxLen) + '...';
                    }
                }
                return data;
            }      
    },
  ];


  let hasAI = false;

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
    ExportSyslogs("csv", filter, "");
  };

  const saveExcel = () => {
    ExportSyslogs("excel", filter, chart ? chart.getDataURL() : "");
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
          row.push(selected[i][c.data] || "");
        }
      }
      s.push(row.join("\t"));
    }
    copyText(s.join("\n"));
    copied = true;
    setTimeout(() => (copied = false), 2000);
  };

  let polling: datastore.PollingEnt | undefined = undefined;

  let showAIAssist = false;
  let aiPrompt = "";
  let aiNodeID = "";

  const checkAI = async () => {
    const conf = await GetMapConf();
    hasAI = !!(conf && conf.LLMProvider && conf.LLMProvider !== "none");
  };

  const watch = async () => {
    const d = table.rows({ selected: true }).data();
    if (!d || d.length != 1) {
      return;
    }
    if (hasAI) {
      aiNodeID = d[0].Host;
      aiPrompt = get(_)("AIPollingAssist.PromptSyslog", {
        values: {
          host: d[0].Host,
          type: d[0].Type,
          tag: d[0].Tag,
          message: d[0].Message,
        },
      });
      showAIAssist = true;
      return;
    }
    polling = await GetDefaultPolling(d[0].Host);
    polling.Extractor = await AutoGrok(d[0].Message);
    if (polling.Extractor == "") {
      polling.Mode = "count";
      polling.Script = "count < 1";
    }
    polling.Name = `syslog`;
    polling.Type = "syslog";
    polling.Filter = d[0].Type + " " + d[0].Tag;
    polling.Params = d[0].Host;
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
    if (await DeleteAllSyslog()) {
      refresh();
    }
  };

  const highlight = (code: string, syntax: string | undefined) => {
    if (!syntax) {
      return "";
    }
    return Prism.highlight(code, Prism.languages[syntax], syntax);
  };

  let showMagic = false;
  let magicData: any;
  let magicDataOrg: any;
  let magicCopied = false;
  let magicSelectedCount = 0;
  let magicTable: any;

  const magicColumnsDefault = [
    {
      data: "Time",
      title: $_("Syslog.Time"),
      render: renderTime,
    },
    {
      data: "Host",
      title: $_("Syslog.Host"),
    },
    {
      data: "Type",
      title: $_("Syslog.Type"),
    },
    {
      data: "Tag",
      title: $_("Syslog.Tag"),
    },
  ];

  let magicColumns: any = [];

  const regCut = /[\{\}"'[;,\]\[]+?/g;
  const regSplunk = /^([a-zA-Z0-9-+]+)=(\S+)$/;
  const regJson = /^\s*\{.*\}\s*$/;
  const regs = [
    {
      type: "timeHHMMSS",
      pattern: `[0-9]{2}:[0-9]{2}:[0-9]{2}`,
      regex: undefined as any,
      count: 0,
    },
    {
      type: "timeHHMM",
      pattern: `[0-9]{2}:[0-9]{2}`,
      regex: undefined,
      count: 0,
    },
    {
      type: "ipv4",
      pattern: `[0-9]{1,3}\\.[0-9]{1,3}\\.[0-9]{1,3}\\.[0-9]{1,3}`,
      regex: undefined,
      count: 0,
    },
    {
      type: "mac",
      pattern: `[0-9a-fA-F]{2}:[0-9a-fA-F]{2}:[0-9a-fA-F]{2}:[0-9a-fA-F]{2}:[0-9a-fA-F]{2}:[0-9a-fA-F]{2}`,
      regex: undefined,
      count: 0,
    },
    {
      type: "url",
      pattern: `https?:\\/\\/[a-z@A-Z_\\.-]+`,
      regex: undefined,
      count: 0,
    },
    {
      type: "mail",
      pattern: `[a-zA-Z]+[0-9a-zA-Z\\._-]+@[a-zA-Z_\\.-]+`,
      regex: undefined,
      count: 0,
    },
    {
      type: "number",
      pattern: `-?[0-9]+[0-9.]*`,
      regex: undefined as any,
      count: 0,
    },
  ];

  const getFilter = (m: string): any => {
    const j = m.match(regJson);
    if (j) {
      try {
        const o = JSON.parse(m);
        if (typeof o == "object") {
          const keys = Object.keys(o);
          if (keys.length > 0) {
            keys.forEach((k: string) => {
              const v = o[k];
              if (typeof v == "number" || v.match(/^-?[0-9]+[0-9.]*$/)) {
                magicChartNumEntList.push({
                  name: k,
                  value: k,
                });
              } else {
                magicChartCatEntList.push({
                  name: k,
                  value: k,
                });
              }
            });
            return {
              headers: keys,
              json: true,
            };
          }
        }
      } catch (e) {
        console.warn(e);
      }
    }
    m = m.replaceAll(regCut, " ");
    m = m.replaceAll("->", " ");
    const a = m.split(/\s+/);
    const r: string[] = [];
    const h: string[] = [];
    magicChartNumEntList = [];
    magicChartCatEntList = [];
    regs.forEach((p) => {
      if (!p.regex) {
        p.regex = new RegExp("^" + p.pattern + "$");
      }
      p.count = 1;
    });
    a.forEach((e: string) => {
      if (!e || e == ":") {
        return;
      }
      const f = e.match(regSplunk);
      if (f) {
        const n = f[1];
        h.push(n);
        r.push(n + "=([^ ,;]+)");
        if (f[2].match(/-?[0-9]+[0-9.]*/)) {
          magicChartNumEntList.push({
            name: n,
            value: n,
          });
        } else {
          magicChartCatEntList.push({
            name: n,
            value: n,
          });
        }
        return;
      }
      for (const p of regs) {
        if (e.match(p.regex)) {
          const n = p.type + "_" + p.count;
          h.push(n);
          if (p.type == "number") {
            magicChartNumEntList.push({
              name: n,
              value: n,
            });
          } else if (!p.type.startsWith("time")) {
            magicChartCatEntList.push({
              name: n,
              value: n,
            });
          }
          p.count++;
          r.push("(" + p.pattern + ")+");
          return;
        }
      }
      r.push(e);
    });
    return {
      headers: h,
      paterns: r,
      json: false,
    };
  };

  const showMagicTable = async () => {
    await tick();
    if (magicTable && DataTable.isDataTable("#magicTable")) {
      magicTable.clear();
      magicTable.destroy(true);
      magicTable = undefined;
      const e = document.getElementById("magicTableBase");
      if (e) {
        e.innerHTML = `<table id="magicTable" class="display compact" style="width:99%"></table>`;
      }
    }
    magicSelectedCount = 0;
    magicTable = new DataTable("#magicTable", {
      columns: magicColumns,
      data: magicData,
      language: getTableLang(),
      select: {
        style: "multi+shift",
      },
    });
    magicTable.on("select", () => {
      magicSelectedCount = magicTable.rows({ selected: true }).count();
    });
    magicTable.on("deselect", () => {
      magicSelectedCount = magicTable.rows({ selected: true }).count();
    });
  };

  let magicChartType = "count";
  let magicChartNumEntList: any = [];
  let magicChartCatEntList: any = [];
  let magicNumEnt = "";
  let magicCatEnt = "";
  let magicCatEnt2 = "";

  let magicChartTypes: any = [];

  const showMagicChart = async () => {
    await tick();
    switch (magicChartType) {
      case "count":
        showLogCountChart("magicChart", magicData, magicZoomCallBack);
        break;
      case "time":
        if (!magicNumEnt) {
          return;
        }
        showMagicTimeChart("magicChart", magicData, magicNumEnt);
        break;
      case "hour":
        showMagicHourChart("magicChart", magicData, magicNumEnt);
        break;
      case "sum":
        showMagicSumChart("magicChart", magicData, magicCatEnt);
        break;
      case "graph":
        showMagicGraphChart("magicChart", magicData, magicCatEnt, magicCatEnt2);
        break;
    }
  };

  const magicZoomCallBack = (st: number, et: number) => {
    magicData = [];
    magicDataOrg.forEach((l: any) => {
      if (l.Time >= st && l.Time <= et) {
        magicData.push(l);
      }
    });
    showMagicTable();
  };

  const magic = async () => {
    const d = table.rows({ selected: true }).data();
    if (!d || d.length != 1) {
      return;
    }
    const f = getFilter(d[0].Message);
    magicColumns = [];
    magicColumnsDefault.forEach((c) => {
      magicColumns.push(c);
    });
    f.headers.forEach((h: string) => {
      magicColumns.push({
        data: h,
        title: h,
      });
    });
    magicDataOrg = [];
    let st = Infinity;
    let et = 0;
    if (f.json) {
      for (let i = 0; i < logs.length; i++) {
        const log = logs[i];
        try {
          const o = JSON.parse(log.Message);
          let hit = true;
          for (const k of f.headers) {
            if (!Object.hasOwn(o, k)) {
              hit = false;
              break;
            }
          }
          if (!hit) {
            continue;
          }
          const r: any = {
            Time: log.Time,
            Host: log.Host,
            Type: log.Type,
            Tag: log.Tag,
          };
          f.headers.forEach((k: string) => {
            r[k] = o[k];
          });
          st = Math.min(st, log.Time);
          et = Math.max(et, log.Time);
          magicDataOrg.push(r);
        } catch {
          continue;
        }
      }
    } else {
      const reg = new RegExp(f.paterns.join(`.+?`));
      for (let i = 0; i < logs.length; i++) {
        const log = logs[i];
        const m = log.Message.match(reg);
        if (!m || m.length < f.headers.length + 1) {
          continue;
        }
        const r: any = {
          Time: log.Time,
          Host: log.Host,
          Type: log.Type,
          Tag: log.Tag,
        };
        f.headers.forEach((e: string, i: number) => {
          r[e] = m[i + 1];
        });
        st = Math.min(st, log.Time);
        et = Math.max(et, log.Time);
        magicDataOrg.push(r);
      }
    }
    magicData = [];
    magicDataOrg.forEach((l: any) => {
      magicData.push(l);
    });
    showMagic = true;
    magicChartType = "count";
    magicChartTypes = [{ name: $_("Syslog.Count"), value: "count" }];
    if (magicChartNumEntList.length > 0) {
      magicChartTypes.push({ name: $_("Syslog.TimeChart"), value: "time" });
      if (et - st > 3600 * 1000 * 1000 * 1000) {
        magicChartTypes.push({ name: $_("Syslog.PerHourSum"), value: "hour" });
      }
    }
    if (magicChartCatEntList.length > 0) {
      magicChartTypes.push({ name: $_("Syslog.MagicBarChart"), value: "sum" });
      if (magicChartCatEntList.length > 1) {
        magicChartTypes.push({ name: $_("SyslogMagicGraph"), value: "graph" });
      }
    }
    showMagicTable();
    showMagicChart();
  };

  const exportMagic = (t: string) => {
    const ed: any = {
      Title: "TWSNMP_Syslog_Magic",
      Header: magicColumns.map((e: any) => e.title),
      Data: [],
      Image: "",
    };
    for (const d of magicData) {
      const row: any = [];
      for (const c of magicColumns) {
        if (c.data == "Time") {
          row.push(renderTime(d[c.data] || "", ""));
        } else {
          row.push(d[c.data] || "");
        }
      }
      ed.Data.push(row);
    }
    ExportAny(t, ed);
  };

  const copyMagic = () => {
    const selected = magicTable.rows({ selected: true }).data();
    let s: string[] = [];
    const h = magicColumns.map((e: any) => e.title);
    s.push(h.join("\t"));
    for (let i = 0; i < selected.length; i++) {
      const row: any = [];
      for (const c of magicColumns) {
        if (c.data == "Time") {
          row.push(renderTime(selected[i][c.data] || "", ""));
        } else {
          row.push(selected[i][c.data] || "");
        }
      }
      s.push(row.join("\t"));
    }
    copyText(s.join("\n"));
    magicCopied = true;
    setTimeout(() => (magicCopied = false), 2000);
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

<svelte:window
  onresize={() => {
    resizeLogLevelChart();
    resizeLogCountChart();
  }}
/>

<div class="flex flex-col max-h-[calc(100vh-50px)] overflow-y-auto pb-2">
  <div id="chart"></div>
  <div class="mx-2 mt-2">
    <div>
      <table id="syslogTable" class="display compact" style="width:99%"></table>
    </div>
  </div>
  <div class="flex justify-end space-x-2 mr-2 py-2">
    {#if selectedCount == 1}
      <GradientButton
        shadow
        color={hasAI ? "pink" : "blue"}
        type="button"
        onclick={watch}
        size="xs"
      >
        <Icon path={hasAI ? icons.mdiAutoFix : icons.mdiEye} size={1} />
        {hasAI ? $_("AIPollingAssist.AIAssist") : $_("Syslog.Polling")}
      </GradientButton>
      <GradientButton
        shadow
        color="cyan"
        type="button"
        onclick={magic}
        size="xs"
      >
        <Icon path={icons.mdiMagicStaff} size={1} />
        {$_("Syslog.MagicBtn")}
      </GradientButton>
    {/if}
    {#if selectedCount > 0}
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
    <GradientButton
      shadow
      color="blue"
      type="button"
      onclick={() => (showFilter = true)}
      size="xs"
    >
      <Icon path={icons.mdiFilter} size={1} />
      {$_("Syslog.Filter")}
    </GradientButton>
    <GradientButton
      shadow
      color="red"
      type="button"
      onclick={deleteAll}
      size="xs"
    >
      <Icon path={icons.mdiTrashCan} size={1} />
      {$_("Syslog.DeleteAllLogs")}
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
        {$_("Syslog.Report")}
      </GradientButton>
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
      {$_("Syslog.Reload")}
    </GradientButton>
  </div>
</div>

<SyslogReport bind:show={showReport} {logs} />

<Polling bind:show={showPolling} pollingTmp={polling} />
<AIPollingAssistDialog
  bind:show={showAIAssist}
  nodeID={aiNodeID}
  initialPrompt={aiPrompt}
  autoAnalyze={false}
  on:apply={onApplyAIAssist}
/>

<Modal bind:open={showFilter} size="md" dismissable={false} outsideclose={false} class="w-full">
  <form class="flex flex-col space-y-4" action="#" onsubmit={(e) => { e.preventDefault(); showFilter = false; refresh(); }}>
    <h3 class="mb-1 font-medium text-gray-900 dark:text-white">
      {$_("Syslog.Filter")}
    </h3>
    <TimeRangeFilter bind:start={filter.Start} bind:end={filter.End} />
    <div class="grid gap-2 grid-cols-3">
      <Label class="space-y-1 text-xs">
        <span>{$_("Syslog.Level")}</span>
        <Select
          classes={{ select: "h-9 py-1 text-xs" }}
          items={levelList}
          bind:value={filter.Severity}
          placeholder={$_("Syslog.SelectLevel")}
          size="sm"
        />
      </Label>
      <Label class="space-y-1 text-xs">
        <span>{$_("Syslog.Host")}</span>
        <CodeJar
          class="h-9 text-xs"
          singleLine
          syntax="regex"
          {highlight}
          bind:value={filter.Host}
        />
      </Label>
      <Label class="space-y-1 text-xs">
        <span>{$_("Syslog.Tag")}</span>
        <CodeJar
          class="h-9 text-xs"
          singleLine
          syntax="regex"
          {highlight}
          bind:value={filter.Tag}
        />
      </Label>
    </div>
    <Label class="space-y-1 text-xs">
      <span>{$_("Syslog.Message")}</span>
      <CodeJar
        class="h-9 text-xs"
        singleLine
        syntax="regex"
        {highlight}
        bind:value={filter.Message}
      />
    </Label>
    <div class="flex justify-end space-x-2 mr-2">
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
        {$_("Syslog.Search")}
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
        {$_("Syslog.Calcel")}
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

<Modal
  bind:open={showMagic}
  size="xl"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[86vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <div class="flex-1 min-h-0 flex flex-col space-y-3 overflow-hidden">
    <div id="magicChart" class="shrink-0"></div>
    <div class="flex-1 min-h-0 overflow-auto px-2" id="magicTableBase">
      <table id="magicTable" class="display compact" style="width:99%"></table>
    </div>
    <div class="shrink-0 flex flex-wrap justify-end items-center gap-2 pt-2 border-t border-gray-200 dark:border-gray-700">
      {#if magicData.length > 0}
        <Select
          size="sm"
          items={magicChartTypes}
          bind:value={magicChartType}
          placeholder={$_("Syslog.ChartType")}
          class="w-96"
          onchange={showMagicChart}
        />
        {#if magicChartType == "hour" || magicChartType == "time"}
          <Select
            size="sm"
            items={magicChartNumEntList}
            bind:value={magicNumEnt}
            placeholder={$_("Syslog.NumData")}
            class="w-96"
            onchange={showMagicChart}
          />
        {:else if magicChartType == "sum" || magicChartType == "graph"}
          <Select
            size="sm"
            items={magicChartCatEntList}
            bind:value={magicCatEnt}
            placeholder={$_("Syslog.CatData")}
            class="w-96"
            onchange={showMagicChart}
          />
          {#if magicChartType == "graph"}
            <Select
              size="sm"
              items={magicChartCatEntList}
              bind:value={magicCatEnt2}
              placeholder={$_("Syslog.CatData")}
              class="w-96"
              onchange={showMagicChart}
            />
          {/if}
        {/if}
        {#if magicSelectedCount > 0}
          <GradientButton
            shadow
            color="cyan"
            type="button"
            onclick={copyMagic}
            size="xs"
          >
            {#if magicCopied}
              <Icon path={icons.mdiCheck} size={1} />
            {:else}
              <Icon path={icons.mdiContentCopy} size={1} />
            {/if}
            Copy
          </GradientButton>
        {/if}
        <GradientButton
          shadow
          color="lime"
          type="button"
          onclick={() => {
            exportMagic("csv");
          }}
          size="xs"
        >
          <Icon path={icons.mdiFileDelimited} size={1} />
          CSV
        </GradientButton>
        <GradientButton
          shadow
          color="lime"
          type="button"
          onclick={() => {
            exportMagic("excel");
          }}
          size="xs"
        >
          <Icon path={icons.mdiFileExcel} size={1} />
          Excel
        </GradientButton>
      {/if}
      <GradientButton
        shadow
        type="button"
        color="teal"
        onclick={() => (showMagic = false)}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_("MIBBrowser.Close")}
      </GradientButton>
    </div>
  </div>
</Modal>

<AddressInfo bind:show={showAddrInfo} {address} />

<AskLLMDialog bind:show={askLLMDialog} content={askLLMResult}  error={askLLMError}/>

<Neko bind:show={showNeko} status={nekoStatus} />

<style>
  #chart {
    min-height: 250px;
    height: 25vh;
    width: 95vw;
    margin: 0 auto;
  }
  #magicChart {
    min-height: 250px;
    height: 25vh;
    width: 95%;
    margin: 0 auto;
  }
</style>
