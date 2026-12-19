<script lang="ts">
  import {
    Modal,
    GradientButton,
    Tabs,
    TabItem,
    Table,
    TableBody,
    TableBodyCell,
    TableBodyRow,
    TableHead,
    TableHeadCell,
    Spinner,
    Toggle,
    Button,
    Select,
  } from "flowbite-svelte";
  import { tick, createEventDispatcher } from "svelte";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import {
    GetNetwork,
    GetVPanelPorts,
    GetVPanelPowerInfo,
    GetFDBTable,
  } from "../../wailsjs/go/main/App";
  import {
    getTableLang,
    renderBytes,
    renderCount,
    renderSpeed,
    renderTime,
    renderState,
  } from "./common";
  import { showFDBTableGraph } from "./chart/network";
  import { deleteVPanel, initVPanel, setVPanel } from "./vpanel";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import { _ } from "svelte-i18n";
  import { copyText } from "svelte-copy";
  import Help from "./Help.svelte";
  import { GetMapConf, LLMExplainNetworkReport } from "../../wailsjs/go/main/App";
  import ReportAIDialog from "./ReportAIDialog.svelte";

  export let show: boolean = false;
  export let id = "";
  let network: any;

  let hasAI = false;
  let showAIReport = false;
  let activeTab = "overview";

  let physicalPort = true;
  let showVPanelBtn = false;
  let chart: any = undefined;
  let showHelp = false;
  const dispatch = createEventDispatcher();

  let portTable: any = undefined;

  const clear = () => {
    showVPanelBtn = false;
    chart = undefined;
  };

  const showPortTable = (p: any) => {
    portTable = new DataTable("#portTable", {
      destroy: true,
      stateSave: true,
      paging: false,
      searching: false,
      info: false,
      scrollY: "20vh",
      data: p,
      language: getTableLang(),
      order: [[1, "desc"]],
      columns: [
        {
          data: "Index",
          title: "No.",
          width: "5%",
          className: "dt-body-right",
        },
        {
          data: "State",
          title: $_("NodePolling.State"),
          width: "5%",
          render: renderState,
        },
        {
          data: "Name",
          title: $_("NodeReport.Name"),
          width: "15%",
        },
        {
          data: "Type",
          title: $_("NodeReport.Type"),
          width: "5%",
        },
        {
          data: "MAC",
          title: $_("NodeReport.MACAddress"),
          width: "10%",
        },
        {
          data: "Speed",
          title: $_("NodeReport.Speed"),
          width: "8%",
          render: renderSpeed,
          className: "dt-body-right",
        },
        {
          data: "OutPacktes",
          title: $_("NodeReport.OutPacktes"),
          width: "10%",
          render: renderCount,
          className: "dt-body-right",
        },
        {
          data: "OutBytes",
          title: $_("NodeReport.OutBytes"),
          width: "10%",
          render: renderBytes,
          className: "dt-body-right",
        },
        {
          data: "InPacktes",
          title: $_("NodeReport.InPacktes"),
          width: "10%",
          render: renderCount,
          className: "dt-body-right",
        },
        {
          data: "InBytes",
          title: $_("NodeReport.InBytes"),
          width: "10%",
          render: renderBytes,
          className: "dt-body-right",
        },
        {
          data: "LastChanged",
          title: $_('NodeReport.LastChanged'),
          width: "12%",
          render: renderTime,
        },
      ],
    });
  };

  let ports: any;
  let power: any;
  let waitVPanel = false;
  let rotateVPanel = false;
  let vpanelZoom = 1.0;
  let vpanelPortWrap = 16;
  let pVPanel: any = [];

  const safeInit = (selector: string, initFn: () => void) => {
    let retries = 0;
    const checkAndInit = () => {
      if (document.querySelector(selector)) {
        try {
          initFn();
        } catch (e) {
          console.error("Failed to initialize: " + selector, e);
        }
      } else if (retries < 10) {
        retries++;
        setTimeout(checkAndInit, 50);
      }
    };
    checkAndInit();
  };

  const showVPanel = async () => {
    clear();
    showVPanelBtn = true;
    if (!ports) {
      waitVPanel = true;
      ports = await GetVPanelPorts("NET:" + id);
      power = await GetVPanelPowerInfo("NET:" + id);
      waitVPanel = false;
    }
    const portsList = ports || [];
    pVPanel = physicalPort ? portsList.filter((e: any) => e.Type == 6) : portsList;

    safeInit("#vpanel", () => {
      initVPanel("vpanel");
    });

    safeInit("#portTable", () => {
      showPortTable(pVPanel);
    });
  };

  $: setVPanel(pVPanel, power, rotateVPanel, vpanelZoom, vpanelPortWrap);

  let fdbTable: any = undefined;
  let fdbTableTable: any = undefined;
  let waitFDBTable = false;

  const showFDBTable = async () => {
    clear();
    if (!fdbTable) {
      waitFDBTable = true;
      fdbTable = await GetFDBTable(id);
      waitFDBTable = false;
      await tick();
    }
    if (!fdbTable) {
      return;
    }
    fdbTableTable = new DataTable("#fdbTable", {
      data: fdbTable,
      language: getTableLang(),
      order: [[0, "asc"]],
      columns: [
        {
          data: "IfIndex",
          title: "Index",
          width: "5%",
        },
        {
          data: "Port",
          title: $_('NetworkReport.Port'),
          width: "5%",
        },
        {
          data: "VLanID",
          title: "VLAN ID",
          width: "5%",
        },
        {
          data: "Node",
          title: $_('NetworkReport.Node'),
          width: "30%",
        },
        {
          data: "MAC",
          title: "MAC",
          width: "20%",
        },
        {
          data: "Vendor",
          title: $_('NetworkReport.Vendor'),
          width: "35%",
        },
      ],
    });
    showFDBTableChart();
  };

  const showFDBTableChart = async () => {
    await tick();
    chart = showFDBTableGraph("fdbTableChart", fdbTable);
  };
    
  const close = () => {
    deleteVPanel();
    show = false;
  };

  const onOpen = async () => {
    network = undefined;
    ports = undefined;
    power = undefined;
    fdbTable = undefined;
    try {
      const conf = await GetMapConf();
      hasAI = !!(conf && conf.LLMProvider && conf.LLMProvider !== "none");
    } catch (e) {
      hasAI = false;
    }
    network = await GetNetwork(id);
  };

  const resizeChart = () => {
    if (chart) {
      chart.resize();
    }
  };

  let copied = false;


  let prevShow = false;
  $: {
    if (show && !prevShow) {
      onOpen();
    } else if (!show && prevShow) {
      deleteVPanel();
      dispatch('close');
    }
    prevShow = show;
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
  {#if !network}
    <div class="flex-1 min-h-0 flex items-center justify-center"><Spinner size="16" /></div>
  {:else}
    <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
      <Tabs
        style="underline"
        class="shrink-0"
        classes={{
          divider: "shrink-0",
          content: "flex-1 min-h-0 overflow-y-auto overflow-x-hidden p-2 pt-3 bg-transparent mt-0",
        }}
      >
        <TabItem onclick={clear}>
          {#snippet titleSlot()}
        <div class="flex items-center gap-2">
            <Icon path={icons.mdiChartPie} size={1} />
            {$_("NodeReport.BasicInfo")}
          </div>
      {/snippet}
          <Table striped={true}>
            <TableHead>
              <TableHeadCell>{$_("NodeReport.Item")}</TableHeadCell>
              <TableHeadCell>{$_("NodeReport.Content")}</TableHeadCell>
            </TableHead>
            <TableBody class="divide-y">
              <TableBodyRow>
                <TableBodyCell>{$_("NodeReport.Name")}</TableBodyCell>
                <TableBodyCell>{network.Name}</TableBodyCell>
              </TableBodyRow>
              <TableBodyRow>
                <TableBodyCell>{$_("NodeReport.IPAddress")}</TableBodyCell>
                <TableBodyCell>
                  {network.IP}
                  <Button
                    color="alternative"
                    type="button"
                    class="ml-2 !p-2"
                    onclick={async () => {
                      copied = true
                      copyText(network.IP)
                      setTimeout(()=> copied = false,2000);
                    }}
                    size="xs"
                  >
                    {#if copied}
                      <Icon path={icons.mdiCheck} size={1} />
                    {:else}
                      <Icon path={icons.mdiContentCopy} size={1} />
                    {/if}
                  </Button>
                </TableBodyCell>
              </TableBodyRow>
              <TableBodyRow>
                <TableBodyCell>{$_('NetworkReport.PortNum')}</TableBodyCell>
                <TableBodyCell>{network.Ports.length}</TableBodyCell>
              </TableBodyRow>
              <TableBodyRow>
                <TableBodyCell>{$_('NetworkReport.Error')}</TableBodyCell>
                <TableBodyCell><span class="text-red-700 dark:text-red-400">{network.Error}</span></TableBodyCell>
              </TableBodyRow>
              <TableBodyRow>
                <TableBodyCell>{$_("NodeReport.Descr")}</TableBodyCell>
                <TableBodyCell>{network.Descr}</TableBodyCell>
              </TableBodyRow>
            </TableBody>
          </Table>
        </TabItem>
        <TabItem onclick={showVPanel}>
          {#snippet titleSlot()}
        <div class="flex items-center gap-2">
            {#if waitVPanel}
              <Spinner color="red" size="6" />
            {:else}
              <Icon path={icons.mdiAppsBox} size={1} />
            {/if}
            {$_("NodeReport.Panel")}
          </div>
      {/snippet}
          <div id="vpanel"></div>
          <div>
            <table
              id="portTable"
              class="display compact mt-5"
              style="width:99%"></table>
          </div>
        </TabItem>
        <TabItem onclick={showFDBTable} >
          {#snippet titleSlot()}
        <div class="flex items-center gap-2">
            {#if waitFDBTable}
              <Spinner color="red" size="6" />
            {:else}
              <Icon path={icons.mdiInformation} size={1} />
            {/if}
            <span>{$_('NetworkReport.FDBTable')}</span>
          </div>
      {/snippet}
          {#if fdbTable}
            <div class="grid grid-cols-2 gap-1">
              <div id="fdbTableChart"></div>
              <div>
                <table
                  id="fdbTable"
                  class="display compact"
                  style="width:100%"></table>
              </div>
            </div>
          {:else if !waitFDBTable}
            <div>{$_('NetworkReport.FDBTableNotSupported')}</div>
          {/if}
        </TabItem>
      </Tabs>
      <div class="shrink-0 flex flex-wrap justify-end items-center gap-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700 min-h-[42px]">
        {#if showVPanelBtn}
          <Toggle bind:checked={physicalPort} onchange={showVPanel}>
            {$_("NodeReport.PhysicalPort")}
          </Toggle>
          <Select
            size="sm"
            placeholder=""
            class="w-20"
            classes={{ select: "!py-1 !px-2 text-xs h-8" }}
            items={[
              { value: 16, name: "16" },
              { value: 24, name: "24" },
              { value: 32, name: "32" },
              { value: 48, name: "48" },
              { value: 64, name: "64" },
            ]}
            bind:value={vpanelPortWrap}
          />
          <div class="flex items-center gap-1">
            <Icon path={icons.mdiMagnifyMinus} size={0.8} />
            <input
              type="range"
              bind:value={vpanelZoom}
              min="0.1"
              max="5"
              step="0.1"
              class="w-24 h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer dark:bg-gray-700"
            />
            <Icon path={icons.mdiMagnifyPlus} size={0.8} />
          </div>
          <Toggle bind:checked={rotateVPanel}>
            {$_("NodeReport.RotateVPanel")}
          </Toggle>
        {/if}
        <GradientButton
          shadow
          type="button"
          size="xs"
          color="lime"
          class="ml-2"
          onclick={() => {
            showHelp = true;
          }}
        >
          <Icon path={icons.mdiHelp} size={1} />
          <span>
            {$_("Line.Help")}
          </span>
        </GradientButton>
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
          {$_("NodeReport.Close")}
        </GradientButton>
      </div>
    </div>
  {/if}
</Modal>

<Help bind:show={showHelp} page="network_report" />

<ReportAIDialog
  bind:show={showAIReport}
  title={$_("ReportAI.Title")}
  exportFilename={`network_${id}_ai_explanation`}
  analyzeFunc={() => LLMExplainNetworkReport(id)}
/>

<style>
  #vpanel {
    width: 98%;
    min-height: 400px;
    height: 40vh;
    overflow: hidden;
    margin: 0 auto;
  }

  #fdbTableChart {
    min-width: 350px;
    min-height: 350px;
    margin: 0 auto;
    width: 100%;
    height: 48vh;
  }
</style>
