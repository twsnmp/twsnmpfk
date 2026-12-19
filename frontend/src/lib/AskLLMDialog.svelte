<script lang="ts">
  import { marked } from "marked";
  import { Modal, GradientButton, Alert } from "flowbite-svelte";
  import { Icon } from "mdi-svelte-ts";
  import * as icons from "@mdi/js";
  import DOMPurify from "dompurify";
  import { _ } from "svelte-i18n";

  export let show = false;
  export let content = "";
  export let error = "";

  $: renderedContent = DOMPurify.sanitize(marked.parse(content || "") as string);
</script>

<Modal
  bind:open={show}
  size="lg"
  dismissable={false}
  outsideclose={false}
  class="w-full h-[76vh] max-h-[calc(100vh-2rem)]"
  classes={{ body: "flex-1 min-h-0 flex flex-col overflow-hidden space-y-0" }}
>
  <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
    {#if error}
      <Alert color="red" dismissable class="mb-3 shrink-0">
        <div class="flex">
          <Icon path={icons.mdiExclamation} size={1} />
          {error}
        </div>
      </Alert>
    {/if}
    <div
      class="flex-1 min-h-0 overflow-y-auto p-4 bg-gray-50 dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700"
    >
      <article
        class="prose prose-sm md:prose-base dark:prose-invert max-w-none"
      >
        {@html renderedContent}
      </article>
    </div>

    <div class="shrink-0 flex justify-end items-center space-x-2 pt-3 mt-3 border-t border-gray-200 dark:border-gray-700">
      <GradientButton
        shadow
        type="button"
        color="teal"
        onclick={() => (show = false)}
        size="xs"
      >
        <Icon path={icons.mdiCancel} size={1} />
        {$_("MIBBrowser.Close")}
      </GradientButton>
    </div>
  </div>
</Modal>
