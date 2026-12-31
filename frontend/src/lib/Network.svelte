<script lang="ts">
  import {
    Alert,
    Select,
    Modal,
    Label,
    Input,
    Checkbox,
    Toggle,
    GradientButton,
    Spinner,
    Badge,
  } from "flowbite-svelte";
  import { createEventDispatcher, tick } from "svelte";
  import {
    GetNetwork,
    UpdateNetwork,
    ImportPortDef,
    ExportPortDef,
    GetDeviceCatalog,
    DetectNetworkDeviceModel,
  } from "../../wailsjs/go/main/App";
  import { refreshDeviceCatalog } from "./map";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import { snmpModeList, getTableLang, renderNodeState } from "./common";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import { _ } from "svelte-i18n";
  import Help from "./Help.svelte";
  import DeviceCalibrationModal from "./DeviceCalibrationModal.svelte";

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

  let enableSnmp = true;
  let enableSsh = false;
  let enableGnmi = false;
  let showSnmpPassword = false;
  let showSshPassword = false;
  let showGnmiPassword = false;

  let deviceCatalog: any[] = [];
  let detectingModel = false;
  let deviceStatusMsg = "";
  let deviceStatusErr = "";
  let showCalibration = false;
  let editingDeviceDef: any = undefined;

  const displayModeOptions = [
    { name: $_("Network.ModeGrid"), value: "grid" },
    { name: $_("Network.ModeDevice"), value: "device" },
  ];

  $: deviceModelOptions = [
    { name: $_("Network.DeviceModelAuto"), value: "" },
    ...deviceCatalog.map((d) => ({
      name: `${d.source === "user" ? `[${$_("Network.CustomTag")}] ` : ""}${d.vendor ? d.vendor + " " : ""}${d.model}${d.hasImage ? " ★" : ""}`,
      value: d.id,
    })),
  ];

  $: selectedDeviceDef = network?.DeviceModelID
    ? deviceCatalog.find((d) => d.id === network.DeviceModelID)
    : undefined;

  $: isCustomDeviceSelected = Boolean(selectedDeviceDef && selectedDeviceDef.source === "user");

  const loadCatalog = async () => {
    try {
      deviceCatalog = (await GetDeviceCatalog()) || [];
    } catch {
      deviceCatalog = [];
    }
  };

  const onAutoDetectDevice = async () => {
    if (!network || !network.ID) return;
    detectingModel = true;
    deviceStatusMsg = "";
    deviceStatusErr = "";
    try {
      const res = await DetectNetworkDeviceModel(network.ID);
      if (res && res.ModelID) {
        network.DeviceModelID = res.ModelID;
        deviceStatusMsg = $_("Network.DeviceDetectFound", {
          values: { model: `${res.Vendor ? res.Vendor + " " : ""}${res.ModelName || res.ModelID}` },
        });
      } else if (res && res.Error) {
        deviceStatusErr = res.Error;
      } else {
        deviceStatusMsg = $_("Network.DeviceDetectNotFound");
      }
    } catch (e: any) {
      deviceStatusErr = String(e || "detect failed");
    } finally {
      detectingModel = false;
    }
  };

  const onNewCustomDevice = () => {
    editingDeviceDef = undefined;
    showCalibration = true;
  };

  const onEditCustomDevice = () => {
    if (!isCustomDeviceSelected) return;
    editingDeviceDef = selectedDeviceDef;
    showCalibration = true;
  };

  const onCalibrationSaved = async (e: CustomEvent) => {
    const savedId = e?.detail?.id;
    await loadCatalog();
    if (savedId && network) {
      network.DeviceModelID = savedId;
    }
    await refreshDeviceCatalog(savedId || network?.DeviceModelID || undefined);
  };

  const baseSnmpModes = snmpModeList.filter((m) => m.value !== "none");
  const baseGnmiEncodings = [
    { name: "JSON_IETF", value: "json_ietf" },
    { name: "JSON", value: "json" },
    { name: "PROTO", value: "proto" },
    { name: "BYTES", value: "bytes" },
    { name: "ASCII", value: "ascii" },
  ];

  $: snmpModeOptions =
    network?.SnmpMode === "v1"
      ? [{ name: "SNMPv1", value: "v1" }, ...baseSnmpModes]
      : baseSnmpModes;

  $: gnmiEncodingOptions =
    network?.GNMIEncoding && !baseGnmiEncodings.some((e) => e.value === network.GNMIEncoding)
      ? [{ name: network.GNMIEncoding, value: network.GNMIEncoding }, ...baseGnmiEncodings]
      : baseGnmiEncodings;

  const dispatch = createEventDispatcher();

  const onToggleSnmp = () => {
    if (!network) return;
    if (enableSnmp) {
      if (!network.SnmpMode || network.SnmpMode === "none") {
        network.SnmpMode = "v2c";
      }
      if ((network.SnmpMode === "v1" || network.SnmpMode === "v2c") && !network.Community) {
        network.Community = "public";
      }
    }
  };

  const onToggleGnmi = () => {
    if (!network) return;
    if (enableGnmi) {
      if (!network.GNMIPort) {
        network.GNMIPort = "6030";
      }
      if (!network.GNMIEncoding) {
        network.GNMIEncoding = "json_ietf";
      }
    }
  };

  const applyProtocolSettings = () => {
    if (!network) return;
    if (!enableSnmp) {
      network.SnmpMode = "none";
      network.Community = "";
      network.User = "";
      network.Password = "";
      network.SnmpPort = 0;
    } else {
      if (!network.SnmpMode || network.SnmpMode === "none") {
        network.SnmpMode = "v2c";
      }
      network.SnmpPort = Number(network.SnmpPort) || 0;
      if (network.SnmpMode === "v1" || network.SnmpMode === "v2c") {
        network.User = "";
        network.Password = "";
      } else {
        network.Community = "";
      }
    }
    if (!enableSsh) {
      network.SSHUser = "";
      network.SSHPassword = "";
      network.PublicKey = "";
    }
    if (!enableGnmi) {
      network.GNMIPort = "";
      network.GNMIEncoding = "";
      network.GNMIUser = "";
      network.GNMIPassword = "";
    }
  };

  const initProtocolFlags = (n: any) => {
    const rawSnmpMode = n.SnmpMode || "";
    enableSnmp =
      (rawSnmpMode !== "" && rawSnmpMode !== "none") ||
      (rawSnmpMode === "" && Boolean(n.Community || n.User));
    if (enableSnmp && (!n.SnmpMode || n.SnmpMode === "none")) {
      n.SnmpMode = "v2c";
    }
    enableSsh = Boolean(n.SSHUser || n.SSHPassword || n.PublicKey);
    enableGnmi = Boolean(
      n.GNMIUser || n.GNMIPassword || n.GNMIPort || n.GNMIEncoding
    );
    if (enableGnmi && !n.GNMIEncoding) {
      n.GNMIEncoding = "json_ietf";
    }
  };

  const onOpen = async () => {
    showSnmpPassword = false;
    showSshPassword = false;
    showGnmiPassword = false;
    deviceStatusMsg = "";
    deviceStatusErr = "";
    await loadCatalog();
    if (template) {
      network = template;
      initProtocolFlags(network);
    } else if (id) {
      network = await GetNetwork(id);
      toltalPorts = network.Ports.length;
      initProtocolFlags(network);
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
        DisplayMode: "grid",
        DeviceModelID: "",
        ImageWidth: 480,
      };
      enableSnmp = true;
      enableSsh = false;
      enableGnmi = false;
    }
    if (!network.DisplayMode) {
      network.DisplayMode = "grid";
    }
    if (!network.ImageWidth) {
      network.ImageWidth = 480;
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
      network.SnmpPort = Number(network.SnmpPort) || 0;
    } else {
      applyProtocolSettings();
    }
    network.ImageWidth = Number(network.ImageWidth) || 480;
    const r = await UpdateNetwork(network);
    if (r) {
      await refreshDeviceCatalog();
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
    if (!network.Unmanaged) {
      applyProtocolSettings();
    }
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
      <!-- Map Display Mode Card -->
      <div class="rounded-lg border border-gray-200 dark:border-gray-700 bg-gray-50/50 dark:bg-gray-800/40 p-3 space-y-3">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2 text-xs font-semibold text-gray-800 dark:text-gray-200">
            <Icon path={icons.mdiSwitch} size={0.85} class="text-cyan-600 dark:text-cyan-400" />
            <span>{$_("Network.DisplaySettings")}</span>
          </div>
          {#if network.DisplayMode === "device" && selectedDeviceDef?.hasImage}
            <Badge rounded color="indigo" class="text-[10px]">{$_("Network.CustomImageActive")}</Badge>
          {/if}
        </div>
        <div class="grid gap-3 md:grid-cols-4 pt-1 border-t border-gray-200 dark:border-gray-700">
          <Label class="space-y-1.5 text-xs">
            <span>{$_("Network.DisplayMode")}</span>
            <Select
              items={displayModeOptions}
              bind:value={network.DisplayMode}
              classes={{ select: "h-9 py-1 text-xs" }}
            />
          </Label>
          {#if network.DisplayMode === "device"}
            <Label class="space-y-1.5 text-xs md:col-span-2">
              <span>{$_("Network.DeviceModel")}</span>
              <div class="flex gap-1.5">
                <div class="flex-1 min-w-0">
                  <Select
                    items={deviceModelOptions}
                    bind:value={network.DeviceModelID}
                    classes={{ select: "h-9 py-1 text-xs" }}
                  />
                </div>
                {#if network.ID}
                  <GradientButton
                    type="button"
                    size="xs"
                    color="cyan"
                    disabled={detectingModel}
                    onclick={onAutoDetectDevice}
                    class="shrink-0 h-9"
                  >
                    {#if detectingModel}
                      <Spinner size="4" class="mr-1" />
                    {/if}
                    {$_("Network.AutoDetectModel")}
                  </GradientButton>
                {/if}
              </div>
            </Label>
            <Label class="space-y-1.5 text-xs">
              <span>{$_("Network.ImageWidth")}</span>
              <Input
                class="h-9 text-right text-xs"
                type="number"
                min="240"
                max="1200"
                step="20"
                bind:value={network.ImageWidth}
                size="sm"
              />
            </Label>
          {/if}
        </div>
        {#if network.DisplayMode === "device"}
          <div class="flex flex-wrap items-center gap-2 pt-1">
            <GradientButton
              type="button"
              size="xs"
              color="teal"
              onclick={onNewCustomDevice}
            >
              <Icon path={icons.mdiPlus} size={0.8} class="mr-1" />
              {$_("Network.NewCustomModel")}
            </GradientButton>
            {#if isCustomDeviceSelected}
              <GradientButton
                type="button"
                size="xs"
                color="purple"
                onclick={onEditCustomDevice}
              >
                <Icon path={icons.mdiPencil} size={0.8} class="mr-1" />
                {$_("Network.EditCustomModel")}
              </GradientButton>
            {/if}
          </div>
          {#if deviceStatusMsg}
            <div class="text-xs text-emerald-600 dark:text-emerald-400">{deviceStatusMsg}</div>
          {/if}
          {#if deviceStatusErr}
            <div class="text-xs text-red-600 dark:text-red-400">{deviceStatusErr}</div>
          {/if}
        {/if}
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
                  bind:value={network.SnmpMode}
                  placeholder={$_("Node.SelectSnmpMode")}
                  classes={{ select: "h-9 py-1 text-xs" }}
                />
              </Label>
              {#if network.SnmpMode == "v1" || network.SnmpMode == "v2c"}
                <Label class="space-y-1.5 text-xs md:col-span-2">
                  <span>SNMP Community</span>
                  <Input
                    class="h-9 text-xs"
                    bind:value={network.Community}
                    placeholder="public"
                    size="sm"
                  />
                </Label>
              {:else}
                <Label class="space-y-1.5 text-xs">
                  <span>{$_("Node.SnmpUser")}</span>
                  <Input class="h-9 text-xs" bind:value={network.User} autocomplete="off" size="sm" />
                </Label>
                <Label class="space-y-1.5 text-xs">
                  <span>{$_("Node.SnmpPassword")}</span>
                  <div class="relative">
                    <Input
                      class="h-9 text-xs pr-8"
                      type={showSnmpPassword ? "text" : "password"}
                      bind:value={network.Password}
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
                <Input class="h-9 text-xs" type="number" min="0" max="65535" bind:value={network.SnmpPort} placeholder="161" size="sm" />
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
                <Input class="h-9 text-xs" bind:value={network.SSHUser} autocomplete="off" size="sm" />
              </Label>
              <Label class="space-y-1.5 text-xs">
                <span>{$_("Node.SSHPassword")}</span>
                <div class="relative">
                  <Input
                    class="h-9 text-xs pr-8"
                    type={showSshPassword ? "text" : "password"}
                    bind:value={network.SSHPassword}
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
                <Input class="h-9 text-xs" bind:value={network.PublicKey} size="sm" />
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
                <Input class="h-9 text-xs" bind:value={network.GNMIPort} placeholder="6030" size="sm" />
              </Label>
              <Label class="space-y-1.5 text-xs">
                <span>{$_("Node.GNMIEncoding")}</span>
                <Select
                  items={gnmiEncodingOptions}
                  bind:value={network.GNMIEncoding}
                  classes={{ select: "h-9 py-1 text-xs" }}
                />
              </Label>
              <Label class="space-y-1.5 text-xs">
                <span>{$_("Node.GNMIUser")}</span>
                <Input class="h-9 text-xs" bind:value={network.GNMIUser} autocomplete="off" size="sm" />
              </Label>
              <Label class="space-y-1.5 text-xs">
                <span>{$_("Node.GNMIPassword")}</span>
                <div class="relative">
                  <Input
                    class="h-9 text-xs pr-8"
                    type={showGnmiPassword ? "text" : "password"}
                    bind:value={network.GNMIPassword}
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

<DeviceCalibrationModal
  bind:show={showCalibration}
  deviceDef={editingDeviceDef}
  networkPorts={network?.Ports || []}
  on:saved={onCalibrationSaved}
/>
