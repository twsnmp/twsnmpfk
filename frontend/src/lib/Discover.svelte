<script lang="ts">
  import {
    Progressbar,
    Modal,
    Label,
    Input,
    Checkbox,
    Select,
    GradientButton,
    Spinner,
  } from "flowbite-svelte";
  import { createEventDispatcher } from "svelte";
  import {
    GetDiscoverAddressRange,
    GetDiscoverConf,
    GetDiscoverStats,
    GetMapConf,
    StartDiscover,
    StopDiscover,
  } from "../../wailsjs/go/main/App";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { _ } from "svelte-i18n";
  import Help from "./Help.svelte";
  import { snmpModeList } from "./common";

  export let show: boolean = false;
  export let posX = 0;
  export let posY = 0;

  let stats: any = undefined;
  let conf: any = undefined;
  let mapConf: any = undefined;
  let showStats = false;
  let showStop = true;
  let showHelp = false;
  let timer: any = undefined;
  const dispatch = createEventDispatcher();

  let newSnmp = {
    SnmpMode: "v2c",
    Community: "public",
    SnmpUser: "",
    SnmpPassword: "",
  };

  const getPhaseLabel = (phase: string): string => {
    switch (phase) {
      case "probing":
        return $_("Discover.PhaseProbing");
      case "scanning":
        return $_("Discover.PhaseScanning");
      case "waiting":
        return $_("Discover.PhaseWaiting");
      case "connecting":
        return $_("Discover.PhaseConnecting");
      case "layouting":
        return $_("Discover.PhaseLayouting");
      case "done":
        return $_("Discover.PhaseDone");
      default:
        return "";
    }
  };

  const formatPercent = (num: number, denom: number): string => {
    if (!denom || denom <= 0) return "0";
    return Math.min(100, (100 * num) / denom).toFixed(2);
  };

  const updateDiscover = async () => {
    if (timer) {
      clearTimeout(timer);
      timer = undefined;
    }
    stats = await GetDiscoverStats();
    if (!stats.Running) {
      showStop = false;
      return false;
    }
    timer = setTimeout(() => {
      updateDiscover();
    }, 500);
    return true;
  };

  const onOpen = async () => {
    mapConf = await GetMapConf();
    conf = await GetDiscoverConf();
    if (!conf.SnmpConfigs) {
      conf.SnmpConfigs = [];
    }
    if (!conf.Mode) {
      conf.Mode = "range";
    }
    conf.SeedIPs = conf.SeedIPs || "";
    conf.AllowedCIDRs = conf.AllowedCIDRs || "";
    if (!conf.MaxDepth) {
      conf.MaxDepth = 3;
    }
    if (!conf.MaxNodes) {
      conf.MaxNodes = 500;
    }
    conf.UseActiveProbe = Boolean(conf.UseActiveProbe);
    conf.X = posX;
    conf.Y = posY;
    if (await updateDiscover()) {
      showStats = true;
      showStop = true;
    } else {
      showStats = false;
    }
  };

  const close = () => {
    show = false;
  };

  const addSnmpConfig = () => {
    if (!newSnmp.SnmpMode) return;
    if (newSnmp.SnmpMode === "v1" || newSnmp.SnmpMode === "v2c") {
      if (!newSnmp.Community) return;
    } else {
      if (!newSnmp.SnmpUser) return;
    }
    if (!conf.SnmpConfigs) {
      conf.SnmpConfigs = [];
    }
    conf.SnmpConfigs = [
      ...conf.SnmpConfigs,
      {
        SnmpMode: newSnmp.SnmpMode,
        Community: newSnmp.Community,
        SnmpUser: newSnmp.SnmpUser,
        SnmpPassword: newSnmp.SnmpPassword,
      },
    ];
    newSnmp = {
      SnmpMode: "v2c",
      Community: "public",
      SnmpUser: "",
      SnmpPassword: "",
    };
  };

  const removeSnmpConfig = (index: number) => {
    if (!conf.SnmpConfigs) return;
    conf.SnmpConfigs = conf.SnmpConfigs.filter((_: any, i: number) => i !== index);
  };

  const moveSnmpConfig = (index: number, direction: number) => {
    if (!conf.SnmpConfigs) return;
    const targetIndex = index + direction;
    if (targetIndex < 0 || targetIndex >= conf.SnmpConfigs.length) return;
    const list = [...conf.SnmpConfigs];
    const temp = list[index];
    list[index] = list[targetIndex];
    list[targetIndex] = temp;
    conf.SnmpConfigs = list;
  };

  let allowedCIDRError = "";

  const isValidCIDR = (cidr: string): boolean => {
    const m = cidr.match(/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\/(\d{1,2})$/);
    if (!m) {
      // Allow IPv6 CIDR (basic check)
      if (cidr.includes(":") && cidr.includes("/")) {
        const parts = cidr.split("/");
        if (parts.length !== 2) return false;
        const prefix = Number(parts[1]);
        return Number.isInteger(prefix) && prefix >= 0 && prefix <= 128 && parts[0].length > 0;
      }
      return false;
    }
    for (let i = 1; i <= 4; i++) {
      const oct = Number(m[i]);
      if (oct < 0 || oct > 255) return false;
    }
    const prefix = Number(m[5]);
    return prefix >= 0 && prefix <= 32;
  };

  const validateAllowedCIDRs = (raw: string): string => {
    const trimmed = (raw || "").trim();
    if (!trimmed) return "";
    const invalid: string[] = [];
    for (const part of trimmed.split(",")) {
      const tok = part.trim();
      if (!tok) continue;
      if (!isValidCIDR(tok)) {
        invalid.push(tok);
      }
    }
    return invalid.length > 0 ? invalid.join(", ") : "";
  };

  const start = async () => {
    conf.Retry *= 1;
    conf.Timeout *= 1;
    conf.AutoLine = Number(conf.AutoLine) || 0;
    conf.AutoLayout = Number(conf.AutoLayout) || 0;
    conf.MaxDepth = Number(conf.MaxDepth) || 3;
    conf.MaxNodes = Number(conf.MaxNodes) || 500;
    if (conf.Mode === "seed") {
      const invalid = validateAllowedCIDRs(conf.AllowedCIDRs);
      if (invalid) {
        allowedCIDRError = invalid;
        return;
      }
      allowedCIDRError = "";
    }
    if (!conf.SnmpConfigs) {
      conf.SnmpConfigs = [];
    }
    const r = await StartDiscover(conf);
    if (r) {
      showStop = true;
      await updateDiscover();
      showStats = true;
    }
  };

  const stop = async () => {
    showStop = false;
    await StopDiscover();
    await updateDiscover();
  };

  let ipRanges: any = [];
  let selIPRange = 0;
  const getIPRange = async () => {
    if (ipRanges.length < 1) {
      ipRanges = await GetDiscoverAddressRange();
    }
    if (ipRanges.length < 2) {
      return;
    }
    conf.StartIP = ipRanges[selIPRange];
    conf.EndIP = ipRanges[selIPRange + 1];
    selIPRange += 2;
    if (selIPRange > ipRanges.length / 2) {
      selIPRange = 0;
    }
  };

  let prevShow = false;
  $: {
    if (show && !prevShow) {
      onOpen();
    } else if (!show && prevShow) {
      showStats = false;
      if (timer) {
        clearTimeout(timer);
        timer = undefined;
      }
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
  class="w-full h-[78vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  {#if showStats}
    {#if stats}
      <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
        <div class="shrink-0 mb-3 flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center space-x-2">
            <h3 class="font-medium text-gray-900 dark:text-white">
              {$_("Discover.Stats")} - {Math.max(0, stats.Now - stats.StartTime)}Sec
            </h3>
            {#if stats.Phase}
              <span
                class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-xs font-medium {stats.Phase === 'done'
                  ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300'
                  : stats.Phase === 'connecting' || stats.Phase === 'layouting'
                    ? 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300'
                    : 'bg-blue-100 text-blue-800 dark:bg-blue-900/40 dark:text-blue-300'}"
              >
                {#if stats.Running}
                  <Spinner size="3" />
                {/if}
                {getPhaseLabel(stats.Phase)}
              </span>
            {/if}
          </div>
          {#if stats.Mode === "seed"}
            <div class="flex items-center space-x-2 text-xs text-gray-500 dark:text-gray-400">
              <span>{$_("Discover.Hop")}: {stats.Depth}/{stats.MaxDepth}</span>
              <span>|</span>
              <span>{$_("Discover.MaxLimit")}: {stats.MaxNodes}</span>
            </div>
          {/if}
        </div>
        <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 flex flex-col space-y-4">
        <Progressbar
          progress={formatPercent(stats.Sent, stats.Total)}
          color="blue"
          size="h-5"
          labelOutside={
            (stats.Mode === "seed" ? $_("Discover.SeedTotal") : $_("Discover.Total")) + ' ' +
            stats.Wait + '/' + stats.Sent + '/' + stats.Total
          }
        />
        <Progressbar
          progress={formatPercent(stats.Found, stats.Total)}
          color="indigo"
          size="h-5"
          labelOutside={
            $_("Discover.Found")
            + stats.Found + '/' + stats.Total
            + (stats.Mode === "seed" && stats.MaxNodes ? ` (${$_("Discover.MaxLimit")} ${stats.MaxNodes})` : '')
          }
        />
        <Progressbar
          progress={formatPercent(stats.Snmp, stats.Found)}
          color="red"
          size="h-5"
          labelOutside="SNMP:{stats.Snmp + '/' + stats.Found}"
        />
        {#if conf && conf.PortScan}
          <div class="grid gap-2 grid-cols-2">
            <div>
              <Progressbar
                progress={formatPercent(stats.Web, stats.Found)}
                color="gray"
                size="h-5"
                labelOutside="Web:{stats.Web + '/' + stats.Found}"
              />
            </div>
            <div>
              <Progressbar
                progress={formatPercent(stats.Mail, stats.Found)}
                color="gray"
                size="h-5"
                labelOutside="Mail:{stats.Mail + '/' + stats.Found}"
              />
            </div>
          </div>
          <div class="grid gap-2 grid-cols-2">
            <div>
              <Progressbar
                progress={formatPercent(stats.SSH, stats.Found)}
                color="gray"
                size="h-5"
                labelOutside="SSH:{stats.SSH + '/' + stats.Found}"
              />
            </div>
            <div>
              <Progressbar
                progress={formatPercent(stats.File, stats.Found)}
                color="gray"
                size="h-5"
                labelOutside="File:{stats.File + '/' + stats.Found}"
              />
            </div>
          </div>
          <div class="grid gap-2 grid-cols-2">
            <div>
              <Progressbar
                progress={formatPercent(stats.RDP, stats.Found)}
                color="gray"
                size="h-5"
                labelOutside="RDP/VNC:{stats.RDP + '/' + stats.Found}"
              />
            </div>
            <div>
              <Progressbar
                progress={formatPercent(stats.LDAP, stats.Found)}
                color="gray"
                size="h-5"
                labelOutside="LDAP/AD:{stats.LDAP + '/' + stats.Found}"
              />
            </div>
          </div>
        {/if}
        </div>
        <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-3 border-t border-gray-200 dark:border-gray-700">
          {#if showStop}
            <GradientButton
              shadow
              type="button"
              color="red"
              onclick={stop}
              size="xs"
            >
              <Icon path={icons.mdiStop} size={1} />
              {$_("Discover.Stop")}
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
            {$_("Discover.Close")}
          </GradientButton>
        </div>
      </div>
    {:else}
      <div class="flex-1 min-h-0 flex items-center justify-center"><Spinner size="16" /></div>
    {/if}
  {:else if !conf}
    <div class="flex-1 min-h-0 flex items-center justify-center"><Spinner size="16" /></div>
  {:else}
    <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
      <h3 class="shrink-0 mb-3 font-medium text-gray-900 dark:text-white">
        {$_("Discover.Discover")}
      </h3>
      <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 space-y-4">
      <div class="grid gap-4 mb-4 md:grid-cols-3">
        <Label class="space-y-2 text-xs">
          <span>{$_("Discover.Mode")}</span>
          <Select
            items={[
              { value: "range", name: $_("Discover.ModeRange") },
              { value: "seed", name: $_("Discover.ModeSeed") },
            ]}
            bind:value={conf.Mode}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
        {#if conf.Mode === "seed"}
          <Label class="space-y-2 text-xs md:col-span-2">
            <span>{$_("Discover.SeedIPs")}</span>
            <Input class="h-9 text-xs" bind:value={conf.SeedIPs} placeholder="192.168.1.1, 10.0.0.1" size="sm" />
          </Label>
        {:else}
          <Label class="space-y-2 text-xs">
            <span>{$_("Discover.StartIP")}</span>
            <Input class="h-9 text-xs" bind:value={conf.StartIP} size="sm" />
          </Label>
          <Label class="space-y-2 text-xs">
            <span>{$_("Discover.EndIP")}</span>
            <Input class="h-9 text-xs" bind:value={conf.EndIP} size="sm" />
          </Label>
        {/if}
      </div>
      {#if conf.Mode === "seed"}
        <div class="grid gap-4 mb-4 md:grid-cols-2">
          <Label class="space-y-2 text-xs">
            <span>{$_("Discover.MaxDepth")}</span>
            <Input class="h-9 w-24 text-right text-xs" type="number" min={1} max={10} step={1} bind:value={conf.MaxDepth} size="sm" />
          </Label>
          <Label class="space-y-2 text-xs">
            <span>{$_("Discover.MaxNodes")}</span>
            <Input class="h-9 w-28 text-right text-xs" type="number" min={10} max={2000} step={10} bind:value={conf.MaxNodes} size="sm" />
          </Label>
        </div>
        <div class="mb-4">
          <Label class="space-y-2 text-xs block w-full">
            <span>{$_("Discover.AllowedCIDRs")}</span>
            <Input
              class="h-9 w-full text-xs font-mono"
              bind:value={conf.AllowedCIDRs}
              oninput={() => { allowedCIDRError = validateAllowedCIDRs(conf.AllowedCIDRs); }}
              placeholder="10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16"
              size="sm"
            />
          </Label>
          {#if allowedCIDRError}
            <p class="mt-1 text-xs text-red-500 dark:text-red-400">
              {$_("Discover.InvalidAllowedCIDRs")}: <span class="font-mono">{allowedCIDRError}</span>
            </p>
          {/if}
        </div>
      {/if}
      <div class="grid gap-4 mb-4 md:grid-cols-2">
        <Label class="space-y-2 text-xs">
          <span> {$_("Discover.Timeout")} </span>
          <Input
            class="h-9 w-24 text-right text-xs"
            type="number"
            min={1}
            max={120}
            step={1}
            bind:value={conf.Timeout}
            size="sm"
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span> {$_("Discover.Retry")} </span>
          <Input
            class="h-9 w-24 text-right text-xs"
            type="number"
            min={0}
            max={100}
            step={1}
            bind:value={conf.Retry}
            size="sm"
          />
        </Label>
      </div>
      <div class="grid gap-3 mb-4 grid-cols-3">
        <Checkbox bind:checked={conf.PortScan}
          >{$_("Discover.PortScan")}</Checkbox
        >
        <Checkbox bind:checked={conf.AddPolling}
          >{$_("Discover.AutoAddPolling")}</Checkbox
        >
        <Checkbox bind:checked={conf.ReCheck}
          >{$_('Discover.ReChek')}</Checkbox
        >
        <Checkbox bind:checked={conf.AddNetwork}
          >{$_('Discover.AddNetwork')}</Checkbox
        >
        <Checkbox bind:checked={conf.AutoDetect}
          >{$_('Discover.AutoDetect')}</Checkbox
        >
        <Checkbox bind:checked={conf.AutoDetectAI}
          >{$_('Discover.AutoDetectAI')}</Checkbox
        >
        <Checkbox bind:checked={conf.UseActiveProbe}
          >{$_('Discover.UseActiveProbe')}</Checkbox
        >
      </div>
      <div class="grid gap-4 mb-4 md:grid-cols-2">
        <Label class="space-y-2 text-xs">
          <span>{$_("Discover.AutoLine")}</span>
          <Select
            items={[
              { value: 0, name: $_("Discover.AutoLineNone") },
              { value: 1, name: $_("Discover.AutoLineStrict") },
              { value: 2, name: $_("Discover.AutoLineSpeculative") },
            ]}
            bind:value={conf.AutoLine}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Discover.AutoLayout")}</span>
          <Select
            items={[
              { value: 0, name: $_("Discover.AutoLayoutNone") },
              { value: 1, name: $_("Discover.AutoLayoutHierarchical") },
              { value: 2, name: $_("Discover.AutoLayoutCluster") },
              { value: 3, name: $_("Discover.AutoLayoutCategorized") },
              { value: 4, name: $_("Discover.AutoLayoutVLANCluster") },
            ]}
            bind:value={conf.AutoLayout}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
      </div>
      <!-- Additional SNMP Configurations -->
      <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-3 space-y-3 bg-gray-50/50 dark:bg-gray-800/50">
        <div class="flex items-center justify-between">
          <span class="text-xs font-semibold text-gray-700 dark:text-gray-300">
            {$_("Discover.SnmpConfigs")}
          </span>
          {#if mapConf}
            <span class="text-xs text-gray-500 dark:text-gray-400">
              {$_("Discover.MapSnmpConfig")}: <span class="font-mono font-medium text-blue-600 dark:text-blue-400">{mapConf.SnmpMode} ({mapConf.SnmpMode === "v1" || mapConf.SnmpMode === "v2c" ? mapConf.Community : mapConf.SnmpUser})</span>
            </span>
          {/if}
        </div>

        <!-- Configured SNMP list -->
        {#if conf.SnmpConfigs && conf.SnmpConfigs.length > 0}
          <div class="space-y-1.5 max-h-36 overflow-y-auto pr-1">
            {#each conf.SnmpConfigs as snmp, index}
              <div class="flex items-center justify-between p-2 bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-700 rounded text-xs">
                <div class="flex items-center space-x-3 truncate">
                  <span class="font-semibold text-gray-700 dark:text-gray-300 w-24 truncate">{snmp.SnmpMode}</span>
                  <span class="text-gray-600 dark:text-gray-400 font-mono truncate">
                    {snmp.SnmpMode === "v1" || snmp.SnmpMode === "v2c" ? snmp.Community : snmp.SnmpUser}
                  </span>
                  {#if snmp.SnmpMode !== "v1" && snmp.SnmpMode !== "v2c" && snmp.SnmpPassword}
                    <span class="text-gray-400 font-mono">••••••••</span>
                  {/if}
                </div>
                <div class="flex items-center space-x-1 flex-shrink-0">
                  <button
                    type="button"
                    class="p-1 hover:bg-gray-100 dark:hover:bg-gray-800 text-gray-500 rounded disabled:opacity-30"
                    disabled={index === 0}
                    onclick={() => moveSnmpConfig(index, -1)}
                    title={$_("Discover.MoveUp")}
                  >
                    <Icon path={icons.mdiArrowUp} size={0.7} />
                  </button>
                  <button
                    type="button"
                    class="p-1 hover:bg-gray-100 dark:hover:bg-gray-800 text-gray-500 rounded disabled:opacity-30"
                    disabled={index === conf.SnmpConfigs.length - 1}
                    onclick={() => moveSnmpConfig(index, 1)}
                    title={$_("Discover.MoveDown")}
                  >
                    <Icon path={icons.mdiArrowDown} size={0.7} />
                  </button>
                  <button
                    type="button"
                    class="p-1 hover:bg-red-50 dark:hover:bg-red-900/30 text-red-500 rounded"
                    onclick={() => removeSnmpConfig(index)}
                    title={$_("Discover.Delete")}
                  >
                    <Icon path={icons.mdiDelete} size={0.7} />
                  </button>
                </div>
              </div>
            {/each}
          </div>
        {:else}
          <div class="text-xs text-gray-400 dark:text-gray-500 italic py-2 text-center border border-dashed border-gray-300 dark:border-gray-700 rounded">
            {$_("Discover.NoAdditionalSnmp")}
          </div>
        {/if}

        <!-- Add new SNMP config form -->
        <div class="pt-2 border-t border-gray-200 dark:border-gray-700">
          <div class="grid gap-2 grid-cols-1 sm:grid-cols-12 items-end">
            <div class="sm:col-span-4">
              <Label class="text-xxs space-y-1">
                <span>{$_("Discover.SnmpMode")}</span>
                <Select
                  class="h-7 text-xs"
                  items={snmpModeList}
                  bind:value={newSnmp.SnmpMode}
                  size="sm"
                />
              </Label>
            </div>
            {#if newSnmp.SnmpMode === "v1" || newSnmp.SnmpMode === "v2c"}
              <div class="sm:col-span-6">
                <Label class="text-xxs space-y-1">
                  <span>{$_("Discover.Community")}</span>
                  <Input class="h-7 text-xs" bind:value={newSnmp.Community} placeholder="public" size="sm" />
                </Label>
              </div>
            {:else}
              <div class="sm:col-span-3">
                <Label class="text-xxs space-y-1">
                  <span>{$_("Discover.SnmpUser")}</span>
                  <Input class="h-7 text-xs" bind:value={newSnmp.SnmpUser} placeholder="user" size="sm" />
                </Label>
              </div>
              <div class="sm:col-span-3">
                <Label class="text-xxs space-y-1">
                  <span>{$_("Discover.SnmpPassword")}</span>
                  <Input class="h-7 text-xs" type="password" bind:value={newSnmp.SnmpPassword} placeholder="•••••" size="sm" />
                </Label>
              </div>
            {/if}
            <div class="sm:col-span-2 flex justify-end">
              <button
                type="button"
                onclick={addSnmpConfig}
                class="w-full h-7 px-2 bg-blue-600 hover:bg-blue-700 text-white rounded text-xs font-medium flex items-center justify-center space-x-1 shadow-sm transition"
              >
                <Icon path={icons.mdiPlus} size={0.7} />
                <span>{$_("Discover.AddSnmp")}</span>
              </button>
            </div>
          </div>
        </div>
      </div>
      </div>
      <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-3 border-t border-gray-200 dark:border-gray-700">
        <GradientButton
          shadow
          color="blue"
          type="button"
          onclick={start}
          size="xs"
        >
          <Icon path={icons.mdiSearchWeb} size={1} />
          {$_("Discover.Start")}
        </GradientButton>
        {#if conf.Mode !== "seed"}
          <GradientButton
            shadow
            type="button"
            color="red"
            onclick={getIPRange}
            size="xs"
          >
            <Icon path={icons.mdiMagicStaff} size={1} />
            {$_("Discover.AutoIPRange")}
          </GradientButton>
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
            {$_("Discover.Help")}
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
          {$_("Discover.Close")}
        </GradientButton>
      </div>
    </form>
  {/if}
</Modal>

<Help bind:show={showHelp} page="discover" />
