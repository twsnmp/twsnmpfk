<script lang="ts">
  import {
    Select,
    Modal,
    Label,
    Input,
    GradientButton,
    Spinner,
  } from "flowbite-svelte";
  import { createEventDispatcher, tick } from "svelte";
  import {
    GetPolling,
    UpdatePolling,
    GetAutoPollings,
    GetNodes,
  } from "../../wailsjs/go/main/App";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { levelList, typeList, logModeList, getTableLang } from "./common";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import { _ } from "svelte-i18n";
  import Help from "./Help.svelte";
  import CodeJar from "./CodeJar.svelte";
  import Prism from "prismjs";
  import "prismjs/components/prism-regex";
  import {
    hasPredefinedModes,
    getModeList,
    getPollingGuide,
  } from "./pollingModes";

  Prism.languages.grok = {
    number: /%\{.+?\}/,
    string: /\.\+/,
    regex: /\\s\+/,
  };

  Prism.languages.twaction = {
    regex: /[0-9a-fA-F]{2}:[0-9a-fA-F]{2}:[0-9a-fA-F]{2}:[0-9a-fA-F]{2}:[0-9a-fA-F]{2}:[0-9a-fA-F]{2}/,
    keyword: /(wol|mail|webhook|wait|cmd)/,
    number: /-?\b\d+(?:\.\d+)?(?:e[+-]?\d+)?\b/i,
    string: /\b(?:false|true|up|down)\b/,
    url: /https?:\/\/(www\.)?[-a-zA-Z0-9@:%._\+~#=]{2,256}\.[a-z]{2,6}\b([-a-zA-Z0-9@:%_\+.~#?&//=]*)/,
  };

  const highlight = (code: string, syntax: string | undefined) => {
    if (!syntax) {
      return "";
    }
    return Prism.highlight(code, Prism.languages[syntax], syntax);
  };

  export let show: boolean = false;
  export let nodeID: string = "";
  export let pollingID: string = "";
  export let pollingTmpID: number = 0;
  export let pollingTmp: any = undefined;

  let polling: any = undefined;
  let list: any = [];
  let showList: boolean = false;
  let showHelp = false;

  const nodeList: any = [];
  const dispatch = createEventDispatcher();

  let lastType = "";
  const onOpen = async () => {
    lastType = "";
    const nodes = await GetNodes();
    nodeList.length = 0;
    for (const k in nodes) {
      nodeList.push({
        name: nodes[k].Name,
        value: k,
      });
    }
    if (pollingID) {
      polling = await GetPolling(pollingID);
    } else if (pollingTmp) {
      polling = pollingTmp;
      if (nodeID && !polling.NodeID) {
        polling.NodeID = nodeID;
      }
    } else if (pollingTmpID) {
      list = await GetAutoPollings(nodeID, pollingTmpID);
      if (!list) {
        close();
        return;
      }
      if (list.length == 1) {
        polling = list[0];
        if (nodeID && !polling.NodeID) {
          polling.NodeID = nodeID;
        }
      } else {
        showPollingList();
        showList = true;
      }
    } else {
      close();
      return;
    }
  };

  let pollingTable: any = undefined;
  let selectedCount = 0;

  const showPollingList = async () => {
    await tick();
    if (pollingTable && DataTable.isDataTable("#pollingTable")) {
      pollingTable.off("select");
      pollingTable.off("deselect");
      pollingTable.destroy();
      pollingTable = undefined;
    }
    selectedCount = 0;
    pollingTable = new DataTable("#pollingTable", {
      destroy: true,
      stateSave: true,
      data: list,
      language: getTableLang(),
      order: [[0, "desc"]],
      select: {
        style: "single",
      },
      columns: [
        {
          data: "Name",
          title: $_("Polling.Name"),
          width: "35%",
        },
        {
          data: "Type",
          title: $_("Polling.Type"),
          width: "10%",
        },
        {
          data: "Mode",
          title: $_("Polling.Mode"),
          width: "10%",
        },
        {
          data: "Params",
          title: $_("Polling.Params"),
          width: "10%",
        },
        {
          data: "Filter",
          title: $_("Polling.Filter"),
          width: "10%",
        },
      ],
    });
    pollingTable.on("select", () => {
      if (!pollingTable) return;
      selectedCount = pollingTable.rows({ selected: true }).count();
    });
    pollingTable.on("deselect", () => {
      if (!pollingTable) return;
      selectedCount = pollingTable.rows({ selected: true }).count();
    });
    selectedCount = pollingTable.rows({ selected: true }).count();
  };

  const select = () => {
    const p = pollingTable.rows({ selected: true }).data();
    if (!p || p.length != 1) {
      return;
    }
    polling = p[0];
    if (nodeID && !polling.NodeID) {
      polling.NodeID = nodeID;
    }
    selectedCount = 0;
    showList = false;
  };

  const close = () => {
    showList = false;
    show = false;
    dispatch("close", {});
  };

  let paramsColor: any = undefined;
  let filterColor: any = undefined;
  let nodeColor: any = undefined;
  const save = async () => {
    filterColor = undefined;
    paramsColor = undefined;
    nodeColor = undefined;
    if (polling) {
      if (!polling.NodeID) {
        nodeColor = "red";
        return;
      }
      if (polling.Filter.startsWith("TODO:")) {
        filterColor = "red";
        return;
      }
      if (polling.Params.startsWith("TODO:")) {
        paramsColor = "red";
        return;
      }
      polling.Extractor.replaceAll("\n", "");
      polling.Timeout *= 1;
      polling.Retry *= 1;
      polling.PollInt *= 1;
      polling.FailTolerance = Number(polling.FailTolerance || 0);
      polling.RepairTolerance = Number(polling.RepairTolerance || 0);
      const r = await UpdatePolling(polling);
      if (r) {
        close();
      }
    }
  };
  
  const aiModeList = [
    { name: $_('Polling.Default'), value: "default" },
    { name: "Isolation Forest", value: "iforest" },
    { name: "Z-Score", value: "zscore" },
    { name: "Local Outlier Factor", value: "lof" },
    { name: "k-NN", value: "knn" },
    { name: "Mahalanobis", value: "mahalanobis" },
    { name: "Hotelling's Theory", value: "hotelling" },
    { name: "Auto Encoder", value: "autoencoder" },
    { name: "LSTM", value: "lstm" },
  ];

  $: currentModes = polling ? getModeList(polling.Type, polling.Mode, $_) : [];
  $: hasModes = polling ? hasPredefinedModes(polling.Type) : false;
  $: guide = polling ? getPollingGuide(polling.Type, polling.Mode, $_) : { placeholder: "", help: "" };
  $: if (polling && polling.Type !== lastType) {
    if (lastType !== "") {
      const modes = getModeList(polling.Type, "", $_);
      if (modes.length > 0) {
        if (!modes.some((m) => m.value === polling.Mode)) {
          polling.Mode = modes[0].value;
        }
      } else {
        polling.Mode = "";
      }
    }
    lastType = polling.Type;
  }

  $: if (show) {
    onOpen();
  }
</script>

<Modal
  bind:open={show}
  size="lg"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[84vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  {#if !polling}
    <div class="flex-1 min-h-0 flex items-center justify-center"><Spinner size="16" /></div>
  {:else}
    <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
      <h3 class="shrink-0 mb-3 font-medium text-gray-900 dark:text-white">
        {$_("Polling.EditPolling")}
      </h3>
      <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 space-y-4">
      <div class="grid gap-4 mb-4 grid-cols-2">
        {#if !nodeID}
          <Label class="space-y-2 text-xs" color={nodeColor}>
            <span> {$_("Polling.Node")} </span>
            <Select
              items={nodeList}
              bind:value={polling.NodeID}
              placeholder={$_("Polling.SelectNode")}
              classes={{ select: "h-9 py-1 text-xs" }}
            />
          </Label>
        {/if}
        <Label class="space-y-2 text-xs">
          <span>{$_("Polling.Name")}</span>
          <Input class="h-9 text-xs" bind:value={polling.Name} required size="sm" />
        </Label>
      </div>
      <div class="grid gap-4 mb-4 grid-cols-4">
        <Label class="space-y-2 text-xs">
          <span> {$_("Polling.Level")} </span>
          <Select
            items={levelList}
            bind:value={polling.Level}
            placeholder={$_("Polling.SelectLevel")}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span> {$_("Polling.Type")} </span>
          <Select
            items={typeList}
            bind:value={polling.Type}
            placeholder={$_("Polling.SelectPollingType")}
            classes={{ select: "h-9 py-1 text-xs" }}
            disabled={pollingID != ""}
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Polling.Mode")}</span>
          {#if hasModes}
            <Select
              items={currentModes}
              bind:value={polling.Mode}
              placeholder={$_("Polling.SelectMode")}
              classes={{ select: "h-9 py-1 text-xs" }}
            />
          {:else}
            <Input
              class="h-9 text-xs"
              bind:value={polling.Mode}
              placeholder={$_("Polling.NoModeRequired")}
              size="sm"
            />
          {/if}
        </Label>
        <Label class="space-y-2 text-xs">
          <span> {$_("Polling.LogMode")} </span>
          <Select
            items={logModeList}
            bind:value={polling.LogMode}
            placeholder={$_("Polling.SelectLogMode")}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
      </div>
      <div class="grid gap-4 mb-4 grid-cols-3">
          <Label class="space-y-2 text-xs">
          <span>{$_('Polling.MqttURL')}</span>
          <Input
            class="h-9 text-xs"
            bind:value={polling.MqttURL}
            placeholder="tcp://localhost:1883"
            size="sm"
          />
        </Label>
          <Label class="space-y-2 text-xs">
          <span>{$_('Polling.MqttTopic')}</span>
          <Input
            class="h-9 text-xs"
            bind:value={polling.MqttTopic}
            placeholder="twsnmpfk/polling"
            size="sm"
          />
        </Label>
          <Label class="space-y-2 text-xs">
          <span>{$_('Polling.MqttCols')}</span>
          <Input
            class="h-9 text-xs"
            bind:value={polling.MqttCols}
            size="sm"
          />
        </Label>
      </div>
      {#if polling.LogMode == 3}
      <div class="grid gap-4 mb-4 grid-cols-2">
        <Label class="space-y-2 text-xs">
          <span>{$_('Polling.AIMode')}</span>
          <Select
            items={aiModeList}
            bind:value={polling.AIMode}
            placeholder={$_('Polling.SelectAIMode')}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>

        <Label class="space-y-2 text-xs">
          <span>{$_('Polling.VectorCols')}</span>
          <Input
            class="h-9 text-xs"
            bind:value={polling.VectorCols}
            placeholder={$_('Polling.VectorColsHelp')}
            size="sm"
          />
        </Label>
      </div>
      {/if}
      <div class="grid gap-4 mb-4 grid-cols-2">
        <Label class="space-y-2 text-xs">
          <span>{$_("Polling.Params")}</span>
          <Input
            class="h-9 text-xs"
            bind:value={polling.Params}
            placeholder={guide.placeholder || $_("Polling.Params")}
            color={paramsColor}
            size="sm"
          />
          {#if guide.help}
            <p class="text-[11px] text-gray-500 dark:text-gray-400 mt-1 leading-normal font-normal">
              {guide.help}
            </p>
          {/if}
        </Label>
        <Label class="space-y-2 text-xs" color={filterColor}>
          <span>{$_("Polling.Filter")}</span>
          <CodeJar syntax="regex" {highlight} class="h-9 text-xs" singleLine bind:value={polling.Filter}/>
          {#if guide.filterHelp}
            <p class="text-[11px] text-gray-500 dark:text-gray-400 mt-1 leading-normal font-normal">
              {guide.filterHelp}
            </p>
          {/if}
        </Label>
      </div>
      <div class="grid gap-4 mb-4 grid-cols-2">
        <Label class="space-y-2 text-xs">
          <span>{$_("Polling.GrokPat")}</span>
          <CodeJar syntax="grok" {highlight} class="h-9 text-xs" singleLine bind:value={polling.Extractor}/>
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Polling.Script")}</span>
          <CodeJar syntax="javascript" {highlight} catchTab={true} resize="vertical" bind:value={polling.Script}/>
          {#if guide.scriptHelp}
            <p class="text-[11px] text-gray-500 dark:text-gray-400 mt-1 leading-normal font-normal">
              {guide.scriptHelp}
            </p>
          {/if}
        </Label>
      </div>
      <div class="grid gap-4 grid-cols-3">
        <Label class="space-y-2 text-xs">
          <span>{$_("Polling.IntSec")}</span>
          <Input
            class="h-9 w-24 text-right text-xs"
            type="number"
            min="5"
            max="86400"
            bind:value={polling.PollInt}
            size="sm"
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Polling.TimeoutSec")}</span>
          <Input
            class="h-9 w-24 text-right text-xs"
            type="number"
            min="0"
            max="3600"
            bind:value={polling.Timeout}
            size="sm"
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Polling.Retry")}</span>
          <Input
            class="h-9 w-24 text-right text-xs"
            type="number"
            min="0"
            max="50"
            bind:value={polling.Retry}
            size="sm"
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Polling.FailTolerance") || "障害許容(秒)"}</span>
          <Input
            class="h-9 w-24 text-right text-xs"
            type="number"
            min="0"
            max="86400"
            bind:value={polling.FailTolerance}
            size="sm"
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Polling.RepairTolerance") || "復旧許容(秒)"}</span>
          <Input
            class="h-9 w-24 text-right text-xs"
            type="number"
            min="0"
            max="86400"
            bind:value={polling.RepairTolerance}
            size="sm"
          />
        </Label>
      </div>
      <Label class="space-y-2 text-xs">
        <span>{$_('Polling.FailAction')}</span>
        <CodeJar syntax="twaction" {highlight} catchTab={true} resize="vertical" bind:value={polling.FailAction}/>
      </Label>
      <Label class="space-y-2 text-xs">
        <span>{$_('Polling.RepairAction')}</span>
        <CodeJar syntax="twaction" {highlight} catchTab={true} resize="vertical" bind:value={polling.RepairAction}/>
      </Label>
      </div>
      <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-3 border-t border-gray-200 dark:border-gray-700">
        <GradientButton
          shadow
          color="blue"
          type="button"
          onclick={save}
          size="xs"
        >
          <Icon path={icons.mdiContentSave} size={1} />
          {$_("Polling.Save")}
        </GradientButton>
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
            {$_("Polling.Help")}
          </span>
        </GradientButton>
        <GradientButton
          shadow
          type="button"
          color="teal"
          onclick={close}
          size="xs"
        >
          <Icon path={icons.mdiCancel} size={1} />
          {$_("Polling.Cancel")}
        </GradientButton>
      </div>
    </form>
  {/if}
</Modal>

<Modal
  bind:open={showList}
  size="xl"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[80vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
    <div class="flex-1 min-h-0 overflow-auto px-2 py-1">
      <div>
        <table id="pollingTable" class="display compact mt-2" style="width:99%"></table>
      </div>
    </div>
    <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
      {#if selectedCount == 1}
        <GradientButton
          shadow
          type="button"
          color="blue"
          onclick={select}
          size="xs"
        >
          <Icon path={icons.mdiCheck} size={1} />
          {$_("Polling.Select")}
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
        {$_("Polling.Cancel")}
      </GradientButton>
    </div>
  </div>
</Modal>

<Help bind:show={showHelp} page="editpolling" />
