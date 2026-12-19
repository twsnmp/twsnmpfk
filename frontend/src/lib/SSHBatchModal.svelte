<script lang="ts">
  import { Modal, GradientButton, Label, Input, Select, Tabs, TabItem, Badge } from "flowbite-svelte";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import {
    SSHBatchExec,
    SSHBackupConfigs,
    GetConfigBackups,
    DeleteConfigBackup,
  } from "../../wailsjs/go/main/App";
  import { _ } from "svelte-i18n";

  export let show = false;
  export let nodeIDs: string[] = [];
  export let nodeNames: string[] = [];

  let activeMode: "backup" | "exec" = "backup";
  let cmd = "show running-config";
  let port = 22;
  let timeout = 15;
  let running = false;
  let execResults: any[] = [];
  let backups: any[] = [];
  let selectedBackup: any = null;
  let confirmDeleteId = "";
  let statusMsg = "";
  let errorMsg = "";

  $: presetCommands = [
    { name: `${$_("SSHBatch.PresetCisco") || "Cisco / ネットワーク機器"}: show running-config`, value: "show running-config" },
    { name: `${$_("SSHBatch.PresetCisco") || "Cisco / ネットワーク機器"}: show version`, value: "show version" },
    { name: `${$_("SSHBatch.PresetCisco") || "Cisco / ネットワーク機器"}: show interfaces`, value: "show interfaces" },
    { name: `${$_("SSHBatch.PresetCisco") || "Cisco / ネットワーク機器"}: show ip interface brief`, value: "show ip interface brief" },
    { name: `${$_("SSHBatch.PresetCisco") || "Cisco / ネットワーク機器"}: show ip route`, value: "show ip route" },
    { name: `${$_("SSHBatch.PresetCisco") || "Cisco / ネットワーク機器"}: show vlan brief`, value: "show vlan brief" },
    { name: `${$_("SSHBatch.PresetCisco") || "Cisco / ネットワーク機器"}: show cdp neighbors`, value: "show cdp neighbors" },
    { name: `${$_("SSHBatch.PresetYamaha") || "Yamaha / 小規模ルーター"}: show config`, value: "show config" },
    { name: `${$_("SSHBatch.PresetYamaha") || "Yamaha / 小規模ルーター"}: show environment`, value: "show environment" },
    { name: "OpenWrt: uci export", value: "uci export" },
    { name: `${$_("SSHBatch.PresetLinux") || "Linux / サーバー監視・診断"}: /usr/bin/uptime`, value: "/usr/bin/uptime" },
    { name: `${$_("SSHBatch.PresetLinux") || "Linux / サーバー監視・診断"}: uptime`, value: "uptime" },
    { name: `${$_("SSHBatch.PresetLinux") || "Linux / サーバー監視・診断"}: uname -a`, value: "uname -a" },
    { name: `${$_("SSHBatch.PresetLinux") || "Linux / サーバー監視・診断"}: df -h`, value: "df -h" },
    { name: `${$_("SSHBatch.PresetLinux") || "Linux / サーバー監視・診断"}: free -m`, value: "free -m" },
    { name: `${$_("SSHBatch.PresetLinux") || "Linux / サーバー監視・診断"}: systemctl status`, value: "systemctl status" },
  ];

  let prevShow = false;
  $: {
    if (show && !prevShow) {
      execResults = [];
      selectedBackup = null;
      confirmDeleteId = "";
      statusMsg = "";
      errorMsg = "";
      loadBackups();
    }
    prevShow = show;
  }

  const loadBackups = async () => {
    try {
      const targetID = nodeIDs.length === 1 ? nodeIDs[0] : "";
      const list = await GetConfigBackups(targetID);
      backups = Array.isArray(list) ? list : [];
    } catch (e: any) {
      errorMsg = e?.message || String(e);
    }
  };

  const runAction = async () => {
    if (running || nodeIDs.length === 0 || !cmd.trim()) {
      return;
    }
    running = true;
    statusMsg = "";
    errorMsg = "";
    try {
      const p = Number(port) || 22;
      const t = Number(timeout) || 15;
      if (activeMode === "backup") {
        const saved = await SSHBackupConfigs(nodeIDs, cmd, p, t);
        const count = Array.isArray(saved) ? saved.length : 0;
        const changedCount = Array.isArray(saved) ? saved.filter((b: any) => b.Changed).length : 0;
        statusMsg = $_("SSHBatch.BackupStatus", { values: { count, changedCount } }) || `${count} 件の構成を取得しました（変更検知: ${changedCount} 件）`;
        await loadBackups();
      } else {
        const res = await SSHBatchExec(nodeIDs, cmd, p, t);
        execResults = Array.isArray(res) ? res : [];
        const okCount = execResults.filter((r: any) => r.OK).length;
        statusMsg = $_("SSHBatch.ExecStatus", { values: { okCount, total: execResults.length } }) || `実行完了: ${okCount} / ${execResults.length} 成功`;
      }
    } catch (e: any) {
      errorMsg = e?.message || String(e);
    } finally {
      running = false;
    }
  };

  const doDeleteBackup = async (id: string) => {
    await DeleteConfigBackup(id);
    confirmDeleteId = "";
    if (selectedBackup && selectedBackup.ID === id) {
      selectedBackup = null;
    }
    await loadBackups();
  };

  const formatTime = (ns: number) => {
    if (!ns) return "";
    return new Date(Math.floor(ns / 1000000)).toLocaleString();
  };
</script>

<Modal
  bind:open={show}
  size="xl"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[85vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <div class="flex-1 min-h-0 flex flex-col space-y-3 overflow-hidden">
    <div class="shrink-0 flex items-center justify-between border-b border-gray-200 dark:border-gray-700 pb-2">
      <h3 class="text-base font-bold text-gray-900 dark:text-white flex items-center gap-2">
        <Icon path={icons.mdiConsoleNetwork} size={1} />
        <span>{$_("SSHBatch.Title") || "SSH 構成取得 / 一括コマンド実行"}</span>
        <Badge color="blue">{nodeIDs.length} {$_("SSHBatch.Nodes") || "ノード"}</Badge>
      </h3>
      {#if nodeNames.length > 0}
        <span class="text-xs text-gray-500 dark:text-gray-400 truncate max-w-md">
          {nodeNames.join(", ")}
        </span>
      {/if}
    </div>

    <div class="shrink-0 grid grid-cols-1 md:grid-cols-12 gap-3 items-end">
      <div class="md:col-span-4">
        <Label class="space-y-1 text-xs">
          <span>{$_("SSHBatch.Mode") || "操作モード"}</span>
          <Select
            size="sm"
            items={[
              { name: $_("SSHBatch.ModeBackup") || "構成取得・バックアップ", value: "backup" },
              { name: $_("SSHBatch.ModeExec") || "コマンド一括実行", value: "exec" },
            ]}
            bind:value={activeMode}
          />
        </Label>
      </div>
      <div class="md:col-span-4">
        <Label class="space-y-1 text-xs">
          <span>{$_("SSHBatch.Preset") || "プリセット"}</span>
          <Select
            size="sm"
            items={presetCommands}
            onchange={(e: any) => {
              if (e.target?.value) {
                cmd = e.target.value;
              }
            }}
          />
        </Label>
      </div>
      <div class="md:col-span-2">
        <Label class="space-y-1 text-xs">
          <span>{$_("SSHBatch.Port") || "ポート"}</span>
          <Input size="sm" type="number" min="1" max="65535" bind:value={port} />
        </Label>
      </div>
      <div class="md:col-span-2">
        <Label class="space-y-1 text-xs">
          <span>{$_("SSHBatch.Timeout") || "タイムアウト"}</span>
          <Input size="sm" type="number" min="1" max="120" bind:value={timeout} />
        </Label>
      </div>
      <div class="md:col-span-12">
        <Label class="space-y-1 text-xs">
          <span>{$_("SSHBatch.Command") || "コマンド"}</span>
          <Input size="sm" class="w-full" bind:value={cmd} placeholder="show running-config" />
        </Label>
      </div>
    </div>

    <div class="shrink-0 flex items-center justify-between">
      <div class="text-xs">
        {#if statusMsg}
          <span class="text-emerald-600 dark:text-emerald-400 font-medium">{statusMsg}</span>
        {/if}
        {#if errorMsg}
          <span class="text-red-600 dark:text-red-400 font-medium">{errorMsg}</span>
        {/if}
      </div>
      <GradientButton
        shadow
        color="blue"
        size="xs"
        disabled={running || nodeIDs.length === 0 || !cmd.trim()}
        onclick={runAction}
      >
        <Icon path={icons.mdiPlay} size={0.9} />
        <span>{running ? ($_("SSHBatch.Running") || "実行中...") : ($_("SSHBatch.Run") || "実行")}</span>
      </GradientButton>
    </div>

    <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
      <Tabs
        style="underline"
        class="shrink-0"
        classes={{
          divider: "shrink-0",
          content: "flex-1 min-h-0 flex flex-col overflow-hidden p-0 pt-2 bg-transparent dark:bg-transparent mt-0",
        }}
      >
        <TabItem open={activeMode === "backup"} title={$_("SSHBatch.BackupTab") || "構成バックアップ履歴"}>
          <div class="flex-1 min-h-0 grid grid-cols-1 md:grid-cols-2 gap-3 overflow-hidden">
            <div class="h-full min-h-0 overflow-y-auto border border-gray-200 dark:border-gray-700 rounded-lg">
            {#if backups.length === 0}
              <div class="p-4 text-xs text-gray-500 text-center">
                {$_("SSHBatch.NoBackups") || "保存された構成バックアップはありません"}
              </div>
            {:else}
              <table class="w-full text-left text-xs">
                <thead class="bg-gray-100 dark:bg-gray-800 sticky top-0">
                  <tr>
                    <th class="p-2">{$_("SSHBatch.ColNode") || "ノード"}</th>
                    <th class="p-2">{$_("SSHBatch.ColTime") || "取得日時"}</th>
                    <th class="p-2">{$_("SSHBatch.ColState") || "状態"}</th>
                    <th class="p-2 text-right">{$_("SSHBatch.ColAction") || "操作"}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
                  {#each backups as b}
                    <tr
                      class="cursor-pointer hover:bg-gray-50 dark:hover:bg-gray-800/50 {selectedBackup?.ID === b.ID ? 'bg-blue-50 dark:bg-blue-950/30' : ''}"
                      onclick={() => (selectedBackup = b)}
                    >
                      <td class="p-2 font-medium">{b.NodeName}</td>
                      <td class="p-2 text-[11px] font-mono">{formatTime(b.CreatedAt)}</td>
                      <td class="p-2">
                        {#if b.Changed}
                          <Badge color="yellow">{$_("SSHBatch.Changed") || "変更あり"}</Badge>
                        {:else}
                          <Badge color="green">{$_("SSHBatch.Unchanged") || "変更なし"}</Badge>
                        {/if}
                      </td>
                      <td class="p-2 text-right whitespace-nowrap" onclick={(e) => e.stopPropagation()}>
                        {#if confirmDeleteId === b.ID}
                          <button
                            type="button"
                            class="px-2 py-0.5 text-[11px] bg-red-600 text-white rounded mr-1"
                            onclick={() => doDeleteBackup(b.ID)}
                          >
                            {$_("SSHBatch.Delete") || "削除"}
                          </button>
                          <button
                            type="button"
                            class="px-2 py-0.5 text-[11px] bg-gray-500 text-white rounded"
                            onclick={() => (confirmDeleteId = "")}
                          >
                            {$_("SSHBatch.Cancel") || "取消"}
                          </button>
                        {:else}
                          <button
                            type="button"
                            class="text-red-500 hover:text-red-700"
                            onclick={() => (confirmDeleteId = b.ID)}
                          >
                            <Icon path={icons.mdiTrashCan} size={0.8} />
                          </button>
                        {/if}
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            {/if}
          </div>

          <div class="h-full min-h-0 overflow-y-auto border border-gray-200 dark:border-gray-700 rounded-lg p-2 bg-gray-950 text-gray-100 font-mono text-[11px]">
            {#if selectedBackup}
              <div class="mb-2 pb-1 border-b border-gray-800 flex justify-between text-gray-400">
                <span>{selectedBackup.NodeName} ({selectedBackup.Command})</span>
                <span>{selectedBackup.Hash?.slice(0, 12)}</span>
              </div>
              {#if selectedBackup.Changed && selectedBackup.DiffText}
                <div class="mb-2 text-amber-300 font-bold">{$_("SSHBatch.DiffHeader") || "--- 前回との差分 (Diff) ---"}</div>
                <pre class="whitespace-pre-wrap text-amber-200 mb-3 border-b border-gray-800 pb-2">{selectedBackup.DiffText}</pre>
              {/if}
              <div class="text-sky-300 font-bold mb-1">{$_("SSHBatch.ConfigHeader") || "--- 取得構成 ---"}</div>
              <pre class="whitespace-pre-wrap">{selectedBackup.Content}</pre>
            {:else}
              <div class="p-4 text-gray-500 text-center">
                {$_("SSHBatch.SelectBackupHint") || "左の一覧からバックアップを選択すると内容と差分が表示されます"}
              </div>
            {/if}
          </div>
        </div>
      </TabItem>

        <TabItem open={activeMode === "exec"} title={$_("SSHBatch.ExecResultTab") || "実行結果"}>
          <div class="flex-1 min-h-0 overflow-y-auto space-y-2 pr-1">
          {#if execResults.length === 0}
            <div class="p-4 text-xs text-gray-500 text-center">
              {$_("SSHBatch.NoResults") || "実行結果はありません"}
            </div>
          {:else}
            {#each execResults as r}
              <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-2 text-xs">
                <div class="flex items-center justify-between mb-1">
                  <span class="font-bold">{r.NodeName} ({r.IP})</span>
                  <div class="flex items-center gap-2">
                    <span class="text-gray-400">{r.RTTMs}ms</span>
                    {#if r.OK}
                      <Badge color="green">OK</Badge>
                    {:else}
                      <Badge color="red">ERR ({r.ExitCode})</Badge>
                    {/if}
                  </div>
                </div>
                {#if r.Error}
                  <div class="text-red-500 mb-1">{r.Error}</div>
                {/if}
                {#if r.Output}
                  <pre class="bg-gray-950 text-gray-100 p-2 rounded font-mono text-[11px] whitespace-pre-wrap max-h-40 overflow-y-auto">{r.Output}</pre>
                {/if}
              </div>
            {/each}
          {/if}
        </div>
      </TabItem>
      </Tabs>
    </div>

    <div class="shrink-0 flex justify-end pt-2 border-t border-gray-200 dark:border-gray-700">
      <GradientButton
        shadow
        color="teal"
        type="button"
        size="xs"
        onclick={() => {
          show = false;
        }}
      >
        <Icon path={icons.mdiClose} size={1} />
        {$_("SSHBatch.Close") || "閉じる"}
      </GradientButton>
    </div>
  </div>
</Modal>
