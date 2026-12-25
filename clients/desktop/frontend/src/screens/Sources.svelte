<script lang="ts">
  import { Sources } from "../lib/api";
  import { call } from "../lib/call";
  import Button from "../lib/components/Button.svelte";
  import EmptyState from "../lib/components/EmptyState.svelte";
  import WarningList from "../lib/components/WarningList.svelte";
  import { relative } from "../lib/format";
  import { app, ask } from "../lib/store.svelte";
  import { failure, success } from "../lib/toasts.svelte";
  import type { Result, SourceItem, Warning } from "../lib/types";
  import SourceForm from "./SourceForm.svelte";

  let form = $state<{ name: string | null } | null>(null);
  let warnings = $state<Warning[]>([]);

  function report(result: Result | undefined, message: string) {
    if (!result) return;
    warnings = result.warnings;
    if (result.error) failure(result.error);
    else success(message);
  }

  const update = async (name: string) => report(await call(() => Sources.Update(name)), `Source “${name}” updated`);
  const updateAll = async () => report(await call(() => Sources.UpdateAll()), "Sources updated");

  async function remove(source: SourceItem) {
    const used = source.builds.length > 0;
    const yes = await ask({
      title: `Remove “${source.name}”?`,
      message: used ? `These builds use the source: ${source.builds.join(", ")}.` : "The source and its content are deleted.",
      action: used ? "Remove anyway" : "Remove",
      danger: true,
    });
    if (yes && (await call(() => Sources.Remove(source.name, used)))) success("Source removed");
  }
</script>

<div class="screen">
  <div class="row">
    <h1 class="grow">Sources</h1>
    <Button disabled={!app.sources.length} onclick={updateAll}>Update all</Button>
    <Button variant="primary" onclick={() => (form = { name: null })}>Add source</Button>
  </div>
  {#if !app.sources.length}
    <EmptyState message="No sources. Press “Add source” to add a subscription." />
  {:else}
    <table>
      <thead>
        <tr><th>Name</th><th>Last update</th><th>Used by</th><th></th></tr>
      </thead>
      <tbody>
        {#each app.sources as source (source.name)}
          <tr>
            <td>{source.name}</td>
            <td title={source.updated ? new Date(source.updated).toLocaleString() : undefined}>
              {source.updated ? relative(source.updated) : "unknown"}
            </td>
            <td>{source.builds.join(", ") || "-"}</td>
            <td class="actions">
              <Button onclick={() => update(source.name)}>Update</Button>
              <Button onclick={() => (form = { name: source.name })}>Edit</Button>
              <Button variant="danger" onclick={() => remove(source)}>Remove</Button>
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
  <WarningList {warnings} />
</div>

{#if form}
  <SourceForm name={form.name} onclose={() => (form = null)} onwarnings={(list) => (warnings = list)} />
{/if}
