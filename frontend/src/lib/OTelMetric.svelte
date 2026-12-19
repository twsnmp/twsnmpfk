<script lang="ts">
  import { Modal, GradientButton, Select } from "flowbite-svelte";
  import { tick } from "svelte";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { _ } from "svelte-i18n";
  import { currentLang } from "../i18n/i18n";
  import { GetOTelMetric } from "../../wailsjs/go/main/App";
  import { showOTelTimeChart, showOTelHistogram } from "./chart/otel";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import { getTableLang, renderTime, renderCount, renderFloat3 } from "./common";

  export let show: boolean = false;
  export let metric: any = undefined;

  let data: any = [];
  let metricType = "";
  let metricName = "";
  let metricIndexes: any = [];
  let metricIndex = "";

  const onOpen = async () => {
    const d = await GetOTelMetric(metric);
    if (d && d.DataPoints) {
      data = d.DataPoints;
      metricType = d.Type;
      metricName = d.Host + " " + d.Service + " " + d.Scope + " " + d.Name;
      const m = new Map();
      metricIndexes = [];
      for (const d of data) {
        const k = d.Attributes.join(" ");
        if (!m.get(k)) {
          m.set(k, true);
          metricIndexes.push({
            name: k,
            value: k,
          });
        }
      }
      if (metricIndexes.length > 0) {
        metricIndex = metricIndexes[0].value;
      }
    }
    showTable();
    await tick();
    showTimeChart();
  };

  let chart: any = undefined;

  const showTimeChart = () => {
    if(chart) {
      chart.dispose();
      chart = undefined;
    }
    chart = showOTelTimeChart("metricChart", data, metricIndex, metricType);
  };

  const showHistogram = () => {
    const d = table.rows({ selected: true }).data();
    if (!d || d.length != 1 || !d[0].BucketCounts) {
      return;
    }
    if(chart) {
      chart.dispose();
      chart = undefined;
    }
    chart = showOTelHistogram("metricChart", d[0]);
  };

  const getColumns = () => [
    {
      data: "Time",
      title: $_('OTel.Time'),
      width: "15%",
      render: renderTime,
      "className": "dt-nowrap",
    },
    {
      data: "Start",
      title: $_('OTel.StartMetric'),
      width: "15%",
      render: renderTime,
      "className": "dt-nowrap",
    },
    {
      data: "Attributes",
      title: $_('OTel.Attributes'),
      width: "38%",
      render: (s: any) => s.join(" "),
    },
    {
      data: "Count",
      title: $_('OTel.Count'),
      width: "8%",
      render: renderCount,
      "className": "dt-right",
    },
    {
      data: "Sum",
      title: $_('OTel.Sum'),
      width: "8%",
      render: renderFloat3,
      "className": "dt-right",
    },
    {
      data: "Min",
      title: $_('OTel.Min'),
      width: "8%",
      render: renderFloat3,
      "className": "dt-right",
    },
    {
      data: "Max",
      title: $_('OTel.Max'),
      width: "8%",
      render: renderFloat3,
      "className": "dt-right",
    },
  ];

  let selectedCount = 0;
  let table: any = undefined;

  const showTable = async () => {
    selectedCount = 0;
    const el = document.querySelector("#metricTable");
    if (!el) {
      return;
    }
    if (table && DataTable.isDataTable("#metricTable")) {
      table.off("select");
      table.off("deselect");
      table.destroy();
      table = undefined;
    }
    el.innerHTML = "";
    table = new DataTable("#metricTable", {
      destroy: true,
      paging: false,
      searching: false,
      info: false,
      scrollY: "20vh",
      columns: getColumns(),
      data: data,
      order: [[0, "asc"]],
      language: getTableLang(),
      select: {
        style: "single",
      },
    });
    table.on("select", () => {
      if (!table) return;
      selectedCount = table.rows({ selected: true }).count();
      if (selectedCount == 1) {
        showHistogram();
      }
    });
    table.on("deselect", () => {
      if (!table) return;
      selectedCount = table.rows({ selected: true }).count();
      if (selectedCount < 1)  {
        showTimeChart();
      }
    });
  };

  const close = () => {
    show = false;
  };

  const resizeChart = () => {
    if (chart) {
      chart.resize();
    }
  };


  let prevLang = "";
  $: if (show) {
    prevLang = $currentLang;
    onOpen();
  }

  $: if (show && prevLang && prevLang !== $currentLang && data.length > 0) {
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
  class="w-full h-[85vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <div class="flex-1 min-h-0 flex flex-col space-y-3 overflow-hidden">
    <div class="shrink-0 font-medium">{metricName}</div>
    <Select
      items={metricIndexes}
      bind:value={metricIndex}
      onchange={showTimeChart}
      placeholder=""
      class="shrink-0 h-10"
      size="sm"
    />
    <div id="metricChart" class="shrink-0"></div>
    <div class="flex-1 min-h-0 overflow-hidden flex flex-col dt-flex-table">
      <table id="metricTable" class="display compact" style="width:99%"></table>
    </div>
    <div class="shrink-0 flex justify-end items-center space-x-2 pt-2 border-t border-gray-200 dark:border-gray-700">
      <GradientButton
        shadow
        type="button"
        color="teal"
        onclick={close}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_("OTel.Close") || $_("SyslogReport.Close")}
      </GradientButton>
    </div>
  </div>
</Modal>

<style>
  #metricChart {
    min-height: 200px;
    height: 30vh;
    width: 98%;
    margin: 0 auto;
  }
</style>
