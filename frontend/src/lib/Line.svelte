<script lang="ts">
  import {
    Select,
    Modal,
    Label,
    Input,
    GradientButton,
    Spinner,
  } from "flowbite-svelte";
  import {
    GetNode,
    GetLine,
    GetLineByID,
    UpdateLine,
    DeleteLine,
    GetPollings,
    GetNetwork,
  } from "../../wailsjs/go/main/App";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { _ } from "svelte-i18n";
  import Help from "./Help.svelte";
  import { createEventDispatcher } from "svelte";

  export let show: boolean = false;
  export let id: string = "";
  export let nodeID1: string = "";
  export let nodeID2: string = "";
  let node1: any = undefined;
  let node2: any = undefined;
  let line: any = undefined;
  let net1: boolean = false;
  let net2: boolean = false;
  let wait: boolean = false;
  let isSubmitting: boolean = false;
  let confirmDisconnect: boolean = false;
  let saveError: string = "";
  let savedPollingId: string = "";

  const dispatch = createEventDispatcher();

  let showHelp = false;

  let pollingList: any[] = [];
  let pollingList1: any[] = [];
  let pollingList2: any[] = [];

  const polingSortFunc = (a: any, b: any) => {
    if (a.name < b.name) {
      return -1;
    }
    if (a.name > b.name) {
      return 1;
    }
    return 0;
  };
  const onOpen = async () => {
    wait = true;
    isSubmitting = false;
    confirmDisconnect = false;
    saveError = "";
    const nextPollingList: any[] = [];
    const nextPollingList1: any[] = [];
    const nextPollingList2: any[] = [];
    if (id != "") {
      line = await GetLineByID(id);
    } else {
      line = await GetLine(nodeID1, nodeID2);
    }
    if (!line) {
      line = {
        ID: "",
        NodeID1: nodeID1,
        NodeID2: nodeID2,
        PollingID1: "",
        PollingID2: "",
        PollingID: "",
        Info: "",
        Width: 2,
        Port: "",
      };
    }
    line.PollingID1 = line.PollingID1 || "";
    line.PollingID2 = line.PollingID2 || "";
    line.PollingID = line.PollingID || "";
    savedPollingId = line.PollingID;
    nodeID1 = line.NodeID1 || "";
    nodeID2 = line.NodeID2 || "";
    net1 = nodeID1.startsWith("NET:");
    net2 = nodeID2.startsWith("NET:");
    if (net1) {
      node1 = await GetNetwork(nodeID1);
      for (let p of node1?.Ports || []) {
        nextPollingList1.push({
          name: p.Name,
          value: p.ID,
        });
      }
    } else {
      node1 = await GetNode(nodeID1);
      const n1Label = node1?.Name || nodeID1;
      const pollings = (await GetPollings(nodeID1)) || [];
      for (let p of pollings) {
        nextPollingList1.push({
          name: `${p.Name} (${p.Type})`,
          value: p.ID,
        });
        nextPollingList.push({
          name: `[${n1Label}] ${p.Name} (${p.Type})`,
          value: p.ID,
        });
      }
    }
    if (net2) {
      node2 = await GetNetwork(nodeID2);
      for (let p of node2?.Ports || []) {
        nextPollingList2.push({
          name: p.Name,
          value: p.ID,
        });
      }
    } else {
      node2 = await GetNode(nodeID2);
      const n2Label = node2?.Name || nodeID2;
      const pollings = (await GetPollings(nodeID2)) || [];
      for (let p of pollings) {
        nextPollingList2.push({
          name: `${p.Name} (${p.Type})`,
          value: p.ID,
        });
        if (nodeID2 !== nodeID1) {
          nextPollingList.push({
            name: `[${n2Label}] ${p.Name} (${p.Type})`,
            value: p.ID,
          });
        }
      }
    }
    nextPollingList.sort(polingSortFunc);
    nextPollingList1.sort(polingSortFunc);
    nextPollingList2.sort(polingSortFunc);
    const unspecifiedOpt = {
      name: $_("Line.Unspecified") || "指定なし",
      value: "",
    };
    pollingList = [unspecifiedOpt, ...nextPollingList];
    pollingList1 = [unspecifiedOpt, ...nextPollingList1];
    pollingList2 = [unspecifiedOpt, ...nextPollingList2];
    wait = false;
  };

  const close = () => {
    confirmDisconnect = false;
    show = false;
  };

  const connect = async () => {
    if (isSubmitting || !line) {
      return;
    }
    isSubmitting = true;
    saveError = "";
    try {
      const w = Math.max(1, Math.min(5, Number(line.Width) || 2));
      line.Width = w;
      const r = await UpdateLine(line);
      if (r) {
        close();
      } else {
        saveError = $_("Line.SaveError") || "ラインの保存に失敗しました";
      }
    } catch (e: any) {
      saveError = `${$_("Line.SaveError") || "ラインの保存に失敗しました"}: ${e?.message || e}`;
    } finally {
      isSubmitting = false;
    }
  };

  const disconnect = async () => {
    if (isSubmitting || !line?.ID) {
      return;
    }
    isSubmitting = true;
    saveError = "";
    try {
      const r = await DeleteLine(line.ID);
      if (r) {
        close();
      } else {
        saveError = $_("Line.DisconnectError") || "ラインの切断に失敗しました";
      }
    } catch (e: any) {
      saveError = `${$_("Line.DisconnectError") || "ラインの切断に失敗しました"}: ${e?.message || e}`;
    } finally {
      isSubmitting = false;
    }
  };

  $: previewText = (() => {
    if (!line) return "";
    const pInfo =
      line.PollingID && line.PollingID === savedPollingId
        ? line.PollingInfo || ""
        : "";
    const memo = line.Info || "";
    if (pInfo && memo && memo !== pInfo) {
      return `${pInfo} (${memo})`;
    }
    return pInfo || memo;
  })();

  let prevShow = false;
  $: {
    if (show && !prevShow) {
      onOpen();
    } else if (!show && prevShow) {
      confirmDisconnect = false;
      dispatch("close", {});
    }
    prevShow = show;
  }
</script>

<Modal
  bind:open={show}
  size="lg"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[66vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  {#if wait}
    <div class="flex-1 min-h-0 flex items-center justify-center"><Spinner size="16" /></div>
  {:else}
    <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
      <h3 class="shrink-0 mb-3 font-medium text-gray-900 dark:text-white">
        {$_("Line.EditLine")}
      </h3>
      <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 space-y-4">
      {#if saveError}
        <div class="rounded-lg border border-rose-300 dark:border-rose-800 bg-rose-50 dark:bg-rose-950/40 px-3 py-2 text-xs text-rose-700 dark:text-rose-300">
          {saveError}
        </div>
      {/if}
      <div class="grid gap-4 mb-4 md:grid-cols-2">
        <Label class="space-y-2 text-xs">
          <span>{$_("Line.Node1")}</span>
          <Input class="h-9 text-xs" value={node1?.Name || nodeID1} readonly size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Line.Node2")}</span>
          <Input class="h-9 text-xs" value={node2?.Name || nodeID2} readonly size="sm" />
        </Label>
      </div>
      <div class="grid gap-4 mb-4 md:grid-cols-2">
        <Label class="space-y-2 text-xs">
          <span> {$_("Line.Polling1")} </span>
          <Select
            items={pollingList1}
            bind:value={line.PollingID1}
            placeholder={$_("Line.Node1Polling")}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span> {$_("Line.Polling2")} </span>
          <Select
            items={pollingList2}
            bind:value={line.PollingID2}
            placeholder={$_("Line.Node2Polling")}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
      </div>
      {#if !net1 || !net2 }
        <div class="grid gap-4 grid-cols-2">
          <Label class="space-y-2 text-xs">
            <span> {$_("Line.InfoPolling")} </span>
            <Select
              items={pollingList}
              bind:value={line.PollingID}
              placeholder={$_("Line.InfoPolling")}
              classes={{ select: "h-9 py-1 text-xs" }}
            />
          </Label>
          <Label class="space-y-2 text-xs">
            <span>{$_("Line.Info")}</span>
            <Input class="h-9 text-xs" bind:value={line.Info} size="sm" />
          </Label>
        </div>
      {/if}
      <div class="grid gap-4 md:grid-cols-2 items-end">
        <Label class="space-y-2 text-xs">
          <span>{$_("Line.LineWidth")}</span>
          <Input
            class="h-9 w-24 text-right text-xs"
            bind:value={line.Width}
            type="number"
            min="1"
            max="5"
            size="sm"
          />
        </Label>
        {#if !net1 || !net2}
          <Label class="space-y-2 text-xs">
            <span>{$_("Line.Port")}</span>
            <Input class="h-9 text-xs" bind:value={line.Port} size="sm" />
          </Label>
        {/if}
      </div>
      {#if previewText || (line.PollingID && line.PollingID !== savedPollingId)}
        <div class="rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/60 px-3 py-2 text-xs">
          <span class="font-semibold text-slate-600 dark:text-slate-300">
            {$_("Line.PreviewLabel") || "マップ表示プレビュー"}:
          </span>
          {#if previewText}
            <span class="ml-1 font-mono font-semibold text-cyan-700 dark:text-cyan-300">{previewText}</span>
          {/if}
          {#if line.PollingID && line.PollingID !== savedPollingId}
            <span class="ml-1 text-[11px] text-slate-500 dark:text-slate-400">
              ({$_("Line.PreviewPending") || "更新後に計測値が表示されます"})
            </span>
          {/if}
        </div>
      {/if}
      </div>
      <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-3 border-t border-gray-200 dark:border-gray-700">
        {#if line.ID != ""}
          {#if !confirmDisconnect}
            <GradientButton
              shadow
              color="red"
              type="button"
              disabled={isSubmitting}
              onclick={() => {
                confirmDisconnect = true;
              }}
              size="xs"
            >
              <Icon path={icons.mdiLanDisconnect} size={1} />
              {$_("Line.Disconnect")}
            </GradientButton>
          {:else}
            <div class="flex items-center space-x-1.5 rounded-lg border border-rose-300 dark:border-rose-700 bg-rose-50 dark:bg-rose-950/40 px-2.5 py-1">
              <span class="text-xs font-semibold text-rose-700 dark:text-rose-300">
                {$_("Line.DisconnectConfirmShort") || "切断しますか?"}
              </span>
              <GradientButton
                shadow
                color="red"
                type="button"
                disabled={isSubmitting}
                onclick={disconnect}
                size="xs"
              >
                <Icon path={icons.mdiLanDisconnect} size={1} />
                {$_("Line.Disconnect")}
              </GradientButton>
              <GradientButton
                shadow
                color="teal"
                type="button"
                disabled={isSubmitting}
                onclick={() => {
                  confirmDisconnect = false;
                }}
                size="xs"
              >
                {$_("Line.Cancel")}
              </GradientButton>
            </div>
          {/if}
          <GradientButton
            shadow
            color="blue"
            type="button"
            disabled={isSubmitting}
            onclick={connect}
            size="xs"
          >
            <Icon path={icons.mdiContentSave} size={1} />
            {$_("Line.Update")}
          </GradientButton>
        {:else}
          <GradientButton
            color="blue"
            type="button"
            disabled={isSubmitting}
            onclick={connect}
            size="xs"
          >
            <Icon path={icons.mdiLanConnect} size={1} />
            {$_("Line.Connect")}
          </GradientButton>
        {/if}
        <GradientButton
          shadow
          type="button"
          size="xs"
          color="lime"
          class="ml-2"
          disabled={isSubmitting}
          onclick={() => {
            showHelp = true;
          }}
        >
          <Icon path={icons.mdiHelp} size={1} />
          <span>
            {$_("Line.Help")}
          </span>
        </GradientButton>
        <GradientButton
          shadow
          color="teal"
          type="button"
          disabled={isSubmitting}
          onclick={close}
          size="xs"
        >
          <Icon path={icons.mdiCancel} size={1} />
          {$_("Line.Cancel")}
        </GradientButton>
      </div>
    </form>
  {/if}
</Modal>

<Help bind:show={showHelp} page="line" />
