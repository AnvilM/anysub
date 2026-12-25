<script lang="ts">
  import { untrack } from "svelte";
  import { Builds, Scenarios } from "../lib/api";
  import { call, errorMessage } from "../lib/call";
  import Button from "../lib/components/Button.svelte";
  import ErrorText from "../lib/components/ErrorText.svelte";
  import IconButton from "../lib/components/IconButton.svelte";
  import Modal from "../lib/components/Modal.svelte";
  import { app } from "../lib/store.svelte";
  import { success } from "../lib/toasts.svelte";
  import type { BuildItem } from "../lib/types";

  let {
    build,
    scenario: preset,
    onsaved,
    onclose,
  }: {
    build: BuildItem | null;
    /** The scenario a new build starts with. */
    scenario?: string;
    onsaved?: (name: string, scenario: string) => void;
    onclose: () => void;
  } = $props();

  // The form starts from the build as it was when the dialog opened.
  const initial = untrack(() => build);
  let name = $state(initial?.name ?? "");
  let sources = $state<string[]>([...(initial?.sources ?? [])]);
  let scenario = $state(initial?.scenario ?? untrack(() => preset) ?? "");
  let output = $state(initial?.output ?? "");
  let validate = $state(initial?.validate ?? true);
  let error = $state("");

  // Chosen sources come first, in their order.
  const listed = $derived([...sources, ...app.sources.map((s) => s.name).filter((n) => !sources.includes(n))]);

  function toggle(source: string, on: boolean) {
    sources = on ? [...sources, source] : sources.filter((item) => item !== source);
  }

  function move(index: number, step: number) {
    const next = [...sources];
    [next[index], next[index + step]] = [next[index + step], next[index]];
    sources = next;
  }

  async function browse() {
    let target = "sing-box";
    if (scenario) {
      const text = await call(() => Scenarios.Read(scenario));
      target = text?.match(/^target:\s*["']?([a-z-]+)/m)?.[1] ?? target;
    }
    const path = await call(() => Builds.BrowseOutput(name, target));
    if (typeof path === "string" && path) output = path;
  }

  async function save() {
    error = "";
    const input = { name, sources: $state.snapshot(sources), scenario, output, validate };
    try {
      await (initial ? Builds.Save(input) : Builds.Add(input));
      success(`Build “${name}” saved`);
      delete app.tests[name];
      onsaved?.(name, scenario);
      onclose();
    } catch (cause) {
      error = errorMessage(cause);
    }
  }
</script>

<Modal title={initial ? "Edit build" : "Add build"} {onclose}>
  <label class="field">Name <input readonly={!!initial} bind:value={name} /></label>
  <fieldset class="field">
    <legend>Sources</legend>
    {#each listed as source (source)}
      {@const index = sources.indexOf(source)}
      <div class="row">
        <label class="check grow">
          <input type="checkbox" checked={index >= 0}
            onchange={(event) => toggle(source, event.currentTarget.checked)} />
          {source}
        </label>
        {#if index >= 0}
          <IconButton icon="up" label={`Move ${source} up`} disabled={index === 0} onclick={() => move(index, -1)} />
          <IconButton icon="down" label={`Move ${source} down`} disabled={index === sources.length - 1}
            onclick={() => move(index, 1)} />
        {/if}
      </div>
    {:else}
      <p class="muted">No sources. Add a subscription first.</p>
    {/each}
  </fieldset>
  <label class="field">
    Scenario
    <select bind:value={scenario}>
      <option value="">Default: sing-box, no rules</option>
      {#each app.scenarios as item (item)}<option value={item}>{item}</option>{/each}
    </select>
  </label>
  <label class="field">
    Output path
    <span class="row">
      <input class="grow" bind:value={output} placeholder="<config dir>/results/<name>.json (.txt for links)" />
      <Button onclick={browse}>Browse</Button>
    </span>
  </label>
  <label class="check"><input type="checkbox" bind:checked={validate} /> Validate before writing</label>
  {#if error}<ErrorText text={error} />{/if}
  {#snippet footer()}
    <Button onclick={onclose}>Cancel</Button>
    <Button variant="primary" disabled={!name || !sources.length} onclick={save}>Save</Button>
  {/snippet}
</Modal>
