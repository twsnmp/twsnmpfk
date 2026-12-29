<script lang="ts">
  import {
    Select,
    Modal,
    Label,
    Input,
    Checkbox,
    Toggle,
    GradientButton,
    Spinner,
  } from "flowbite-svelte";
  import { createEventDispatcher } from "svelte";
  import {
    GetNode,
    UpdateNode,
    GetImageIconList,
    GetImageIcon,
  } from "../../wailsjs/go/main/App";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { addrModeList, getIcon, iconList, snmpModeList } from "./common";
  import { _ } from "svelte-i18n";
  import Help from "./Help.svelte";
  import NodeAutoDetectDialog from "./NodeAutoDetectDialog.svelte";

  export let show: boolean = false;
  export let nodeID: string = "";
  export let posX = 0;
  export let posY = 0;
  export let ip = "";

  let node: any = undefined;
  let showHelp = false;
  let showAutoDetect = false;
  let imageIcon : any  = undefined;
  const imageIconList: any = [];

  let enableSnmp = false;
  let enableSsh = false;
  let enableGnmi = false;
  let showSnmpPassword = false;
  let showSshPassword = false;
  let showGnmiPassword = false;

  const baseSnmpModes = snmpModeList.filter((m) => m.value !== "none");
  const baseGnmiEncodings = [
    { name: "JSON_IETF", value: "json_ietf" },
    { name: "JSON", value: "json" },
    { name: "PROTO", value: "proto" },
    { name: "BYTES", value: "bytes" },
    { name: "ASCII", value: "ascii" },
  ];

  $: snmpModeOptions =
    node?.SnmpMode === "v1"
      ? [{ name: "SNMPv1", value: "v1" }, ...baseSnmpModes]
      : baseSnmpModes;

  $: gnmiEncodingOptions =
    node?.GNMIEncoding && !baseGnmiEncodings.some((e) => e.value === node.GNMIEncoding)
      ? [{ name: node.GNMIEncoding, value: node.GNMIEncoding }, ...baseGnmiEncodings]
      : baseGnmiEncodings;

  const dispatch = createEventDispatcher();

  const onToggleSnmp = () => {
    if (!node) return;
    if (enableSnmp) {
      if (!node.SnmpMode || node.SnmpMode === "none") {
        node.SnmpMode = "v2c";
      }
      if ((node.SnmpMode === "v1" || node.SnmpMode === "v2c") && !node.Community) {
        node.Community = "public";
      }
    }
  };

  const onToggleGnmi = () => {
    if (!node) return;
    if (enableGnmi) {
      if (!node.GNMIPort) {
        node.GNMIPort = "57400";
      }
      if (!node.GNMIEncoding) {
        node.GNMIEncoding = "json_ietf";
      }
    }
  };

  const onOpen = async () => {
    filterIconList();
    showSnmpPassword = false;
    showSshPassword = false;
    showGnmiPassword = false;
    if (nodeID) {
      node = await GetNode(nodeID);
      const rawSnmpMode = node.SnmpMode || "";
      enableSnmp =
        (rawSnmpMode !== "" && rawSnmpMode !== "none") ||
        (rawSnmpMode === "" && Boolean(node.Community || node.User));
      if (enableSnmp && (!node.SnmpMode || node.SnmpMode === "none")) {
        node.SnmpMode = "v2c";
      }
      enableSsh = Boolean(node.SSHUser || node.SSHPassword || node.PublicKey);
      if (enableSsh && !node.SSHPassword && node.Password && !rawSnmpMode.startsWith("v3")) {
        node.SSHPassword = node.Password;
      }
      enableGnmi = Boolean(
        node.GNMIUser || node.GNMIPassword || node.GNMIPort || node.GNMIEncoding
      );
      if (enableGnmi && !node.GNMIEncoding) {
        node.GNMIEncoding = "json_ietf";
      }
    } else {
      node = {
        ID: "",
        Name: $_("Node.NewNode"),
        Descr: "",
        Icon: "",
        Image: "",
        State: "",
        X: posX,
        Y: posY,
        IP: ip,
        MAC: "",
        Vendor: "",
        SnmpMode: "none",
        Community: "public",
        User: "",
        Password: "",
        SSHUser: "",
        SSHPassword: "",
        PublicKey: "",
        GNMIPort: "",
        GNMIEncoding: "",
        GNMIUser: "",
        GNMIPassword: "",
        URL: "",
        AddrMode: "ip",
        AutoAck: false,
        Loc: "",
        SnmpPort: 0,
      };
      enableSnmp = false;
      enableSsh = false;
      enableGnmi = false;
    }
    if (!node.AddrMode) {
      node.AddrMode = "ip";
    }
    const icons = await GetImageIconList();
    imageIconList.length = 0;
    imageIconList.push({
      name: $_('Node.None'),
      value: "",
    });
    if (icons) {
      for (const icon of icons) {
        imageIconList.push({
          name: icon,
          value: icon,
        });
      }
    }
    if (node.Image) {
      imageIcon = await GetImageIcon(node.Image);
    } else {
      imageIcon = undefined;
    }
  };

  const close = () => {
    show = false;
  };

  const save = async () => {
    if (!enableSnmp) {
      node.SnmpMode = "none";
      node.Community = "";
      node.User = "";
      node.Password = "";
      node.SnmpPort = 0;
    } else {
      if (!node.SnmpMode || node.SnmpMode === "none") {
        node.SnmpMode = "v2c";
      }
      node.SnmpPort = Number(node.SnmpPort) || 0;
      if (node.SnmpMode === "v1" || node.SnmpMode === "v2c") {
        node.User = "";
        node.Password = "";
      } else {
        node.Community = "";
      }
    }
    if (!enableSsh) {
      node.SSHUser = "";
      node.SSHPassword = "";
      node.PublicKey = "";
    }
    if (!enableGnmi) {
      node.GNMIPort = "";
      node.GNMIEncoding = "";
      node.GNMIUser = "";
      node.GNMIPassword = "";
    }
    const r = await UpdateNode(node);
    if (r) {
      close();
    }
  };

  const selectImageIcon = async () => {
    if (node.Image) {
      imageIcon = await GetImageIcon(node.Image);
    } else {
      imageIcon = undefined;
    }
  }

  let filterIcon : string = "";
  let filteredIconList :any = [];

  const filterIconList = () => {
    filteredIconList = [];
    for(const icon of iconList) {
      if(!filterIcon || icon.name.includes(filterIcon)) {
        filteredIconList.push(icon);
      }
    }
  }


  let prevShow = false;
  $: {
    if (show && !prevShow) {
      onOpen();
    } else if (!show && prevShow) {
      dispatch("close", {});
    }
    prevShow = show;
  }
</script>

<Modal
  bind:open={show}
  size="xl"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[80vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  {#if !node}
    <div class="flex-1 min-h-0 flex items-center justify-center"><Spinner size="16" /></div>
  {:else}
    <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
      <h3 class="shrink-0 mb-3 font-medium text-gray-900 dark:text-white">
        {$_("Node.EditNode")}
      </h3>
      <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 space-y-4">
      <div class="grid gap-4 mb-4 md:grid-cols-4">
        <Label class="space-y-2 text-xs">
          <span>{$_("Node.Name")}</span>
          <Input class="h-9 text-xs" bind:value={node.Name} size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Node.IPAddress")}</span>
          <Input class="h-9 text-xs" bind:value={node.IP} size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_('Node.MAC')}</span>
          <Input class="h-9 text-xs" bind:value={node.MAC} size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span> {$_("Node.AddressMode")} </span>
          <Select
            items={addrModeList}
            bind:value={node.AddrMode}
            placeholder={$_("Node.SelectAddressMode")}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
      </div>
      <div class="grid gap-4 mb-4 md:grid-cols-4">
        <Label class="space-y-2 text-xs">
          <span>{$_('Config.IconFilter')}</span>
          <Input
            class="h-9 text-xs"
            bind:value={filterIcon}
            onchange={filterIconList}
            size="sm"
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span> {$_("Node.Icon")} </span>
          <Select
            items={filteredIconList}
            bind:value={node.Icon}
            placeholder={$_("Node.SelectIcon")}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
        <div class="mt-5 ml-5">
          <span class="mdi {getIcon(node.Icon)} text-4xl"></span>
        </div>
        <Checkbox bind:checked={node.AutoAck}>{$_("Node.AutoCheck")}</Checkbox>
      </div>
      <div class="grid gap-4 mb-4 md:grid-cols-3">
        <Label class="space-y-2 text-xs col-span-2">
          <span> {$_('Node.Image')} </span>
          <Select
            items={imageIconList}
            bind:value={node.Image}
            onchange={selectImageIcon}
            placeholder={$_('Node.SelectImageIcon')}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
        <div class="mt-5 ml-5">
          {#if imageIcon}
            <img src={imageIcon} alt="" class="h-[48px]" />
          {/if}
        </div>
      </div>
      <!-- SNMP Card -->
      <div class="rounded-lg border border-gray-200 dark:border-gray-700 bg-gray-50/50 dark:bg-gray-800/40 p-3 space-y-3">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2 text-xs font-semibold text-gray-800 dark:text-gray-200">
            <Icon path={icons.mdiShieldCheck} size={0.85} class="text-cyan-600 dark:text-cyan-400" />
            <span>SNMP</span>
          </div>
          <Toggle bind:checked={enableSnmp} onchange={onToggleSnmp} class="text-xs">
            <span class="text-xs {enableSnmp ? 'text-cyan-600 dark:text-cyan-400 font-medium' : 'text-gray-400'}">
              {enableSnmp ? $_("Node.Enabled") : $_("Node.Disabled")}
            </span>
          </Toggle>
        </div>
        {#if enableSnmp}
          <div class="grid gap-3 md:grid-cols-4 pt-1 border-t border-gray-200 dark:border-gray-700">
            <Label class="space-y-1.5 text-xs">
              <span>{$_("Node.SNMPMode")}</span>
              <Select
                items={snmpModeOptions}
                bind:value={node.SnmpMode}
                placeholder={$_("Node.SelectSnmpMode")}
                classes={{ select: "h-9 py-1 text-xs" }}
              />
            </Label>
            {#if node.SnmpMode == "v1" || node.SnmpMode == "v2c"}
              <Label class="space-y-1.5 text-xs md:col-span-2">
                <span>SNMP Community</span>
                <Input class="h-9 text-xs" bind:value={node.Community} placeholder="public" size="sm" />
              </Label>
            {:else}
              <Label class="space-y-1.5 text-xs">
                <span>{$_("Node.SnmpUser")}</span>
                <Input class="h-9 text-xs" bind:value={node.User} autocomplete="off" size="sm" />
              </Label>
              <Label class="space-y-1.5 text-xs">
                <span>{$_("Node.SnmpPassword")}</span>
                <div class="relative">
                  <Input
                    class="h-9 text-xs pr-8"
                    type={showSnmpPassword ? "text" : "password"}
                    bind:value={node.Password}
                    autocomplete="new-password"
                    size="sm"
                  />
                  <button
                    type="button"
                    class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200"
                    onclick={() => (showSnmpPassword = !showSnmpPassword)}
                    tabindex="-1"
                  >
                    <Icon path={showSnmpPassword ? icons.mdiEyeOff : icons.mdiEye} size={0.75} />
                  </button>
                </div>
              </Label>
            {/if}
            <Label class="space-y-1.5 text-xs">
              <span>{$_("Node.SnmpPort")}</span>
              <Input class="h-9 text-xs" type="number" min="0" max="65535" bind:value={node.SnmpPort} placeholder="161" size="sm" />
            </Label>
          </div>
        {/if}
      </div>

      <!-- SSH Card -->
      <div class="rounded-lg border border-gray-200 dark:border-gray-700 bg-gray-50/50 dark:bg-gray-800/40 p-3 space-y-3">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2 text-xs font-semibold text-gray-800 dark:text-gray-200">
            <Icon path={icons.mdiConsole} size={0.85} class="text-cyan-600 dark:text-cyan-400" />
            <span>SSH</span>
          </div>
          <Toggle bind:checked={enableSsh} class="text-xs">
            <span class="text-xs {enableSsh ? 'text-cyan-600 dark:text-cyan-400 font-medium' : 'text-gray-400'}">
              {enableSsh ? $_("Node.Enabled") : $_("Node.Disabled")}
            </span>
          </Toggle>
        </div>
        {#if enableSsh}
          <div class="grid gap-3 md:grid-cols-3 pt-1 border-t border-gray-200 dark:border-gray-700">
            <Label class="space-y-1.5 text-xs">
              <span>{$_("Node.SSHUser")}</span>
              <Input class="h-9 text-xs" bind:value={node.SSHUser} autocomplete="off" size="sm" />
            </Label>
            <Label class="space-y-1.5 text-xs">
              <span>{$_("Node.SSHPassword")}</span>
              <div class="relative">
                <Input
                  class="h-9 text-xs pr-8"
                  type={showSshPassword ? "text" : "password"}
                  bind:value={node.SSHPassword}
                  autocomplete="new-password"
                  size="sm"
                />
                <button
                  type="button"
                  class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200"
                  onclick={() => (showSshPassword = !showSshPassword)}
                  tabindex="-1"
                >
                  <Icon path={showSshPassword ? icons.mdiEyeOff : icons.mdiEye} size={0.75} />
                </button>
              </div>
            </Label>
            <Label class="space-y-1.5 text-xs">
              <span>{$_("Node.PublicKey")}</span>
              <Input class="h-9 text-xs" bind:value={node.PublicKey} size="sm" />
            </Label>
          </div>
        {/if}
      </div>

      <!-- gNMI Card -->
      <div class="rounded-lg border border-gray-200 dark:border-gray-700 bg-gray-50/50 dark:bg-gray-800/40 p-3 space-y-3">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2 text-xs font-semibold text-gray-800 dark:text-gray-200">
            <Icon path={icons.mdiSwapHorizontal} size={0.85} class="text-cyan-600 dark:text-cyan-400" />
            <span>gNMI</span>
          </div>
          <Toggle bind:checked={enableGnmi} onchange={onToggleGnmi} class="text-xs">
            <span class="text-xs {enableGnmi ? 'text-cyan-600 dark:text-cyan-400 font-medium' : 'text-gray-400'}">
              {enableGnmi ? $_("Node.Enabled") : $_("Node.Disabled")}
            </span>
          </Toggle>
        </div>
        {#if enableGnmi}
          <div class="grid gap-3 md:grid-cols-4 pt-1 border-t border-gray-200 dark:border-gray-700">
            <Label class="space-y-1.5 text-xs">
              <span>{$_("Node.GNMIPort")}</span>
              <Input class="h-9 text-xs" bind:value={node.GNMIPort} placeholder="57400" size="sm" />
            </Label>
            <Label class="space-y-1.5 text-xs">
              <span>{$_("Node.GNMIEncoding")}</span>
              <Select
                items={gnmiEncodingOptions}
                bind:value={node.GNMIEncoding}
                classes={{ select: "h-9 py-1 text-xs" }}
              />
            </Label>
            <Label class="space-y-1.5 text-xs">
              <span>{$_("Node.GNMIUser")}</span>
              <Input class="h-9 text-xs" bind:value={node.GNMIUser} autocomplete="off" size="sm" />
            </Label>
            <Label class="space-y-1.5 text-xs">
              <span>{$_("Node.GNMIPassword")}</span>
              <div class="relative">
                <Input
                  class="h-9 text-xs pr-8"
                  type={showGnmiPassword ? "text" : "password"}
                  bind:value={node.GNMIPassword}
                  autocomplete="new-password"
                  size="sm"
                />
                <button
                  type="button"
                  class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200"
                  onclick={() => (showGnmiPassword = !showGnmiPassword)}
                  tabindex="-1"
                >
                  <Icon path={showGnmiPassword ? icons.mdiEyeOff : icons.mdiEye} size={0.75} />
                </button>
              </div>
            </Label>
          </div>
        {/if}
      </div>

      <Label class="space-y-2 text-xs">
        <span>URL</span>
        <Input class="h-9 text-xs" bind:value={node.URL} placeholder="URL" size="sm" />
      </Label>
      <Label class="space-y-2">
        <span>{$_("Node.Descr")}</span>
        <Input class="h-9 text-xs" bind:value={node.Descr} size="sm" />
      </Label>
      </div>
      <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-3 border-t border-gray-200 dark:border-gray-700">
        {#if node && node.ID}
          <GradientButton
            shadow
            type="button"
            color="pink"
            onclick={() => {
              showAutoDetect = true;
            }}
            size="xs"
          >
            <Icon path={icons.mdiAutoFix} size={1} />
            <span>{$_("Node.AutoDetect") || "種別自動判定"}</span>
          </GradientButton>
        {/if}
        <GradientButton
          shadow
          color="blue"
          type="button"
          onclick={save}
          size="xs"
        >
          <Icon path={icons.mdiContentSave} size={1} />
          {$_("Node.Save")}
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
            {$_("Line.Help")}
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
          {$_("Node.Cancel")}
        </GradientButton>
      </div>
    </form>
  {/if}
</Modal>

<Help bind:show={showHelp} page="editnode" />

<NodeAutoDetectDialog
  bind:show={showAutoDetect}
  nodeID={node ? node.ID : ""}
  on:applied={async () => {
    if (node && node.ID) {
      node = await GetNode(node.ID);
      filterIconList();
    }
  }}
/>
