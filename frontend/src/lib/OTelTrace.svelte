<script lang="ts">
  import { Modal, GradientButton } from "flowbite-svelte";
  import { tick } from "svelte";
  import {Icon} from "mdi-svelte-ts";
  import * as icons from "@mdi/js"; 
  import { getTableLang, renderTimeMili } from "./common";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import { _ } from "svelte-i18n";
  import { currentLang } from "../i18n/i18n";
  import { GetOTelTrace } from "../../wailsjs/go/main/App";
  import {showOTelTimeline  } from "./chart/otel";


  export let show: boolean = false;
  export let trace : any =undefined;

  let data : any = undefined;
  let spans : any = [];

  let name = "";

  const onOpen = async () => {
    data = await GetOTelTrace(trace.Bucket,trace.TraceID);
    name = trace.Hosts + " " + trace.Services + " " + trace.Scopes;
    if (data) {
      spans = data.Spans;
      showTimeline();
      showTable();
    }
  };

  let chart :any  = undefined;

  const showTimeline = async () => {
    await tick();
    chart = showOTelTimeline("traceTimeline", data);
  }

  const getColumns = () => [
    {
      data: "Name",
      title: $_('OTel.Name'),
      width: "15%",
    },
    {
      data: "Service",
      title: $_('OTel.Service'),
      width: "10%",
    },
    {
      data: "Start",
      title: $_('OTel.StartTime'),
      width: "13%",
      render: renderTimeMili,
    },
    {
      data: "End",
      title: $_('OTel.EndTime'),
      width: "13%",
      render: renderTimeMili,
    },
    {
      data: "Dur",
      title: $_('OTel.Dur'),
      width: "8%",
      render: (v:number) => (v * 1000).toFixed(3) + " mSec",
      "className": "dt-right",
    },
    {
      data: "SpanID",
      title: $_('OTel.SpanID') || "Span ID",
      width: "12%",
    },
    {
      data: "ParentSpanID",
      title: $_('OTel.PSpanID'),
      width: "12%",
    },
    {
      data: "Attributes",
      title: $_('OTel.Attributes'),
      width: "12%",
      render: (s: any) => s.join(" "),
    },
  ];

  let selectedCount = 0;
  let table: any = undefined;

  const showTable = async () => {
    selectedCount = 0;
    const el = document.querySelector("#traceTable");
    if (!el) {
      return;
    }
    if (table && DataTable.isDataTable("#traceTable")) {
      table.off("select");
      table.off("deselect");
      table.destroy();
      table = undefined;
    }
    el.innerHTML = "";
    table = new DataTable("#traceTable", {
      destroy: true,
      paging: false,
      searching: false,
      info: false,
      scrollY: "20vh",
      columns: getColumns(),
      data: spans,
      order: [[2, "asc"]],
      language: getTableLang(),
      select: {
        style: "single",
      },
    });
    table.on("select", () => {
      if (!table) return;
      selectedCount = table.rows({ selected: true }).count();
    });
    table.on("deselect", () => {
      if (!table) return;
      selectedCount = table.rows({ selected: true }).count();
    });
  };

  const close = () => {
    show = false;
  };

  const resizeChart = () => {
    if (chart) {
      chart.resize();
    }
  }


  let prevLang = "";
  $: if (show) {
    prevLang = $currentLang;
    onOpen();
  }

  $: if (show && prevLang && prevLang !== $currentLang && spans.length > 0) {
    prevLang = $currentLang;
    showTable();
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
  <div class="flex-1 min-h-0 flex flex-col space-y-3 overflow-hidden">
    <div class="shrink-0 font-medium truncate" title={name}>
      {name}
    </div>
    <div id="traceTimeline" class="shrink-0"></div>
    <div class="flex-1 min-h-0 overflow-hidden flex flex-col dt-flex-table">
      <table id="traceTable" class="display compact" style="width:99%"></table>
    </div>
    <div class="shrink-0 flex justify-end items-center space-x-2 pt-2 border-t border-gray-200 dark:border-gray-700">
      <GradientButton shadow type="button" color="teal" onclick={close} size="xs">
        <Icon path={icons.mdiCancel} size={1} />
        {$_('OTel.Close') || $_('SyslogReport.Close')}
      </GradientButton>
    </div>
  </div>
</Modal>

<style>
  #traceTimeline {
    min-height: 280px;
    height: 44vh;
    width: 98%;
    margin: 0 auto;
  }
</style>