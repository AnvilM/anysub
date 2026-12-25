<script lang="ts">
  import { Builds } from "../lib/api";
  import { call } from "../lib/call";
  import Button from "../lib/components/Button.svelte";
  import EmptyState from "../lib/components/EmptyState.svelte";
  import WarningList from "../lib/components/WarningList.svelte";
  import { app, ask } from "../lib/store.svelte";
  import { failure, success } from "../lib/toasts.svelte";
  import type { BuildItem, Warning } from "../lib/types";
  import BuildForm from "./BuildForm.svelte";
  import PreviewDrawer from "./PreviewDrawer.svelte";

  let form = $state<{ build: BuildItem | null } | null>(null);
  let previewed = $state("");
  let warnings = $state<Warning[]>([]);

  async function write(name: string) {
    const result = await call(() => Builds.Write(name));
    if (!result) return;
    warnings = result.warnings;
    if (result.error) failure(result.error);
    else success(`Written to ${result.path}`);
  }

  async function remove(name: string) {
    const yes = await ask({
      title: `Remove “${name}”?`,
      message: "The build is deleted. Its result file is kept.",
      action: "Remove",
      danger: true,
    });
    if (yes && (await call(() => Builds.Remove(name)))) success("Build removed");
  }
</script>

<div class="screen">
  <div class="row">
    <h1 class="grow">Builds</h1>
    <Button variant="primary" onclick={() => (form = { build: null })}>Add build</Button>
  </div>
  {#if !app.builds.length}
    <EmptyState message="No builds. Press “Add build” to combine sources with a scenario." />
  {:else}
    <table>
      <thead>
        <tr><th>Name</th><th>Sources</th><th>Scenario</th><th>Validate</th><th>Output</th><th></th></tr>
      </thead>
      <tbody>
        {#each app.builds as build (build.name)}
          <tr>
            <td>{build.name}</td>
            <td>{build.sources.join(", ")}</td>
            <td>{build.scenario || "default"}</td>
            <td>{build.validate ? "yes" : "no"}</td>
            <td class="mono">{build.output}</td>
            <td class="actions">
              <Button onclick={() => write(build.name)}>Write</Button>
              <Button onclick={() => (previewed = build.name)}>Preview</Button>
              <Button onclick={() => (form = { build })}>Edit</Button>
              <Button variant="danger" onclick={() => remove(build.name)}>Remove</Button>
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
  <WarningList {warnings} />
</div>

{#if form}
  <BuildForm build={form.build} onclose={() => (form = null)} />
{/if}
{#if previewed}
  <PreviewDrawer title={`Preview: ${previewed}`} load={() => Builds.Preview(previewed)} onclose={() => (previewed = "")} />
{/if}
