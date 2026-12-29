<script lang="ts">
  import {
    Alert,
    Select,
    Modal,
    Label,
    Input,
    Checkbox,
    GradientButton,
    Spinner,
    Badge,
  } from "flowbite-svelte";
  import { createEventDispatcher, tick } from "svelte";
  import { GetNetwork, UpdateNetwork, ImportPortDef, ExportPortDef } from "../../wailsjs/go/main/App";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { snmpModeList, getTableLang, renderNodeState } from "./common";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import { _ } from "svelte-i18n";
  import Help from "./Help.svelte";

  export let show: boolean = false;
  export let id: string = "";
  export let posX = 0;
  export let posY = 0;
  export let ip = "";
  export let template: any = undefined;

  let network: any = undefined;
  let showHelp = false;
  let data: any = [];
  let table: any = undefined;
  let selectedCount = 0;
  let toltalPorts = 8;

  const dispatch = createEventDispatcher();

  const onOpen = async () => {
    if (template) {
      network = template;
    } else if (id) {
      network = await GetNetwork(id);
      toltalPorts = network.Ports.length;
    } else {
      network = {
        ID: "",
        Name: "",
        Descr: "",
        X: posX,
        Y: posY,
        IP: ip,
        SnmpMode: "v2c",
        Community: "public",
        User: "",
        Password: "",
        GNMIPort: "",
        GNMIEncoding: "",
        GNMIUser: "",
        GNMIPassword: "",
        SSHUser: "",
        SSHPassword: "",
        PublicKey: "",
        URL: "",
        HPorts: 24,
        LLDP: false,
        ArpWatch: false,
        Unmanaged: false,
        Ports: [],
        SnmpPort: 0,
      };
    }
    if (!network.SnmpMode) {
      network.SnmpMode = "v2c";
    }
    showTable();
  };

  const close = () => {
    show = false;
  };

  const updateUnmanagedNetworkPort = () => {
    if (toltalPorts != network.Ports.length) {
      let x = 0;
      let y = 0;
      network.Ports.length = 0;
      for(let i = 0 ; i < toltalPorts;i++ ) {
        network.Ports.push({
          ID: "#" + i,
          Name: "#" + i,
          X: x,
          Y: y,
        })
        x++
        if (x >= network.HPorts) {
          y++
          x++
        }
      }
    }
  }

  const save = async () => {
    if (network.Unmanaged) {
      updateUnmanagedNetworkPort()
    }
    network.SnmpPort = Number(network.SnmpPort);
    const r = await UpdateNetwork(network);
    if (r) {
      close();
    }
  };

  const columns = [
    {
      data: "State",
      title: $_("NodeList.State"),
      width: "10%",
      render: renderNodeState,
    },
    {
      data: "Name",
      title: $_("NodeList.Name"),
      width: "15%",
    },
    {
      data: "Polling",
      title: $_("NodeList.Polling"),
      width: "10%",
    },
    {
      data: "X",
      title: "X",
      width: "10%",
    },
    {
      data: "Y",
      title: "Y",
      width: "10%",
    },
  ];

  const showTable = async () => {
    await tick();
    if (table && DataTable.isDataTable("#portTable")) {
      table.off("select");
      table.off("deselect");
      table.destroy();
      table = undefined;
    }
    selectedCount = 0;
    data = [];
    for (const p of network.Ports) {
      data.push(p);
    }
    table = new DataTable("#portTable", {
      destroy: true,
      columns: columns,
      stateSave: true,
      data: data,
      paging: false,
      searching: false,
      ordering: false,
      info: false,
      scrollY: "100px",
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
    selectedCount = table.rows({ selected: true }).count();
  };
  const portDelete = () => {
    if (selectedCount != 1) {
      return;
    }
    const sels = table.rows({ selected: true }).data();
    const i = network.Ports.indexOf(sels[0]);
    if (i < 0) {
      return;
    }
    network.Ports.splice(i, 1);
    showTable();
  };
  const portTop = () => {
    if (selectedCount != 1) {
      return;
    }
    const sels = table.rows({ selected: true }).data();
    const i = network.Ports.indexOf(sels[0]);
    if (i < 0) {
      return;
    }
    const r = network.Ports.splice(i, 1);
    network.Ports.unshift(r[0]);
    showTable();
  };
  const portUp = () => {
    if (selectedCount != 1) {
      return;
    }
    const sels = table.rows({ selected: true }).data();
    const i = network.Ports.indexOf(sels[0]);
    if (i <= 0) {
      return;
    }
    const r = network.Ports.splice(i, 1);
    network.Ports.splice(i - 1, 0, r[0]);
    showTable();
  };
  const portDown = () => {
    if (selectedCount != 1) {
      return;
    }
    const sels = table.rows({ selected: true }).data();
    const i = network.Ports.indexOf(sels[0]);
    if (i < 0 || i > network.Ports.length - 1) {
      return;
    }
    const r = network.Ports.splice(i, 1);
    network.Ports.splice(i + 1, 0, r[0]);
    showTable();
  };
  const portBottom = () => {
    if (selectedCount != 1) {
      return;
    }
    const sels = table.rows({ selected: true }).data();
    const i = network.Ports.indexOf(sels[0]);
    if (i < 0) {
      return;
    }
    const r = network.Ports.splice(i, 1);
    network.Ports.push(r[0]);
    showTable();
  };
  const reNumber = () => {
    const ports: any = [];
    let x = 0;
    let y = 0;
    const HPorts = network.HPorts || 24;
    network.Ports.forEach((p: any) => {
      p.X = x;
      p.Y = y;
      x++;
      if (x >= HPorts) {
        x = 0;
        y++;
      }
      ports.push(p);
    });
    network.Ports = ports;
    showTable();
  };
  const reSearch = () => {
    network.Error = "";
    network.Ports = [];
    network.LLDP = false;
    network.X *= 1;
    network.Y *= 1;
    network.H *= 1;
    network.W *= 1;
    network.HPorts *= 1;
    UpdateNetwork(network);
    close();
  };
  let showEditPort = false;
  let editPort: any = {};
  let selectedPortIndex = -1;
  const portEdit = () => {
    if (selectedCount != 1) {
      return;
    }
    const sels = table.rows({ selected: true }).data();
    const i = network.Ports.indexOf(sels[0]);
    if (i < 0) {
      return;
    }
    editPort = network.Ports[i];
    selectedPortIndex = i;
    showEditPort = true;
  };
  const savePort = () => {
    showEditPort = false;
    if (selectedPortIndex < 0 || selectedPortIndex >= network.Ports.length) {
      return;
    }
    network.Ports[selectedPortIndex] = editPort;
    showTable();
  };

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
  class="w-full h-[82vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  {#if !network}
    <div class="flex-1 min-h-0 flex items-center justify-center"><Spinner size="16" /></div>
  {:else}
    <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
      <h3 class="shrink-0 mb-3 font-medium text-gray-900 dark:text-white">
        {$_("Network.EditNetwork")}
      </h3>
      <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 space-y-4">
      {#if network.Error}
        <Alert color="red" dismissable>
          <div class="flex">
            <Icon path={icons.mdiExclamation} size={1} />
            {network.Error}
          </div>
        </Alert>
      {/if}
      <div class="grid gap-4 mb-4 md:grid-cols-2">
        <Label class="space-y-2 text-xs">
          <span>{$_("Node.Name")}</span>
          <Input class="h-9 text-xs" bind:value={network.Name} size="sm" />
        </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Node.IPAddress")}</span>
          <Input class="h-9 text-xs" bind:value={network.IP} size="sm" />
        </Label>
      </div>
      {#if !id}
        <Checkbox bind:checked={network.Unmanaged}>
          {$_('Network.Unmanaged')}
        </Checkbox>
      {/if}
      {#if network.Unmanaged}
        <div class="grid gap-4 mb-4 md:grid-cols-2">
          <Label class="space-y-2 text-xs">
            <span>{$_('Network.AllPort')}</span>
            <Input
              class="h-9 w-24 text-right text-xs"
              type="number"
              min="5"
              max="100"
              bind:value={toltalPorts}
              size="sm"
            />
          </Label>
          <Label class="space-y-2 text-xs">
            <span>{$_("Network.HPorts")}</span>
            <Input
              class="h-9 w-24 text-right text-xs"
              type="number"
              min="5"
              max="100"
              bind:value={network.HPorts}
              size="sm"
            />
          </Label>
        </div>
      {:else}
        <div class="grid gap-4 mb-4 md:grid-cols-3">
          <Label class="space-y-2 text-xs">
            <span>{$_("Network.HPorts")}</span>
            <Input
              class="h-9 w-24 text-right text-xs"
              type="number"
              min="5"
              max="100"
              bind:value={network.HPorts}
              size="sm"
            />
          </Label>
          <div>
            {#if network.LLDP}
              <Badge rounded color="green" class="m-8">LLDP</Badge>
            {:else}
              <Badge rounded color="red" class="m-8">Not LLDP</Badge>
            {/if}
          </div>
          <Checkbox bind:checked={network.ArpWatch}
            >{$_("Network.ArpWatch")}</Checkbox
          >
        </div>
        <div class="grid gap-4 md:grid-cols-4">
          <Label class="space-y-2 text-xs">
            <span> {$_("Node.SNMPMode")} </span>
            <Select
              items={snmpModeList}
              bind:value={network.SnmpMode}
              placeholder={$_("Node.SelectSnmpMode")}
              classes={{ select: "h-9 py-1 text-xs" }}
            />
          </Label>
          {#if network.SnmpMode == "v1" || network.SnmpMode == "v2c"}
            <Label class="space-y-2 text-xs">
              <span>SNMP Community</span>
              <Input
                class="h-9 text-xs"
                bind:value={network.Community}
                placeholder="public"
                size="sm"
              />
            </Label>
            <div></div>
          {:else if network.SnmpMode != "none"}
            <Label class="space-y-2 text-xs">
              <span>SNMP{$_("Node.User")}</span>
              <Input class="h-9 text-xs" bind:value={network.User} size="sm" />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>SNMP{$_("Node.Password")}</span>
              <Input class="h-9 text-xs" type="password" bind:value={network.Password} size="sm" />
            </Label>
          {:else}
            <div></div>
            <div></div>
          {/if}
          <Label class="space-y-2 text-xs">
            <span>{$_("Node.SnmpPort")}</span>
            <Input class="h-9 text-xs" type="number" min="0" max="65535" bind:value={network.SnmpPort} placeholder="161" size="sm" />
          </Label>
        </div>
        <div class="grid gap-4 md:grid-cols-4">
          <Label class="space-y-2 text-xs">
            <span>gNMI Port</span>
            <Input class="h-9 text-xs" bind:value={network.GNMIPort} placeholder="6030" size="sm" />
          </Label>
          <Label class="space-y-2 text-xs">
            <span>gNMI Encoding</span>
            <Input class="h-9 text-xs" bind:value={network.GNMIEncoding} placeholder="json_ietf" size="sm" />
          </Label>
          <Label class="space-y-2 text-xs">
            <span>{$_("Node.GNMIUser")}</span>
            <Input class="h-9 text-xs" bind:value={network.GNMIUser} size="sm" />
          </Label>
          <Label class="space-y-2 text-xs">
            <span>{$_("Node.GNMIPassword")}</span>
            <Input class="h-9 text-xs" type="password" bind:value={network.GNMIPassword} size="sm" />
          </Label>
        </div>
        <div class="grid gap-4 md:grid-cols-3">
          <Label class="space-y-2 text-xs">
            <span>SSH{$_("Node.User")}</span>
            <Input class="h-9 text-xs" bind:value={network.SSHUser} size="sm" />
          </Label>
          <Label class="space-y-2 text-xs">
            <span>SSH{$_("Node.Password")}</span>
            <Input class="h-9 text-xs" type="password" bind:value={network.SSHPassword} size="sm" />
          </Label>
          <Label class="space-y-2 text-xs">
            <span>{$_("Node.PublicKey")}</span>
            <Input class="h-9 text-xs" bind:value={network.PublicKey} size="sm" />
          </Label>
        </div>
      {/if}
      <div class="grid gap-2 md:grid-cols-2">
        <Label class="space-y-2 text-xs">
          <span>URL</span>
          <Input class="h-9 text-xs" bind:value={network.URL} placeholder="URL" size="sm" />
       </Label>
        <Label class="space-y-2 text-xs">
          <span>{$_("Node.Descr")}</span>
          <Input class="h-9 text-xs" bind:value={network.Descr} size="sm" />
        </Label>
      </div>
      <div class="mx-2 my-3">
        <table id="portTable" class="display compact" style="width:99%"></table>
      </div>
      </div>
      <div class="shrink-0 flex flex-wrap justify-end items-center gap-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
        {#if selectedCount > 0}
          <GradientButton
            shadow
            color="cyan"
            type="button"
            onclick={portTop}
            size="xs"
          >
            <Icon path={icons.mdiArrowCollapseUp} size={1} />
          </GradientButton>
          <GradientButton
            shadow
            color="cyan"
            type="button"
            onclick={portUp}
            size="xs"
          >
            <Icon path={icons.mdiArrowUp} size={1} />
          </GradientButton>
          <GradientButton
            shadow
            color="cyan"
            type="button"
            onclick={portDown}
            size="xs"
          >
            <Icon path={icons.mdiArrowDown} size={1} />
          </GradientButton>
          <GradientButton
            shadow
            color="cyan"
            type="button"
            onclick={portBottom}
            size="xs"
          >
            <Icon path={icons.mdiArrowCollapseDown} size={1} />
          </GradientButton>
          <GradientButton
            shadow
            color="blue"
            type="button"
            onclick={portEdit}
            size="xs"
          >
            <Icon path={icons.mdiPencil} size={1} />
          </GradientButton>
          <GradientButton
            shadow
            color="red"
            type="button"
            onclick={portDelete}
            size="xs"
          >
            <Icon path={icons.mdiTrashCan} size={1} />
          </GradientButton>
        {/if}
        {#if id && !template}
          <GradientButton
            shadow
            color="lime"
            type="button"
            onclick={reNumber}
            size="xs"
          >
            <Icon path={icons.mdiOrderNumericAscending} size={1} />
            {$_("Network.ReNumberPort")}
          </GradientButton>
          <GradientButton
            shadow
            color="red"
            type="button"
            onclick={reSearch}
            size="xs"
          >
            <Icon path={icons.mdiRefresh} size={1} />
            {$_("Network.ReSearch")}
          </GradientButton>
        {/if}
        <GradientButton
          shadow
          color="cyan"
          type="button"
          onclick={() => {
            const ports = [];
            for(const p of network.Ports) {
              ports.push({
                Name: p.Name,
                X: p.X,
                Y: p.Y,
                Polling: p.Polling,
              })
            }
            ExportPortDef(JSON.stringify(ports,null,"  "));
          }}
          size="xs"
        >
          <Icon path={icons.mdiDownload} size={1} />
        </GradientButton>
        <GradientButton
          shadow
          color="cyan"
          type="button"
          onclick={async () => {
            const d = await ImportPortDef();
            if (!d) {
              return;
            }
            const ports = JSON.parse(d);
            if(!ports) {
              return;
            }
            for(let i = 0; i < ports.length;i ++) {
              if (i < network.Ports.length) {
                network.Ports[i].Name = ports[i].Name || "";
                network.Ports[i].X = ports[i].X || 0;
                network.Ports[i].Y = ports[i].Y || 0;
                if (ports[i].Polling) {
                  network.Ports[i].Polling = ports[i].Polling;
                }
              }
            }
            showTable();
          }}
          size="xs"
        >
          <Icon path={icons.mdiUpload} size={1} />
        </GradientButton>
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

<Modal bind:open={showEditPort} size="md" dismissable={false} outsideclose={false} class="w-full">
  <form class="flex flex-col space-y-4" action="#">
    <h3 class="mb-1 font-medium text-gray-900 dark:text-white">
      {$_("Network.EditPort")}
    </h3>
    <Label class="space-y-2 text-xs">
      <span>{$_("Node.Name")}</span>
      <Input class="h-9 text-xs" bind:value={editPort.Name} size="sm" />
    </Label>
    <Label class="space-y-2 text-xs">
      <span>{$_("NodeList.Polling")}</span>
      <Input class="h-9 text-xs" bind:value={editPort.Polling} size="sm" />
    </Label>

    <div class="grid gap-2 grid-cols-2">
      <Label class="space-y-2 text-xs">
        <span>X</span>
        <Input
          class="h-9 w-24 text-right text-xs"
          type="number"
          min="0"
          max="100"
          bind:value={editPort.X}
          size="sm"
        />
      </Label>
      <Label class="space-y-2 text-xs">
        <span>Y</span>
        <Input
          class="h-9 w-24 text-right text-xs"
          type="number"
          min="0"
          max="100"
          bind:value={editPort.Y}
          size="sm"
        />
      </Label>
    </div>
    <div class="flex justify-end space-x-2 mr-2">
      <GradientButton
        shadow
        color="blue"
        type="button"
        onclick={savePort}
        size="xs"
      >
        <Icon path={icons.mdiContentSave} size={1} />
        {$_("Node.Save")}
      </GradientButton>
      <GradientButton
        shadow
        type="button"
        color="teal"
        onclick={() => {
          showEditPort = false;
        }}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_("Node.Cancel")}
      </GradientButton>
    </div>
  </form>
</Modal>

<Help bind:show={showHelp} page="editnetwork" />
