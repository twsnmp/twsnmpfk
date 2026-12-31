<script lang="ts">
  import {
    Modal,
    Tabs,
    TabItem,
    Checkbox,
    Label,
    Input,
    Select,
    GradientButton,
    Alert,
    Range,
    Spinner,
    Textarea,
    Button,
    Badge,
  } from "flowbite-svelte";
  import { createEventDispatcher } from "svelte";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import type { datastore } from "wailsjs/go/models";
  import {
    snmpModeList,
    getTableLang,
    getStateIcon,
    getStateColor,
    setIconToList,
    deleteIconFromList,
  } from "./common";
  import {
    GetMapConf,
    UpdateMapConf,
    GetNotifyConf,
    UpdateNotifyConf,
    TestNotifyConf,
    TestWebhook,
    GetAIConf,
    UpdateAIConf,
    GetMIBModules,
    GetMIBTree,
    GetLocConf,
    UpdateLocConf,
    GetIcons,
    UpdateIcon,
    DeleteIcon,
    SelectAudioFile,
    GetAudio,
    GetSshdPublicKeys,
    SaveSshdPublicKeys,
    InitMySSHKey,
    GetMySSHPublicKey,
    ImportIcon,
    ExportIcons,
    ImportV4Map,
    GetMapElementCounts,
    ClearMapElements,
    HasValidNotifyOAuth2Token,
    GetNotifyOAuth2Token,
    GetNotifyOAuth2Info,
    GetLocalModels,
    GetAIHardwareStatus,
    GetDeviceCatalog,
    DeleteUserDeviceModel,
  } from "../../wailsjs/go/main/App";
  import { refreshDeviceCatalog } from "./map";
  import DeviceCalibrationModal from "./DeviceCalibrationModal.svelte";
  import LogMigrationDialog from "./LogMigrationDialog.svelte";
  import ModelManagerDialog from "./ModelManagerDialog.svelte";
  import { _ } from "svelte-i18n";
  import { currentLang, changeLang } from "../i18n/i18n";
  import DataTable from "datatables.net-dt";
  import "datatables.net-select-dt";
  import MibTree from "./MIBTree.svelte";
  import CodeJar from "./CodeJar.svelte";
  import Help from "./Help.svelte";
  import Prism from "prismjs";
  import { copyText } from "svelte-copy";

  const highlight = (code: string, syntax: string | undefined): string => {
    if (!syntax) {
      return "";
    }
    return Prism.highlight(code, Prism.languages[syntax], syntax);
  };

  export let show: boolean = false;
  let helpPage: any = undefined;
  let showHelp = false;
  let mapConf: any = undefined;

  let notifyConf: any = undefined;
  let notifyHasValidToken = false;
  let notifyOAuth2Info: any = {RedirectURL:""};
  let notifyOAuth2TokenInfo  = "";
  let savedProvider = "";
  let showTestError: boolean = false;
  let showWebhookTestError: boolean = false;
  let showTestOk: boolean = false;
  let showWebhookTestOk: boolean = false;
  let notifyError = "";

  let locConf: any = undefined;
  let showLocStyleError = false;

  let showSSHPublicKey = false;
  let sshHostPublicKey = "";
  let sshMyPublicKey = "";

  let showMigrationDialog = false;

  let deviceModels: any[] = [];
  let deviceModelErr = "";
  let showDeviceEditor = false;
  let editingDeviceModel: any = undefined;
  let confirmDeleteDeviceId = "";

  const loadDeviceModels = async () => {
    deviceModelErr = "";
    confirmDeleteDeviceId = "";
    try {
      deviceModels = (await GetDeviceCatalog()) || [];
    } catch (e: any) {
      deviceModelErr = String(e || "failed to load device catalog");
    }
  };

  const onAddCustomDeviceModel = () => {
    editingDeviceModel = undefined;
    showDeviceEditor = true;
  };

  const onEditCustomDeviceModel = (m: any) => {
    if (!m || m.source !== "user") return;
    editingDeviceModel = m;
    showDeviceEditor = true;
  };

  const onDeleteCustomDeviceModel = async (id: string) => {
    deviceModelErr = "";
    confirmDeleteDeviceId = "";
    const err = await DeleteUserDeviceModel(id);
    if (err) {
      deviceModelErr = err;
      return;
    }
    await loadDeviceModels();
    await refreshDeviceCatalog(id);
  };

  const onDeviceModelSaved = async (e: CustomEvent) => {
    await loadDeviceModels();
    await refreshDeviceCatalog(e?.detail?.id || undefined);
  };

  const CLEAR_CONFIRM_PHRASE = "CLEAR MAP";
  let showDangerZone = false;
  let showClearModal = false;
  let clearLoadingCounts = false;
  let clearSubmitting = false;
  let clearPhrase = "";
  let clearAckChecked = false;
  let clearPollingLogs = true;
  let clearCounts = {
    Nodes: 0,
    Networks: 0,
    DrawItems: 0,
    Lines: 0,
    Pollings: 0,
  };
  let clearMapSuccessMsg = "";
  let clearMapErrorMsg = "";

  $: canExecuteClear =
    !clearSubmitting &&
    clearAckChecked &&
    clearPhrase.trim() === CLEAR_CONFIRM_PHRASE;

  const openClearMapModal = async () => {
    clearPhrase = "";
    clearAckChecked = false;
    clearPollingLogs = true;
    clearMapErrorMsg = "";
    showClearModal = true;
    clearLoadingCounts = true;
    try {
      const counts = await GetMapElementCounts();
      if (counts) {
        clearCounts = counts;
      }
    } catch {
      // Keep default counts if fetch fails
    } finally {
      clearLoadingCounts = false;
    }
  };

  const handleExecuteClearMap = async () => {
    if (!canExecuteClear) return;
    clearSubmitting = true;
    clearMapErrorMsg = "";
    clearMapSuccessMsg = "";
    try {
      const resp = await ClearMapElements(clearPhrase.trim(), clearPollingLogs);
      showClearModal = false;
      clearPhrase = "";
      clearAckChecked = false;
      const d = resp.Deleted;
      clearMapSuccessMsg = $_("Config.ClearMapSuccess", {
        values: {
          nodes: d.Nodes,
          networks: d.Networks,
          items: d.DrawItems,
          lines: d.Lines,
          pollings: d.Pollings,
        },
      });
    } catch (e: any) {
      clearMapErrorMsg = `${$_("Config.ClearMapFailed")}: ${e?.message || e}`;
    } finally {
      clearSubmitting = false;
    }
  };

  const onMigrationDone = async () => {
    showMigrationDialog = false;
    mapConf = await GetMapConf();
    if (mapConf) {
      mapConf = { ...mapConf, LogFormat: "parquet" };
    }
  };

  const dispatch = createEventDispatcher();

  const onOpen = async () => {
    showDangerZone = false;
    clearMapSuccessMsg = "";
    clearMapErrorMsg = "";
    mapConf = await GetMapConf();
    notifyConf = await GetNotifyConf();
    savedProvider = notifyConf.Provider;
    notifyHasValidToken = await HasValidNotifyOAuth2Token(notifyConf);
    notifyOAuth2Info = await GetNotifyOAuth2Info();
    notifyOAuth2TokenInfo = "";
    if (notifyOAuth2Info.HasAccessToken) {
      notifyOAuth2TokenInfo = $_('Config.AccessToken') + notifyOAuth2Info.Expiry + " ";
    }
    if (notifyOAuth2Info.HasRefreshToken) {
     notifyOAuth2TokenInfo += $_('Config.RefreshToken')
    }
    aiConf = await GetAIConf();
    locConf = await GetLocConf();
    sshHostPublicKey = await GetSshdPublicKeys();
    sshMyPublicKey = await GetMySSHPublicKey();
    await loadLocalAIInfo();
  };

  const close = () => {
    show = false;
  };

  const saveMapConf = async () => {
    mapConf.PollInt *= 1;
    mapConf.Timeout *= 1;
    mapConf.Retry *= 1;
    mapConf.LogDays *= 1;
    mapConf.OTelRetention *= 1;
    mapConf.IconSize *= 1;
    mapConf.MapSize *= 1;
    const r = await UpdateMapConf(mapConf);
    close();
  };
  const mapSizeList = [
    { name: "Auto", value: 0 },
    { name: "2894x4093 A4P", value: 1 },
    { name: "4093x2894 A4L", value: 2 },
  ];
  const languageList = [
    { name: "日本語", value: "ja" },
    { name: "English", value: "en" },
  ];
  let selectedLang = $currentLang;
  $: selectedLang = $currentLang;
  const notifyLevelList = [
    { name: $_("Config.None"), value: "none" },
    { name: $_("Config.Warn"), value: "warn" },
    { name: $_("Config.Low"), value: "low" },
    { name: $_("Config.High"), value: "high" },
  ];

  const smtpProviderList = [
    { name: "", value: "smtp" },
    { name: "Google", value: "google" },
    { name: "Microsoft", value: "microsoft" },
    { name: $_("Config.MSCustom"), value: "mscustom" },
  ];

  const saveNotifyConf = async () => {
    notifyError = "";
    notifyConf.Interval *= 1;
    await UpdateNotifyConf(notifyConf);
    savedProvider = notifyConf.Provider;
    close();
  };
  let notifyBusy = false;
  const testMail = async () => {
    notifyError = "";
    showTestError = false;
    showTestOk = false;
    notifyBusy = true;
    notifyConf.Interval *= 1;
    const ok = await TestNotifyConf(notifyConf);
    showTestError = !ok;
    showTestOk = ok;
    notifyBusy = false;
  };

  const testWebhook = async () => {
    notifyBusy = true;
    showWebhookTestError = false;
    showWebhookTestOk = false;
    notifyConf.Interval *= 1;
    const ok = await TestWebhook(notifyConf);
    showWebhookTestError = !ok;
    showWebhookTestOk = ok;
    notifyBusy = false;
  };

  const changeProvider = async () => {
    notifyHasValidToken = await HasValidNotifyOAuth2Token(notifyConf);
  }
 
  const getOAuth2Token = async () => {
    showTestError = false;
    showTestOk = false;
    showWebhookTestError = false;
    showWebhookTestOk = false;
    notifyError = "";
    notifyBusy = true;
    notifyError = await GetNotifyOAuth2Token()
    notifyHasValidToken = await HasValidNotifyOAuth2Token(notifyConf);
    notifyBusy = false;
  }

  let showAudioError = false;
  const selectBeep = async (h: any) => {
    showAudioError = false;
    const p = await SelectAudioFile(
      h ? $_("Config.SelectAudioHigh") : $_("Config.SelectAudioLow")
    );
    if (p == "") {
      return;
    }
    const s = await GetAudio(p);
    if (s == "") {
      showAudioError = true;
      return;
    }
    if (h) {
      notifyConf.BeepHigh = s;
    } else {
      notifyConf.BeepLow = s;
    }
  };

  const deleteBeep = (h: any) => {
    if (h) {
      notifyConf.BeepHigh = "";
    } else {
      notifyConf.BeepLow = "";
    }
  };

  let aiConf: any = undefined;

  const aiLevelList = [
    { name: $_("Config.AILevel0"), value: 0 },
    { name: $_("Config.AILivel110"), value: 110.8 },
    { name: $_("Config.AILevel106"), value: 106.1 },
    { name: $_("Config.AILevel101"), value: 101.9 },
    { name: $_("Config.AILevel97"), value: 97.5 },
    { name: $_("Config.AILevel92"), value: 92.6 },
    { name: $_("Config.AILevel86"), value: 86.8 },
    { name: $_("Config.AILevel80"), value: 80.8 },
    { name: $_("Config.AILevel73"), value: 73.2 },
    { name: $_("Config.AILevel62"), value: 62.8 },
  ];

  const saveAIConf = async () => {
    aiConf.HighThreshold *= 1;
    aiConf.LowThreshold *= 1;
    aiConf.WarnThreshold *= 1;
    await UpdateAIConf(aiConf);
    close();
  };

  let showMIBTree = false;
  let mibTree: any = {
    oid: ".1",
    name: ".iso",
    MIBInfo: null,
    children: undefined,
  };

  const renderType = (d: any, t: string, r: any) => {
    if (t == "sort") {
      return d;
    }
    const state = r.Error ? "high" : "info";
    const name = d == "int" ? $_("Config.IntMIB") : $_("Config.ExeMIB");
    return (
      `<span class="mdi ` +
      getStateIcon(state) +
      ` text-xs" style="color:` +
      getStateColor(state) +
      `;"></span><span class="ml-2">` +
      name +
      `</span>`
    );
  };

  const showMIBModules = async () => {
    if (!mibTree.children) {
      mibTree.children = await GetMIBTree();
    }
    const mibModules = await GetMIBModules();
    new DataTable("#mibModuleTable", {
      data: mibModules,
      pageLength: window.innerHeight > 1000 ? 25 : 10,
      language: getTableLang(),
      stateSave: true,
      order: [[3, "asc"]],
      columns: [
        {
          title: $_("Config.MIBType"),
          data: "Type",
          width: "10%",
          render: renderType,
        },
        { title: $_("Config.MIBName"), data: "Name", width: "30%" },
        { title: $_("Config.MIBFile"), data: "File", width: "30%" },
        { title: $_("Config.MIBError"), data: "Error", width: "30%" },
      ],
    });
  };

  const locStylePresets = [
    {
      key: "LocStyleNone",
      style: "",
    },
    {
      key: "LocStyleGSIPale",
      style: JSON.stringify(
        {
          version: 8,
          sources: {
            "gsi-pale": {
              type: "raster",
              tiles: [
                "https://cyberjapandata.gsi.go.jp/xyz/pale/{z}/{x}/{y}.png",
              ],
              tileSize: 256,
              attribution: "国土地理院 (地理院タイル 淡色地図)",
            },
          },
          layers: [
            {
              id: "gsi-pale",
              type: "raster",
              source: "gsi-pale",
              minzoom: 2,
              maxzoom: 18,
            },
          ],
        },
        null,
        2
      ),
    },
    {
      key: "LocStyleCartoDark",
      style: JSON.stringify(
        {
          version: 8,
          sources: {
            "carto-dark": {
              type: "raster",
              tiles: [
                "https://a.basemaps.cartocdn.com/rastertiles/dark_all/{z}/{x}/{y}.png",
                "https://b.basemaps.cartocdn.com/rastertiles/dark_all/{z}/{x}/{y}.png",
                "https://c.basemaps.cartocdn.com/rastertiles/dark_all/{z}/{x}/{y}.png",
              ],
              tileSize: 256,
              attribution: "© OpenStreetMap contributors, © CARTO",
            },
          },
          layers: [
            {
              id: "carto-dark",
              type: "raster",
              source: "carto-dark",
              minzoom: 0,
              maxzoom: 19,
            },
          ],
        },
        null,
        2
      ),
    },
    {
      key: "LocStyleOSMBright",
      style: "https://tile.openstreetmap.jp/styles/osm-bright-ja/style.json",
    },
    {
      key: "LocStyleMieruneMono",
      style: JSON.stringify(
        {
          version: 8,
          sources: {
            MIERUNEMAP: {
              type: "raster",
              tiles: [
                "https://tile.mierune.co.jp/mierune_mono/{z}/{x}/{y}.png",
              ],
              tileSize: 256,
              attribution:
                "Maptiles by MIERUNE, under CC BY. Data by OpenStreetMap contributors, under ODbL.",
            },
          },
          layers: [
            {
              id: "MIERUNEMAP",
              type: "raster",
              source: "MIERUNEMAP",
              minzoom: 0,
              maxzoom: 18,
            },
          ],
        },
        null,
        2
      ),
    },
    {
      key: "LocStyleGSIStd",
      style: JSON.stringify(
        {
          version: 8,
          sources: {
            "gsi-std": {
              type: "raster",
              tiles: [
                "https://cyberjapandata.gsi.go.jp/xyz/std/{z}/{x}/{y}.png",
              ],
              tileSize: 256,
              attribution: "国土地理院 (地理院タイル 標準地図)",
            },
          },
          layers: [
            {
              id: "gsi-std",
              type: "raster",
              source: "gsi-std",
              minzoom: 2,
              maxzoom: 18,
            },
          ],
        },
        null,
        2
      ),
    },
    {
      key: "LocStyleGSIPhoto",
      style: JSON.stringify(
        {
          version: 8,
          sources: {
            "gsi-photo": {
              type: "raster",
              tiles: [
                "https://cyberjapandata.gsi.go.jp/xyz/seamlessphoto/{z}/{x}/{y}.jpg",
              ],
              tileSize: 256,
              attribution: "国土地理院 (地理院タイル 写真)",
            },
          },
          layers: [
            {
              id: "gsi-photo",
              type: "raster",
              source: "gsi-photo",
              minzoom: 2,
              maxzoom: 18,
            },
          ],
        },
        null,
        2
      ),
    },
    {
      key: "LocStyleCartoLight",
      style: JSON.stringify(
        {
          version: 8,
          sources: {
            "carto-light": {
              type: "raster",
              tiles: [
                "https://a.basemaps.cartocdn.com/rastertiles/light_all/{z}/{x}/{y}.png",
                "https://b.basemaps.cartocdn.com/rastertiles/light_all/{z}/{x}/{y}.png",
                "https://c.basemaps.cartocdn.com/rastertiles/light_all/{z}/{x}/{y}.png",
              ],
              tileSize: 256,
              attribution: "© OpenStreetMap contributors, © CARTO",
            },
          },
          layers: [
            {
              id: "carto-light",
              type: "raster",
              source: "carto-light",
              minzoom: 0,
              maxzoom: 19,
            },
          ],
        },
        null,
        2
      ),
    },
    {
      key: "LocStyleOSMStd",
      style: JSON.stringify(
        {
          version: 8,
          sources: {
            osm: {
              type: "raster",
              tiles: [
                "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
              ],
              tileSize: 256,
              attribution: "© OpenStreetMap contributors",
            },
          },
          layers: [
            {
              id: "osm",
              type: "raster",
              source: "osm",
              minzoom: 0,
              maxzoom: 19,
            },
          ],
        },
        null,
        2
      ),
    },
  ];

  let locStylePresetList: { name: string; value: string }[] = [];
  $: {
    locStylePresetList = locStylePresets.map((p, i) => ({
      name: $_(`Config.${p.key}`),
      value: i.toString(),
    }));
  }
  let selectedLocPreset = "";

  const baseIconSizes = [16, 24, 32, 48, 64];
  let iconSizeList: { name: string; value: number }[] = [];
  $: {
    iconSizeList = [
      { name: $_("Config.IconSizeXS"), value: 16 },
      { name: $_("Config.IconSizeS"), value: 24 },
      { name: $_("Config.IconSizeM"), value: 32 },
      { name: $_("Config.IconSizeL"), value: 48 },
      { name: $_("Config.IconSizeXL"), value: 64 },
    ];
    if (locConf && locConf.IconSize && !baseIconSizes.includes(Number(locConf.IconSize))) {
      iconSizeList.push({
        name: `${locConf.IconSize} px`,
        value: Number(locConf.IconSize),
      });
      iconSizeList.sort((a, b) => a.value - b.value);
    }
  }

  const saveLocConf = async () => {
    showLocStyleError = false;
    locConf.Style = (locConf.Style || "").trim();
    if (locConf.Style.startsWith("{")) {
      try {
        const s = JSON.parse(locConf.Style);
      } catch (e) {
        showLocStyleError = true;
        return;
      }
    }
    locConf.Zoom *= 1;
    locConf.IconSize *= 1;
    await UpdateLocConf(locConf);
    close();
  };

  let icon: datastore.IconEnt = {
    Name: "",
    Icon: "",
    Code: 0,
  };
  let iconTable: any = undefined;
  let showEditIcon = false;
  let selectedIcon = 0;
  let iconList: any = [];
  let iconListOrg: any = [];
  let disableIconSelect = false;
  const iconCodeMap = new Map();

  const showIconList = async () => {
    if (iconListOrg.length < 1) {
      makeIconList();
      filterIconList();
    }
    if (iconTable && DataTable.isDataTable("#iconTable")) {
      iconTable.off("select");
      iconTable.off("deselect");
      iconTable.destroy();
      iconTable = undefined;
    }
    selectedIcon = 0;
    iconTable = new DataTable("#iconTable", {
      destroy: true,
      stateSave: true,
      order: [[1, "asc"]],
      pageLength: window.innerHeight > 1000 ? 25 : 10,
      columns: [
        {
          title: $_("Config.Icon"),
          data: "Icon",
          width: "20%",
          render: (i) => `<span class="mdi ${i} text-2xl"></span>`,
        },
        { title: $_("Config.Name"), data: "Name", width: "50%" },
        { title: $_("Config.Code"), data: "Code", width: "30%" },
      ],
      data: await GetIcons(),
      language: getTableLang(),
      select: {
        style: "multi+shift",
      },
    });
    iconTable.on("select", () => {
      if (!iconTable) return;
      selectedIcon = iconTable.rows({ selected: true }).count();
    });
    iconTable.on("deselect", () => {
      if (!iconTable) return;
      selectedIcon = iconTable.rows({ selected: true }).count();
    });
    selectedIcon = iconTable.rows({ selected: true }).count();
  };

  const addIcon = () => {
    icon = {
      Name: "",
      Icon: "",
      Code: 0,
    };
    disableIconSelect = false;
    showEditIcon = true;
  };
  const editIcon = () => {
    const selected = iconTable.rows({ selected: true }).data();
    if (selected.length != 1) {
      return;
    }
    icon = selected[0];
    disableIconSelect = true;
    showEditIcon = true;
  };

  const delIcon = async () => {
    const selected = iconTable.rows({ selected: true }).data();
    if (selected.length < 1) {
      return;
    }
    for(const e of selected.toArray()) {
      await DeleteIcon(e.Icon);
      deleteIconFromList(e.Icon);
    }
    showIconList();
  };

  let hasIconTextError = false;
  const saveIocn = async () => {
    hasIconTextError = !icon.Name;
    if (icon && icon.Icon && icon.Name) {
      icon.Code = iconCodeMap.get(icon.Icon);
      if (icon.Code) {
        await UpdateIcon(icon);
        setIconToList(icon);
        showEditIcon = false;
        showIconList();
        return;
      }
    }
  };

  const makeIconList = () => {
    iconListOrg = [];
    iconCodeMap.clear();
    const re = /mdi-[^:]+/;
    for (const ss of document.styleSheets) {
      if (!ss || !ss.cssRules) {
        continue;
      }
      for (const cr of ss.cssRules) {
        const e = cr as CSSStyleRule;
        if (
          e &&
          e.selectorText &&
          e.selectorText.includes("::before") &&
          e.style &&
          e.style.content
        ) {
          const m = e.selectorText.match(re);
          if (m) {
            const code =
              e.style.content && e.style.content.length > 2
                ? e.style.content.codePointAt(1)
                : 0;
            if (code !== 0) {
              iconListOrg.push({
                name: m[0],
                value: m[0],
              });
              iconCodeMap.set(m[0], code);
            }
          }
        }
      }
    }
  };

  const saveSSHPublicKey = async () => {
    await SaveSshdPublicKeys(sshHostPublicKey);
    showSSHPublicKey = false;
  };

  let copied = false;

  const copyMySSHPublicKey = async () => {
    await copyText(sshMyPublicKey);
    copied = true;
    setTimeout(() => {
      copied = false;
    }, 2000);
  };

  const refreshMySSHPublicKey = async () => {
    await InitMySSHKey();
    sshMyPublicKey = await GetMySSHPublicKey();
  };

  const mcpTransportList = [
    { name: "OFF", value: "off" },
    { name: "SSE", value: "sse" },
    { name: "Streamable HTTP", value: "stream" },
  ];
  const copyMCPToken = async () => {
    if (!mapConf.MCPToken) {
      return;
    }
    await copyText(mapConf.MCPToken);
    copied = true;
    setTimeout(() => {
      copied = false;
    }, 2000);
  };
  const  generateMCPToken = () => {
    const characters = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789';
    let result = '';
    const charactersLength = characters.length;
    for (let i = 0; i < 25; i++) {
      result += characters.charAt(Math.floor(Math.random() * charactersLength));
    }
    return result;
  };

  const refreshMCPToken =  () => {
    mapConf.MCPToken = generateMCPToken();
  };

  let showModelManager = false;
  let localModels: any[] = [];
  let hardwareStatus: any = null;

  const loadLocalAIInfo = async () => {
    try {
      localModels = (await GetLocalModels()) || [];
      hardwareStatus = await GetAIHardwareStatus();
      if (mapConf.LLMProvider === 'tensai') {
        if (localModels.length > 0 && (!mapConf.LLMModel || !localModels.some((m) => m.name === mapConf.LLMModel))) {
          mapConf.LLMModel = localModels[0].name;
        }
      }
    } catch (e) {
      console.error(e);
    }
  };

  const llmProvidertList = [
    { name: $_('Config.LLMProviderNone'), value: 'none' },
    { name: 'tensai (Local LLM)', value: 'tensai' },
    { name: 'ollama', value: 'ollama' },
    { name: 'Open AI', value: 'openai' },
    { name: 'Google(Gemini)', value: 'gemini' },
    { name: 'Anthropic(Claude)', value: 'anthropic' },
  ];
 
  let iconImportError : string = "";

  const importIcons = async () => {
    const codeList : datastore.IconEnt[] = [];
    iconCodeMap.forEach((v,k)=>{
      codeList.push({
        Name: "",
        Code: v,
        Icon: k,
      })
    });
    const r = await ImportIcon(codeList);
    if (!r) {
      iconImportError = $_('Config.IconImportError');
      return
    }
    if (r.Errors && r.Errors.length > 0) {
      iconImportError = $_('Config.IconNotFound') + r.Errors.join(",");
      return
    }
    for(const icon of r.Icons) {
      setIconToList(icon);
    }
    await showIconList();
  };

  const exportIcons = async () => {
    await ExportIcons();
  }

  let filterIcon : string = "";

  const filterIconList = () => {
    iconList = [];
    for(const icon of iconListOrg) {
      if(!filterIcon || icon.value.includes(filterIcon)) {
        iconList.push(icon);
      }
    }
  }

  const importMap = async () => {
    const r = await ImportV4Map();
    if (r) {
      close();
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
  class="w-full h-[88vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  {#if !locConf}
    <div class="flex-1 min-h-0 flex items-center justify-center"><Spinner size="16" /></div>
  {:else}
    <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
    <Tabs
      style="underline"
      class="shrink-0"
      classes={{
        divider: "shrink-0",
        content: "flex-1 min-h-0 flex flex-col overflow-hidden p-2 pt-3 bg-transparent mt-0",
      }}
    >
      <TabItem>
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiCog} size={1} />
          {$_("Config.Map")}
        </div>
      {/snippet}
        <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
          <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 flex flex-col gap-2">
          <!-- 行1: マップ名 / 言語 / マップサイズ / アイコンサイズ -->
          <div class="grid gap-2 grid-cols-6">
            <Label class="col-span-2 space-y-1 text-xs">
              <span>{$_("Config.MapName")}</span>
              <Input
                class="h-8"
                bind:value={mapConf.MapName}
                placeholder={$_("Config.MapName")}
                required
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs">
              <span>{$_("Config.Language")}</span>
              <Select
                items={languageList}
                bind:value={selectedLang}
                size="sm"
                onchange={() => {
                  if (selectedLang !== $currentLang) {
                    changeLang(selectedLang);
                  }
                }}
              />
            </Label>
            <Label class="space-y-1 text-xs">
              {$_("Config.MapSize")}
              <Select
                items={mapSizeList}
                bind:value={mapConf.MapSize}
                placeholder={$_("Config.SelectMapSize")}
                size="sm"
              />
            </Label>
            <Label class="col-span-2 space-y-1 text-xs">
              {$_("Config.IconSize")}
              <Range size="sm" min="1" max="5" bind:value={mapConf.IconSize} />
            </Label>
          </div>
          <!-- 行2: ポーリング設定 + OTel設定を1行に -->
          <div class="grid gap-2 md:grid-cols-6">
            <Label class="space-y-1 text-xs">
              <span>{$_("Config.PollingIntSec")}</span>
              <Input
                class="h-8 text-right"
                type="number"
                min={5}
                max={3600 * 24}
                step={1}
                bind:value={mapConf.PollInt}
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs">
              <span>{$_("Config.TimeoutSec")}</span>
              <Input
                class="h-8 text-right"
                type="number"
                min={1}
                max={120}
                step={1}
                bind:value={mapConf.Timeout}
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs">
              <span>{$_("Config.Retry")}</span>
              <Input
                class="h-8 text-right"
                type="number"
                min={0}
                max={100}
                step={1}
                bind:value={mapConf.Retry}
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs">
              <span>{$_("Config.LogDays")}</span>
              <Input
                class="h-8 text-right"
                type="number"
                min={1}
                max={365 * 5}
                step={1}
                bind:value={mapConf.LogDays}
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs">
              <span>{$_("Config.OTelRetention")}</span>
              <Input
                class="h-8 text-right"
                type="number"
                min={1}
                max={24 * 30}
                step={1}
                bind:value={mapConf.OTelRetention}
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs">
              <span>{$_("Config.OTelFrom")}</span>
              <Input class="h-8" bind:value={mapConf.OTelFrom} size="sm" />
            </Label>
          </div>
          <!-- 行3: MCP設定 -->
          <div class="grid gap-2 md:grid-cols-5">
            <Label class="space-y-1 text-xs">
              <span>{$_("Config.MCPTransport")}</span>
              <Select
                items={mcpTransportList}
                bind:value={mapConf.MCPTransport}
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs">
              <span>{$_("Config.MCPEndpoint")}</span>
              <Input
                class="h-8"
                bind:value={mapConf.MCPEndpoint}
                placeholder="127.0.0.1:8089"
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs">
              <span>{$_('Config.MCPFrom')}</span>
              <Input
                class="h-8"
                bind:value={mapConf.MCPFrom}
                placeholder="127.0.0.1"
                size="sm"
              />
            </Label>
            <Label class="space-y-1 text-xs">
              <span>{$_('Config.MCPToken')}</span>
              <Input
                class="h-8"
                bind:value={mapConf.MCPToken}
                size="sm"
              />
            </Label>
            <div class="mt-4 flex items-center gap-1">
              <Button
                color="alternative"
                type="button"
                class="!p-2"
                onclick={copyMCPToken}
                size="xs"
              >
                {#if copied}
                  <Icon path={icons.mdiCheck} size={1} />
                {:else}
                  <Icon path={icons.mdiContentCopy} size={1} />
                {/if}
              </Button>
              <Button
                color="red"
                type="button"
                class="!p-2"
                onclick={refreshMCPToken}
                size="xs"
              >
                <Icon path={icons.mdiRefresh} size={1} />
              </Button>
            </div>
          </div>
          <!-- 行4: LLM設定 -->
          <div class="grid gap-2 md:grid-cols-4">
            <Label class="space-y-1 text-xs">
              <span>{$_('Config.LLMProvider')}</span>
              <Select
                items={llmProvidertList}
                bind:value={mapConf.LLMProvider}
                onchange={() => { if (mapConf.LLMProvider === 'tensai') loadLocalAIInfo(); }}
                size="sm"
              />
            </Label>
            {#if mapConf.LLMProvider === 'tensai'}
              <Label class="space-y-1 text-xs md:col-span-2">
                <span>{$_('Config.LLMModelSelect')}</span>
                {#if localModels.length > 0}
                  <Select
                    items={localModels.map((m) => ({ value: m.name, name: `${m.name} (${m.size_human})` }))}
                    bind:value={mapConf.LLMModel}
                    size="sm"
                  />
                {:else}
                  <Button
                    size="xs"
                    color="yellow"
                    class="w-full h-8"
                    onclick={() => (showModelManager = true)}
                  >
                    {$_('Config.LLMNoLocalModel')}
                  </Button>
                {/if}
              </Label>
              <div class="space-y-1 text-xs flex flex-col justify-end">
                <Button
                  size="xs"
                  color="blue"
                  class="h-8 flex items-center justify-center gap-1"
                  onclick={() => (showModelManager = true)}
                >
                  <Icon path={icons.mdiChip} size={0.8} />
                  <span>{$_('Config.LLMManageModels')}</span>
                </Button>
              </div>
            {:else if mapConf.LLMProvider && mapConf.LLMProvider !== 'none'}
              <Label class="space-y-1 text-xs">
                <span>LLM URL</span>
                <Input
                  class="h-8"
                  bind:value={mapConf.LLMBaseURL}
                  placeholder="http://127.0.0.1:11434"
                  size="sm"
                />
              </Label>
              <Label class="space-y-1 text-xs">
                <span>{$_('Config.LLMAPIKey')}</span>
                <Input
                  class="h-8"
                  type="password"
                  bind:value={mapConf.LLMAPIKey}
                  size="sm"
                />
              </Label>
              <Label class="space-y-1 text-xs">
                <span>{$_('Config.LLMModel')}</span>
                <Input
                  class="h-8"
                  bind:value={mapConf.LLMModel}
                  size="sm"
                />
              </Label>
            {/if}
          </div>
          {#if mapConf.LLMProvider === 'tensai' && hardwareStatus}
            <div class="flex items-center gap-2 px-2 py-1 bg-gray-50 dark:bg-gray-800 rounded border dark:border-gray-700 text-xs">
              <span class="font-medium text-gray-700 dark:text-gray-300">{$_('Config.LLMAcceleration')}:</span>
              {#if hardwareStatus.acceleration === 'GPU'}
                <Badge color="green">GPU</Badge>
              {:else if hardwareStatus.acceleration && hardwareStatus.acceleration.includes('SIMD')}
                <Badge color="blue">SIMD</Badge>
              {:else}
                <Badge color="gray">CPU</Badge>
              {/if}
              <span class="text-gray-500 dark:text-gray-400">{hardwareStatus.detail}</span>
            </div>
          {/if}
          <!-- 行5: SNMPモード -->
          <div class="grid gap-2 md:grid-cols-3">
            <Label class="space-y-1 text-xs">
              <span>{$_("Config.SNMPMode")}</span>
              <Select
                items={snmpModeList}
                bind:value={mapConf.SnmpMode}
                placeholder={$_("Config.SelectSnmpMode")}
                size="sm"
              />
            </Label>
            {#if mapConf.SnmpMode == "v1" || mapConf.SnmpMode == "v2c"}
              <Label class="space-y-1 text-xs">
                <span>SNMP Community</span>
                <Input
                  class="h-8"
                  bind:value={mapConf.Community}
                  placeholder="public"
                  size="sm"
                />
              </Label>
            {:else}
              <Label class="space-y-1 text-xs">
                <span>{$_("Config.SnmpUser")}</span>
                <Input
                  class="h-8"
                  bind:value={mapConf.SnmpUser}
                  placeholder="snmp user"
                  size="sm"
                />
              </Label>
              <Label class="space-y-1 text-xs">
                <span>{$_("Config.SnmpPassword")}</span>
                <Input
                  class="h-8"
                  type="password"
                  bind:value={mapConf.SnmpPassword}
                  placeholder="•••••"
                  size="sm"
                />
              </Label>
            {/if}
          </div>
          <!-- 行6: サービス有効/無効チェックボックス -->
          <div class="flex flex-wrap gap-x-4 gap-y-1">
            <div class="whitespace-nowrap"><Checkbox bind:checked={mapConf.EnableSyslogd}>Syslog</Checkbox></div>
            <div class="whitespace-nowrap"><Checkbox bind:checked={mapConf.EnableNetflowd}>NetFlow</Checkbox></div>
            <div class="whitespace-nowrap"><Checkbox bind:checked={mapConf.EnableSFlowd}>sFlow</Checkbox></div>
            <div class="whitespace-nowrap"><Checkbox bind:checked={mapConf.EnableTrapd}>SNMP TRAP</Checkbox></div>
            <div class="whitespace-nowrap"><Checkbox bind:checked={mapConf.EnableArpWatch}>ARP Watch</Checkbox></div>
            <div class="whitespace-nowrap"><Checkbox bind:checked={mapConf.EnableSshd}>SSH Sever</Checkbox></div>
            <div class="whitespace-nowrap"><Checkbox bind:checked={mapConf.EnableTcpd}>TCP Sever</Checkbox></div>
            <div class="whitespace-nowrap"><Checkbox bind:checked={mapConf.EnableOTel}>OpenTelemetry</Checkbox></div>
            <div class="whitespace-nowrap"><Checkbox bind:checked={mapConf.EnableMqtt}>MQTT</Checkbox></div>
            {#if mapConf.EnableMqtt}
              <div class="whitespace-nowrap"><Checkbox bind:checked={mapConf.Mqtt2Syslog}>MQTT → Syslog</Checkbox></div>
            {/if}
          </div>
          {#if mapConf.EnableArpWatch}
            <div class="grid gap-2 md:grid-cols-3">
              <Label class="space-y-1 text-xs col-span-2">
                <span>{$_("Config.ArpIPRange")}</span>
                <Input
                  class="h-8"
                  bind:value={mapConf.ArpWatchRange}
                  size="sm"
                />
              </Label>
              <Label class="space-y-1 text-xs">
                <span>{$_("Config.ArpTimeout")}</span>
                <Input
                  class="h-8 text-right"
                  type="number"
                  min={1}
                  max={24 * 7}
                  step={1}
                  bind:value={mapConf.ArpTimeout}
                  size="sm"
                />
              </Label>
            </div>
          {/if}
          {#if clearMapSuccessMsg}
            <Alert color="green" dismissable onclick={() => (clearMapSuccessMsg = "")}>
              <span class="text-xs">{clearMapSuccessMsg}</span>
            </Alert>
          {/if}
          {#if clearMapErrorMsg}
            <Alert color="red" dismissable onclick={() => (clearMapErrorMsg = "")}>
              <span class="text-xs">{clearMapErrorMsg}</span>
            </Alert>
          {/if}
          <!-- 折りたたみ式 高度な操作（テスト・検証用） -->
          <div class="pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
            <button
              type="button"
              onclick={() => (showDangerZone = !showDangerZone)}
              class="inline-flex items-center gap-1 text-xs font-medium text-gray-500 dark:text-gray-400 hover:text-red-600 dark:hover:text-red-400 transition-colors cursor-pointer"
            >
              <Icon
                path={showDangerZone ? icons.mdiChevronDown : icons.mdiChevronRight}
                size={0.9}
              />
              <Icon path={icons.mdiAlert} size={0.85} />
              <span>{$_("Config.ClearMapDangerToggle")}</span>
            </button>
            {#if showDangerZone}
              <div class="mt-2 rounded-lg border border-red-300 dark:border-red-800 bg-red-50/60 dark:bg-red-950/30 p-3">
                <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                  <div class="space-y-1">
                    <h4 class="text-xs font-bold text-red-800 dark:text-red-300 flex items-center gap-1.5">
                      <Icon path={icons.mdiAlert} size={0.95} />
                      <span>{$_("Config.ClearMapTitle")}</span>
                    </h4>
                    <p class="text-[11px] text-gray-600 dark:text-gray-400 leading-relaxed">
                      {$_("Config.ClearMapDesc")}
                    </p>
                  </div>
                  <GradientButton
                    shadow
                    color="red"
                    type="button"
                    size="xs"
                    class="shrink-0"
                    onclick={openClearMapModal}
                  >
                    <Icon path={icons.mdiDelete} size={0.95} />
                    {$_("Config.ClearMapOpenBtn")}
                  </GradientButton>
                </div>
              </div>
            {/if}
          </div>
          </div>
          <!-- フッター: ログ形式 + アクションボタン -->
          <div class="shrink-0 border-t border-gray-200 dark:border-gray-700 pt-3 mt-2 flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2 text-xs text-gray-700 dark:text-gray-300">
              <span class="font-medium">{$_("Config.LogFormat")}:</span>
              {#if mapConf?.LogFormat === "parquet"}
                <span class="px-2 py-0.5 rounded bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200 font-semibold">
                  {$_("Config.LogFormatParquet")}
                </span>
              {:else}
                <span class="px-2 py-0.5 rounded bg-yellow-100 dark:bg-yellow-900 text-yellow-800 dark:text-yellow-200 font-semibold">
                  {$_("Config.LogFormatBbolt")}
                </span>
              {/if}
              {#if mapConf?.LogFormat !== "parquet"}
                <GradientButton
                  shadow
                  type="button"
                  size="xs"
                  color="red"
                  onclick={() => {
                    showMigrationDialog = true;
                  }}
                >
                  <Icon path={icons.mdiDatabaseArrowRight} size={1} />
                  {$_("Config.MigrateToParquet")}
                </GradientButton>
              {/if}
            </div>
            <div class="flex gap-1 flex-wrap justify-end">
              <GradientButton
                shadow
                color="lime"
                type="button"
                onclick={importMap}
                size="xs"
              >
                <Icon path={icons.mdiKeyChain} size={1} />
                {$_("Config.Import")}
              </GradientButton>
              <GradientButton
                shadow
                color="blue"
                type="button"
                onclick={() => (showSSHPublicKey = true)}
                size="xs"
              >
                <Icon path={icons.mdiKeyChain} size={1} />
                {$_("Config.SSHPublicKey")}
              </GradientButton>
              <GradientButton
                shadow
                color="blue"
                type="button"
                onclick={saveMapConf}
                size="xs"
              >
                <Icon path={icons.mdiContentSave} size={1} />
                {$_("Config.Save")}
              </GradientButton>
              <GradientButton
                shadow
                type="button"
                size="xs"
                color="lime"
                onclick={() => {
                  helpPage = "mapconf";
                  showHelp = true;
                }}
              >
                <Icon path={icons.mdiHelp} size={1} />
                <span>
                  {$_("Config.Help")}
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
                {$_("Config.Cancel")}
              </GradientButton>
            </div>
          </div>
        </form>
      </TabItem>

      <TabItem>
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiSend} size={1} />
          {$_("Config.Notify")}
        </div>
      {/snippet}
        <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
          <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 flex flex-col space-y-4">
          {#if showTestError}
            <Alert color="red" dismissable>
              <div class="flex">
                <Icon path={icons.mdiExclamation} size={1} />
                {$_("Config.FailedSendMail")}
              </div>
            </Alert>
          {/if}
          {#if showWebhookTestError}
            <Alert color="red" dismissable>
              <div class="flex">
                <Icon path={icons.mdiExclamation} size={1} />
                {$_('Config.WebhookTestFail')}
              </div>
            </Alert>
          {/if}
          {#if showAudioError}
            <Alert color="red" dismissable>
              <div class="flex">
                <Icon path={icons.mdiExclamation} size={1} />
                {$_("Config.SelectAudioError")}
              </div>
            </Alert>
          {/if}
          {#if notifyError}
            <Alert color="red" dismissable>
              <div class="flex">
                <Icon path={icons.mdiExclamation} size={1} />
                {notifyError}
              </div>
            </Alert>
          {/if}
          {#if showTestOk}
            <Alert class="flex" color="blue" dismissable>
              <div class="flex">
                <Icon path={icons.mdiCheck} size={1} />
                {$_("Config.SentTestMail")}
              </div>
            </Alert>
          {/if}
          {#if showWebhookTestOk}
            <Alert class="flex" color="blue" dismissable>
              <div class="flex">
                <Icon path={icons.mdiCheck} size={1} />
                {$_('Config.WebhookTestOK')}
              </div>
            </Alert>
          {/if}
          {#if notifyBusy }
            <Alert class="flex" color="indigo">
                <Spinner size="4" />
                <div class="mr-4">
                  {$_('Config.WaitMsg')}
                </div>
            </Alert>
          {/if}
          <div class="grid gap-2 grid-cols-5">
            <Label class="space-y-2 text-xs">
              <span> {$_('Config.Provider')} </span>
              <Select
                items={smtpProviderList}
                bind:value={notifyConf.Provider}
                placeholder={$_('Config.SelectProvider')}
                size="sm"
                onchange={changeProvider}
              />
            </Label>
            {#if notifyConf.Provider == "google"}
            <Label class="space-y-2 text-xs">
              <span>{$_('Config.ClientID')}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.ClientID}
                placeholder={$_('Config.ClientID')}
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_('Config.ClientSecret')}</span>
              <Input
                class="h-8"
                type="password"
                bind:value={notifyConf.ClientSecret}
                placeholder="•••••"
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.SmtpUser")}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.User}
                placeholder="smtp user"
                size="sm"
              />
            </Label>
            <div></div>
          {:else if notifyConf.Provider == "microsoft"}
            <Label class="space-y-2 text-xs">
              <span>{$_('Config.MSTenant')}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.MSTenant}
                placeholder={$_('Config.MSTenant')}
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_('Config.ClientID')}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.ClientID}
                placeholder={$_('Config.ClientID')}
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_('Config.ClientSecret')}</span>
              <Input
                class="h-8"
                type="password"
                bind:value={notifyConf.ClientSecret}
                placeholder="•••••"
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.SmtpUser")}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.User}
                placeholder="smtp user"
                size="sm"
              />
            </Label>
          {:else if notifyConf.Provider == "mscustom"}
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.MailServer")}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.MailServer}
                placeholder="host|ip:port"
                required
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_('Config.MSTenant')}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.MSTenant}
                placeholder={$_('Config.MSTenant')}
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_('Config.ClientID')}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.ClientID}
                placeholder={$_('Config.ClientID')}
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_('Config.ClientSecret')}</span>
              <Input
                class="h-8"
                type="password"
                bind:value={notifyConf.ClientSecret}
                placeholder="•••••"
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.SmtpUser")}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.User}
                placeholder="smtp user"
                size="sm"
              />
            </Label>
          {:else}
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.MailServer")}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.MailServer}
                placeholder="host|ip:port"
                required
                size="sm"
              />
            </Label>
            <Checkbox bind:checked={notifyConf.InsecureSkipVerify}>
              {$_("Config.NoCheckCert")}
            </Checkbox>
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.SmtpUser")}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.User}
                placeholder="smtp user"
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.SmtpPassword")}</span>
              <Input
                class="h-8"
                type="password"
                bind:value={notifyConf.Password}
                placeholder="•••••"
                size="sm"
              />
            </Label>
          {/if}
          </div>
          {#if notifyConf.Provider != "" && notifyConf.Provider != "smtp" }
          <div class="grid gap-4 grid-cols-2">
            <Label class="space-y-2 text-xs">
              <span> {$_('Config.RedirectURL')} </span>
              <Input class="h-8" readonly value={notifyOAuth2Info.RedirectURL}  size="sm" />
            </Label>
            <Label class="space-y-2 text-xs">
              <span> {$_('Config.OAuth2TokenInfo')} </span>
              <Input class="h-8" readonly value={notifyOAuth2TokenInfo} size="sm" />
            </Label>
          </div>
          {/if}
          <div class="grid gap-4 grid-cols-4">
            <Label class="space-y-2 text-xs col-span-2">
              <span> {$_("Config.Subject")} </span>
              <Input class="h-8" bind:value={notifyConf.Subject} size="sm" />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.MailFrom")}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.MailFrom}
                placeholder={$_("Config.MailFromAddress")}
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.MailTo")}</span>
              <Input
                class="h-8"
                bind:value={notifyConf.MailTo}
                placeholder={$_("Config.MailToAddress")}
                size="sm"
              />
            </Label>
          </div>
          <div class="grid gap-4 grid-cols-5">
            <Label class="space-y-2 text-xs">
              <span> {$_("Config.NotifyLevel")} </span>
              <Select
                items={notifyLevelList}
                bind:value={notifyConf.Level}
                placeholder={$_("Config.SelectNotifyLevel")}
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span> {$_("Config.NotifyIntMin")} </span>
              <Input
                class="h-8 w-24 text-right"
                type="number"
                min={1}
                max={1440}
                step={1}
                bind:value={notifyConf.Interval}
                size="sm"
              />
            </Label>
            <Checkbox bind:checked={notifyConf.Report}
              >{$_("Config.MailReport")}</Checkbox
            >
            <Checkbox bind:checked={notifyConf.LLMSummary}
              >{$_("Config.LLMSummary")}</Checkbox
            >
            <Checkbox bind:checked={notifyConf.NotifyRepair}
              >{$_("Config.NotifyRepair")}</Checkbox
            >
            <Checkbox bind:checked={notifyConf.CheckDependency}
              >{$_("Config.CheckDependency")}</Checkbox
            >
          </div>
          <div class="grid gap-4 grid-cols-2">
            <Label class="space-y-2 text-xs">
              <span> {$_('Config.WebhookNotify')} </span>
              <Input
                class="h-8"
                bind:value={notifyConf.WebHookNotify}
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span> {$_('Config.WebhookReport')} </span>
              <Input
                class="h-8"
                bind:value={notifyConf.WebHookReport}
                size="sm"
              />
            </Label>
          </div>
          <Label class="space-y-2 text-xs">
            <span> {$_("Config.ExecCommand")} </span>
            <Input
              class="w-full h-8"
              bind:value={notifyConf.ExecCmd}
              size="sm"
            />
          </Label>
          <div class="grid gap-4 grid-cols-4">
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.AudioHigh")}</span>
              {#if notifyConf.BeepHigh}
                <audio src={notifyConf.BeepHigh} controls></audio>
              {/if}
            </Label>
            {#if notifyConf.BeepHigh}
              <GradientButton
                shadow
                class="h-8 mt-6 w-28"
                color="red"
                type="button"
                onclick={() => deleteBeep(true)}
                size="xs"
              >
                <Icon path={icons.mdiTrashCan} size={1} />
                {$_("Config.Delete")}
              </GradientButton>
            {:else}
              <GradientButton
                shadow
                class="h-8 mt-6 w-28"
                color="blue"
                type="button"
                onclick={() => selectBeep(true)}
                size="xs"
              >
                <Icon path={icons.mdiSoundbar} size={1} />
                {$_("Config.SelectAodio")}
              </GradientButton>
            {/if}
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.AodioLow")}</span>
              {#if notifyConf.BeepLow}
                <audio src={notifyConf.BeepLow} controls></audio>
              {/if}
            </Label>
            {#if notifyConf.BeepLow}
              <GradientButton
                shadow
                class="h-8 mt-6 w-28"
                color="red"
                type="button"
                onclick={() => deleteBeep(false)}
                size="xs"
              >
                <Icon path={icons.mdiTrashCan} size={1} />
                {$_("Config.Delete")}
              </GradientButton>
            {:else}
              <GradientButton
                shadow
                class="h-8 mt-6 w-28"
                color="blue"
                type="button"
                onclick={() => selectBeep(false)}
                size="xs"
              >
                <Icon path={icons.mdiSoundbar} size={1} />
                {$_("Config.SelectAodio")}
              </GradientButton>
            {/if}
          </div>
          </div>
          <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
            <GradientButton
              shadow
              color="blue"
              type="button"
              onclick={saveNotifyConf}
              size="xs"
            >
              <Icon path={icons.mdiContentSave} size={1} />
              {$_("Config.Save")}
            </GradientButton>
            {#if notifyHasValidToken && (notifyConf.Provider != "mscustom" || notifyConf.MailServer != "")}
            <GradientButton
              shadow
              type="button"
              color="red"
              onclick={testMail}
              size="xs"
            >
              <Icon path={icons.mdiEmail} size={1} />
              {$_("Config.Test")}
            </GradientButton>
            {:else if savedProvider == "google" || savedProvider == "microsoft" || savedProvider == "mscustom" }
            <GradientButton
              shadow
              type="button"
              color="red"
              onclick={getOAuth2Token}
              size="xs"
            >
              <Icon path={icons.mdiKey} size={1} />
              {$_('Config.GetTokenBtn')}
            </GradientButton>
            {/if}
            <GradientButton
              shadow
              type="button"
              color="red"
              onclick={testWebhook}
              size="xs"
            >
              <Icon path={icons.mdiPost} size={1} />
              {$_('Config.WebhookTest')}
            </GradientButton>
            <GradientButton
              shadow
              type="button"
              size="xs"
              color="lime"
              class="ml-2"
              onclick={() => {
                helpPage = "notifyconf";
                showHelp = true;
              }}
            >
              <Icon path={icons.mdiHelp} size={1} />
              <span>
                {$_("Config.Help")}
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
              {$_("Config.Cancel")}
            </GradientButton>
          </div>
        </form>
      </TabItem>
      <TabItem>
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiBrain} size={1} />
          {$_("Config.AI")}
        </div>
      {/snippet}
        <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
          <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 flex flex-col space-y-4">
          <Label class="space-y-2 text-xs">
            <span> {$_("Config.AIHighLevel")} </span>
            <Select
              items={aiLevelList}
              bind:value={aiConf.HighThreshold}
              placeholder={$_("Config.SelectAILevel")}
              size="sm"
            />
          </Label>
          <Label class="space-y-2 text-xs">
            <span> {$_("Config.AILevelLow")} </span>
            <Select
              items={aiLevelList}
              bind:value={aiConf.LowThreshold}
              placeholder={$_("Config.SelectAILevel")}
              size="sm"
            />
          </Label>
          <Label class="space-y-2 text-xs">
            <span> {$_("Config.AIlevelWarn")} </span>
            <Select
              items={aiLevelList}
              bind:value={aiConf.WarnThreshold}
              placeholder={$_("Config.SelectAILevel")}
              size="sm"
            />
          </Label>
          </div>
          <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
            <GradientButton
              shadow
              color="blue"
              type="button"
              onclick={saveAIConf}
              size="xs"
            >
              <Icon path={icons.mdiContentSave} size={1} />
              {$_("Config.Save")}
            </GradientButton>
            <GradientButton
              shadow
              type="button"
              size="xs"
              color="lime"
              class="ml-2"
              onclick={() => {
                helpPage = "aiconf";
                showHelp = true;
              }}
            >
              <Icon path={icons.mdiHelp} size={1} />
              <span>
                {$_("Config.Help")}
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
              {$_("Config.Cancel")}
            </GradientButton>
          </div>
        </form>
      </TabItem>
      <TabItem>
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiMap} size={1} />
          {$_("Config.LocConf")}
        </div>
      {/snippet}
        <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
          <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 flex flex-col space-y-4">
          {#if showLocStyleError}
            <Alert color="red" dismissable>
              <div class="flex">
                <Icon path={icons.mdiAlert} size={1} />
                {$_("Config.LocStyleError")}
              </div>
            </Alert>
          {/if}
          <div>
            <div class="flex items-center justify-between mb-2">
              <span class="text-xs font-medium text-gray-900 dark:text-gray-300">
                {$_("Config.LocStyle")}
              </span>
              <div class="flex items-center gap-2">
                <span class="text-xs text-gray-500 dark:text-gray-400">
                  {$_("Config.LocStylePreset")}
                </span>
                <Select
                  items={locStylePresetList}
                  bind:value={selectedLocPreset}
                  onchange={() => {
                    const idx = parseInt(selectedLocPreset, 10);
                    if (!isNaN(idx) && locStylePresets[idx]) {
                      locConf.Style = locStylePresets[idx].style;
                      selectedLocPreset = "";
                    }
                  }}
                  placeholder={$_("Config.SelectLocStylePreset")}
                  size="sm"
                  class="w-72"
                />
              </div>
            </div>
            <CodeJar
              syntax="javascript"
              {highlight}
              catchTab={true}
              resize="vertical"
              bind:value={locConf.Style}
            />
          </div>
          <div class="grid gap-4 md:grid-cols-3">
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.LocCenter")}</span>
              <Input type="text" bind:value={locConf.Center} size="sm" />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.LocZoom")}</span>
              <Input
                type="number"
                min="2"
                max="18"
                bind:value={locConf.Zoom}
                size="sm"
              />
            </Label>
            <Label class="space-y-2 text-xs">
              <span>{$_("Config.IconSize")}</span>
              <Select
                items={iconSizeList}
                bind:value={locConf.IconSize}
                size="sm"
              />
            </Label>
          </div>
          </div>
          <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
            <GradientButton
              shadow
              color="blue"
              type="button"
              onclick={saveLocConf}
              size="xs"
            >
              <Icon path={icons.mdiContentSave} size={1} />
              {$_("Config.Save")}
            </GradientButton>
            <GradientButton
              shadow
              type="button"
              size="xs"
              color="lime"
              class="ml-2"
              onclick={() => {
                helpPage = "locconf";
                showHelp = true;
              }}
            >
              <Icon path={icons.mdiHelp} size={1} />
              <span>
                {$_("Config.Help")}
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
              {$_("Config.Cancel")}
            </GradientButton>
          </div>
        </form>
      </TabItem>
      <TabItem onclick={showIconList}>
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiDotsGrid} size={1} />
          {$_("Config.IconMan")}
        </div>
      {/snippet}
        <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
          <div class="flex-1 min-h-0 overflow-auto pr-1 space-y-3">
            {#if iconImportError}
              <Alert color="red" dismissable>
                <div class="flex">
                  <Icon path={icons.mdiExclamation} size={1} />
                  {iconImportError}
                </div>
              </Alert>
            {/if}
            <div>
              <table id="iconTable" class="display compact mt-2" style="width:99%"></table>
            </div>
          </div>
          <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
          <GradientButton
            shadow
            color="blue"
            type="button"
            onclick={addIcon}
            size="xs"
          >
            <Icon path={icons.mdiPlus} size={1} />
            {$_("Config.Add")}
          </GradientButton>
          {#if selectedIcon == 1}
            <GradientButton
              shadow
              color="blue"
              type="button"
              onclick={editIcon}
              size="xs"
            >
              <Icon path={icons.mdiPencil} size={1} />
              {$_("Config.Edit")}
            </GradientButton>
          {/if}
          {#if selectedIcon}
            <GradientButton
              shadow
              color="red"
              type="button"
              onclick={delIcon}
              size="xs"
            >
              <Icon path={icons.mdiTrashCan} size={1} />
              {$_("Config.Delete")}
            </GradientButton>
          {/if}
          <GradientButton
            shadow
            color="lime"
            type="button"
            onclick={importIcons}
            size="xs"
          >
            <Icon path={icons.mdiUpload} size={1} />
            {$_('Config.Import')}
          </GradientButton>
          <GradientButton
            shadow
            color="blue"
            type="button"
            onclick={exportIcons}
            size="xs"
          >
            <Icon path={icons.mdiContentSave} size={1} />
            {$_('Config.Export')}
          </GradientButton>
          <GradientButton
            shadow
            type="button"
            size="xs"
            color="lime"
            class="ml-2"
            onclick={() => {
              helpPage = "iconconf";
              showHelp = true;
            }}
          >
            <Icon path={icons.mdiHelp} size={1} />
            <span>
              {$_("Config.Help")}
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
            {$_("Config.Close")}
          </GradientButton>
        </div>
        </div>
      </TabItem>
      <TabItem onclick={showMIBModules}>
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiFileTree} size={1} />
          {$_("Config.MIB")}
        </div>
      {/snippet}
        <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
          <div class="flex-1 min-h-0 overflow-auto pr-1">
            <div>
              <table
                id="mibModuleTable"
                class="display compact mt-2"
                style="width:99%"></table>
            </div>
          </div>
          <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
          <GradientButton
            shadow
            color="lime"
            type="button"
            onclick={() => (showMIBTree = true)}
            size="xs"
          >
            <Icon path={icons.mdiFileTree} size={1} />
            {$_("Config.MIBTree")}
          </GradientButton>
          <GradientButton
            shadow
            type="button"
            size="xs"
            color="lime"
            class="ml-2"
            onclick={() => {
              helpPage = "mibconf";
              showHelp = true;
            }}
          >
            <Icon path={icons.mdiHelp} size={1} />
            <span>
              {$_("Config.Help")}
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
            {$_("Config.Close")}
          </GradientButton>
        </div>
        </div>
      </TabItem>
      <TabItem onclick={loadDeviceModels}>
        {#snippet titleSlot()}
        <div class="flex items-center gap-2">
          <Icon path={icons.mdiSwitch} size={1} />
          {$_("Config.DevicePanel")}
        </div>
      {/snippet}
        <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
          <div class="flex-1 min-h-0 overflow-auto pr-1 space-y-3">
            {#if deviceModelErr}
              <Alert color="red" dismissable>{deviceModelErr}</Alert>
            {/if}
            <div class="text-xs text-gray-500 dark:text-gray-400">
              {$_("Config.DevicePanelDesc")}
            </div>
            <div class="overflow-x-auto rounded-lg border border-gray-200 dark:border-gray-700">
              <table class="w-full text-left text-xs text-gray-700 dark:text-gray-200">
                <thead class="bg-gray-100 dark:bg-gray-800 text-[11px] uppercase text-gray-600 dark:text-gray-400">
                  <tr>
                    <th class="px-3 py-2">{$_("Config.DeviceType")}</th>
                    <th class="px-3 py-2">{$_("Network.CustomModelVendor")}</th>
                    <th class="px-3 py-2">{$_("Network.CustomModelName")}</th>
                    <th class="px-3 py-2 text-right">{$_("Config.DevicePorts")}</th>
                    <th class="px-3 py-2 text-center">{$_("Config.DeviceImage")}</th>
                    <th class="px-3 py-2 text-right">{$_("Config.DeviceActions")}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
                  {#each deviceModels as m}
                    <tr class="hover:bg-gray-50 dark:hover:bg-gray-800/50">
                      <td class="px-3 py-2">
                        {#if m.source === "user"}
                          <Badge rounded color="indigo">{$_("Network.CustomTag")}</Badge>
                        {:else}
                          <Badge rounded color="dark">{$_("Config.BuiltinTag")}</Badge>
                        {/if}
                      </td>
                      <td class="px-3 py-2">{m.vendor || "-"}</td>
                      <td class="px-3 py-2 font-medium text-gray-900 dark:text-white">{m.model}</td>
                      <td class="px-3 py-2 text-right">{m.ports ? m.ports.length : 0}</td>
                      <td class="px-3 py-2 text-center">
                        {#if m.hasImage}
                          <Badge rounded color="green">{$_("Config.ImagePresent")}</Badge>
                        {:else}
                          <span class="text-gray-400">-</span>
                        {/if}
                      </td>
                      <td class="px-3 py-2 text-right">
                        {#if m.source === "user"}
                          <div class="inline-flex items-center gap-1.5">
                            {#if confirmDeleteDeviceId === m.id}
                              <GradientButton
                                type="button"
                                size="xs"
                                color="red"
                                onclick={() => onDeleteCustomDeviceModel(m.id)}
                              >
                                {$_("Network.ConfirmDeleteImage")}
                              </GradientButton>
                              <GradientButton
                                type="button"
                                size="xs"
                                color="teal"
                                onclick={() => (confirmDeleteDeviceId = "")}
                              >
                                {$_("Config.Cancel")}
                              </GradientButton>
                            {:else}
                              <GradientButton
                                type="button"
                                size="xs"
                                color="blue"
                                onclick={() => onEditCustomDeviceModel(m)}
                              >
                                <Icon path={icons.mdiPencil} size={0.8} class="mr-1" />
                                {$_("Config.Edit")}
                              </GradientButton>
                              <GradientButton
                                type="button"
                                size="xs"
                                color="red"
                                onclick={() => (confirmDeleteDeviceId = m.id)}
                              >
                                <Icon path={icons.mdiTrashCan} size={0.8} class="mr-1" />
                                {$_("Config.Delete")}
                              </GradientButton>
                            {/if}
                          </div>
                        {:else}
                          <span class="text-[11px] text-gray-400">{$_("Config.ReadOnly")}</span>
                        {/if}
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          </div>
          <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
            <GradientButton
              shadow
              color="blue"
              type="button"
              onclick={onAddCustomDeviceModel}
              size="xs"
            >
              <Icon path={icons.mdiPlus} size={1} />
              {$_("Network.NewCustomModel")}
            </GradientButton>
            <GradientButton
              shadow
              type="button"
              color="teal"
              onclick={close}
              size="xs"
            >
              <Icon path={icons.mdiCancel} size={1} />
              {$_("Config.Close")}
            </GradientButton>
          </div>
        </div>
      </TabItem>
    </Tabs>
    </div>
  {/if}
</Modal>

<Modal
  bind:open={showMIBTree}
  size="lg"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[82vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <div class="flex-1 min-h-0 flex flex-col space-y-3 overflow-hidden">
    <div id="mibtree" class="flex-1 min-h-0 overflow-auto">
      <MibTree tree={mibTree} on:select={(e) => {}} />
    </div>
    <div class="shrink-0 flex justify-end items-center space-x-2 pt-2 border-t border-gray-200 dark:border-gray-700">
      <GradientButton
        shadow
        type="button"
        color="teal"
        onclick={() => {
          showMIBTree = false;
        }}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_("Config.Close")}
      </GradientButton>
    </div>
  </div>
</Modal>

<Modal
  bind:open={showEditIcon}
  size="lg"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[320px] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
    <h3 class="shrink-0 mb-3 font-medium text-gray-900 dark:text-white">
      {$_("Config.EditIcon")}
    </h3>
    <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 space-y-4">
      <div class="grid gap-4 md:grid-cols-3">
        <Label class="space-y-2 text-xs">
          <span>{$_('Config.IconFilter')}</span>
          <Input
            bind:value={filterIcon}
            onchange={filterIconList}
            size="sm"
          />
        </Label>
        <Label class="space-y-2 text-xs">
          <span> {$_("Node.Icon")} </span>
          <Select
            items={iconList}
            bind:value={icon.Icon}
            placeholder={$_("Config.SelectIcon")}
            size="sm"
            disabled={disableIconSelect}
          />
        </Label>
        <div class="mt-5 ml-5">
          <span class="mdi {icon.Icon} text-4xl"></span>
        </div>
      </div>
      <Label class="space-y-2 text-xs">
        <span>{$_("Config.Name")}</span>
        <Input
          class="h-8"
          bind:value={icon.Name}
          required
          size="sm"
          color={hasIconTextError ? "red" : undefined}
        />
      </Label>
    </div>
    <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
      <GradientButton
        shadow
        color="blue"
        type="button"
        onclick={saveIocn}
        size="xs"
      >
        <Icon path={icons.mdiContentSave} size={1} />
        {$_("Config.Save")}
      </GradientButton>
      <GradientButton
        shadow
        type="button"
        color="teal"
        onclick={() => {
          showEditIcon = false;
        }}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_("Config.Cancel")}
      </GradientButton>
    </div>
  </form>
</Modal>

<Modal
  bind:open={showSSHPublicKey}
  size="lg"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[76vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <form class="flex-1 min-h-0 flex flex-col overflow-hidden" action="#">
    <h3 class="shrink-0 mb-3 font-medium text-gray-900 dark:text-white">
      {$_("Config.SSHPublicKey")}
    </h3>
    <div class="flex-1 min-h-0 overflow-y-auto overflow-x-hidden pr-1 space-y-4">
      <Label class="w-full space-y-2 text-xs">
        <div class="flex items-center">
          <span>{$_("Config.MySSHPublicKey")}</span>
          <Button
            color="alternative"
            type="button"
            class="ml-2 !p-2"
            onclick={copyMySSHPublicKey}
            size="xs"
          >
            {#if copied}
              <Icon path={icons.mdiCheck} size={1} />
            {:else}
              <Icon path={icons.mdiContentCopy} size={1} />
            {/if}
          </Button>
          <Button
            color="red"
            type="button"
            class="ml-2 !p-2"
            onclick={refreshMySSHPublicKey}
            size="xs"
          >
            <Icon path={icons.mdiRefresh} size={1} />
          </Button>
        </div>
        <Textarea
          rows={6}
          class="w-full font-mono text-xs"
          bind:value={sshMyPublicKey}
          readonly
        />
      </Label>
      <Label class="w-full space-y-2 text-xs">
        <span class="block">{$_("Config.HostSSHPublicKey")}</span>
        <Textarea
          rows={10}
          class="w-full font-mono text-xs"
          bind:value={sshHostPublicKey}
        />
      </Label>
    </div>
    <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-2 border-t border-gray-200 dark:border-gray-700">
      <GradientButton
        shadow
        color="blue"
        type="button"
        onclick={saveSSHPublicKey}
        size="xs"
      >
        <Icon path={icons.mdiContentSave} size={1} />
        {$_("Config.Save")}
      </GradientButton>
      <GradientButton
        shadow
        type="button"
        color="teal"
        onclick={() => {
          showSSHPublicKey = false;
        }}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_("Config.Cancel")}
      </GradientButton>
    </div>
  </form>
</Modal>

<LogMigrationDialog
  bind:show={showMigrationDialog}
  on:close={onMigrationDone}
  on:done={onMigrationDone}
/>

<Modal
  bind:open={showClearModal}
  size="md"
  dismissable={!clearSubmitting}
  outsideclose={false}
  class="w-full"
>
  <div class="space-y-4 text-xs">
    <div class="flex items-center gap-2 text-red-700 dark:text-red-400 font-bold text-sm border-b border-red-200 dark:border-red-900 pb-2">
      <Icon path={icons.mdiAlert} size={1.1} />
      <span>{$_("Config.ClearMapModalTitle")}</span>
    </div>

    <p class="text-red-700 dark:text-red-300 font-medium leading-relaxed">
      {$_("Config.ClearMapModalWarn")}
    </p>

    <div class="grid grid-cols-5 gap-2 rounded-lg border border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-800/60 p-3 text-center">
      <div>
        <div class="text-[10px] text-gray-500 dark:text-gray-400">{$_("Config.ClearMapCountNodes")}</div>
        <div class="text-sm font-bold font-mono text-gray-900 dark:text-gray-100 mt-0.5">
          {clearLoadingCounts ? "..." : clearCounts.Nodes}
        </div>
      </div>
      <div>
        <div class="text-[10px] text-gray-500 dark:text-gray-400">{$_("Config.ClearMapCountNetworks")}</div>
        <div class="text-sm font-bold font-mono text-gray-900 dark:text-gray-100 mt-0.5">
          {clearLoadingCounts ? "..." : clearCounts.Networks}
        </div>
      </div>
      <div>
        <div class="text-[10px] text-gray-500 dark:text-gray-400">{$_("Config.ClearMapCountItems")}</div>
        <div class="text-sm font-bold font-mono text-gray-900 dark:text-gray-100 mt-0.5">
          {clearLoadingCounts ? "..." : clearCounts.DrawItems}
        </div>
      </div>
      <div>
        <div class="text-[10px] text-gray-500 dark:text-gray-400">{$_("Config.ClearMapCountLines")}</div>
        <div class="text-sm font-bold font-mono text-gray-900 dark:text-gray-100 mt-0.5">
          {clearLoadingCounts ? "..." : clearCounts.Lines}
        </div>
      </div>
      <div>
        <div class="text-[10px] text-gray-500 dark:text-gray-400">{$_("Config.ClearMapCountPollings")}</div>
        <div class="text-sm font-bold font-mono text-gray-900 dark:text-gray-100 mt-0.5">
          {clearLoadingCounts ? "..." : clearCounts.Pollings}
        </div>
      </div>
    </div>

    <p class="text-[11px] text-gray-500 dark:text-gray-400">
      {$_("Config.ClearMapKeepNote")}
    </p>

    <Checkbox bind:checked={clearPollingLogs} class="text-xs">
      {$_("Config.ClearMapPollingLogsOpt")}
    </Checkbox>

    <div class="rounded-lg border border-red-200 dark:border-red-900 bg-red-50/60 dark:bg-red-950/30 p-3">
      <Checkbox bind:checked={clearAckChecked} color="red" class="text-xs font-semibold text-red-800 dark:text-red-200">
        {$_("Config.ClearMapAckCheckbox")}
      </Checkbox>
    </div>

    <div class="space-y-1.5">
      <Label for="clear-map-phrase" class="block text-xs font-semibold">
        <span>{$_("Config.ClearMapPhraseLabel")}</span>
        <code class="ml-1 rounded bg-gray-100 dark:bg-gray-800 px-1.5 py-0.5 font-mono text-red-700 dark:text-red-300">{CLEAR_CONFIRM_PHRASE}</code>
      </Label>
      <Input
        id="clear-map-phrase"
        type="text"
        autocomplete="off"
        spellcheck="false"
        size="sm"
        class="font-mono text-xs"
        bind:value={clearPhrase}
        placeholder={$_("Config.ClearMapPhrasePlaceholder")}
      />
    </div>

    {#if clearMapErrorMsg}
      <Alert color="red">
        <span class="text-xs">{clearMapErrorMsg}</span>
      </Alert>
    {/if}

    <div class="flex justify-end items-center gap-2 pt-3 border-t border-gray-200 dark:border-gray-700">
      <GradientButton
        shadow
        type="button"
        color="teal"
        size="xs"
        disabled={clearSubmitting}
        onclick={() => (showClearModal = false)}
      >
        <Icon path={icons.mdiCancel} size={0.95} />
        {$_("Config.Cancel")}
      </GradientButton>
      <GradientButton
        shadow
        type="button"
        color="red"
        size="xs"
        disabled={!canExecuteClear}
        onclick={handleExecuteClearMap}
      >
        {#if clearSubmitting}
          <Spinner size="4" class="mr-1" />
        {:else}
          <Icon path={icons.mdiDelete} size={0.95} />
        {/if}
        {$_("Config.ClearMapExecuteBtn")}
      </GradientButton>
    </div>
  </div>
</Modal>

<ModelManagerDialog
  bind:show={showModelManager}
  on:close={loadLocalAIInfo}
  on:modelsChanged={loadLocalAIInfo}
/>

<DeviceCalibrationModal
  bind:show={showDeviceEditor}
  deviceDef={editingDeviceModel}
  networkPorts={[]}
  on:saved={onDeviceModelSaved}
/>

<Help bind:show={showHelp} page={helpPage} />

<style>
</style>
