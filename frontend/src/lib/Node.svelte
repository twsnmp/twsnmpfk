<script lang="ts">
  import {
    Select,
    Modal,
    Label,
    Input,
    Checkbox,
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

  const dispatch = createEventDispatcher();

  const onOpen = async () => {
    filterIconList();
    if (nodeID) {
      node = await GetNode(nodeID);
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
        SnmpMode: "v2c",
        Community: "public",
        User: "",
        SSHUser: "",
        Password: "",
        PublicKey: "",
        URL: "",
        AddrMode: "ip",
        AutoAck: false,
        Loc: "",
        SnmpPort: 0,
      };
    }
    if (!node.AddrMode) {
      node.AddrMode = "ip";
    }
    if (!node.SnmpMode) {
      node.SnmpMode = "v2c";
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
    }
  };

  const close = () => {
    show = false;
  };

  const save = async () => {
    node.SnmpPort = Number(node.SnmpPort);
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
      <div class="grid gap-4 mb-4 md:grid-cols-5">
        <Label class="space-y-2 text-xs">
          <span> {$_("Node.SNMPMode")} </span>
          <Select
            items={snmpModeList}
            bind:value={node.SnmpMode}
            placeholder={$_("Node.SelectSnmpMode")}
            classes={{ select: "h-9 py-1 text-xs" }}
          />
        </Label>
        {#if node.SnmpMode == "v1" || node.SnmpMode == "v2c"}
          <Label class="space-y-2 text-xs">
            <span>SNMP Community</span>
            <Input class="h-9 text-xs" bind:value={node.Community} placeholder="public" size="sm" />
          </Label>
        {:else}
          <div></div>
        {/if}
        <Label class="space-y-2 text-xs">
          <span>{$_("Node.User")}</span>
          <Input class="h-9 text-xs" bind:value={node.User} size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Node.Password")}</span>
          <Input class="h-9 text-xs" type="password" bind:value={node.Password} size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Node.SnmpPort")}</span>
          <Input class="h-9 text-xs" type="number" min="0" max="65535" bind:value={node.SnmpPort} placeholder="161" size="sm" />
        </Label>
    </div>
      <div class="grid gap-4 mb-4 md:grid-cols-4">
        <Label class="space-y-2 text-xs">
          <span>gNMI Port</span>
          <Input class="h-9 text-xs" bind:value={node.GNMIPort} size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>gNMI Encoding</span>
          <Input class="h-9 text-xs" bind:value={node.GNMIEncoding} size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_('Node.GNMIUser')}</span>
          <Input class="h-9 text-xs" bind:value={node.GNMIUser} size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_('Node.GNMIPassword')}</span>
          <Input class="h-9 text-xs" type="password" bind:value={node.GNMIPassword} size="sm" />
        </Label>
      </div>
      <Label class="space-y-2 text-xs">
        <span>URL</span>
        <Input class="h-9 text-xs" bind:value={node.URL} placeholder="URL" size="sm" />
      </Label>
      <div class="grid gap-4 md:grid-cols-2">
        <Label class="space-y-2 text-xs">
          <span>SSH{$_("Node.User")}</span>
          <Input class="h-9 text-xs" bind:value={node.SSHUser} size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Node.PublicKey")}</span>
          <Input class="h-9 text-xs" bind:value={node.PublicKey} size="sm" />
        </Label>
      </div>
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
