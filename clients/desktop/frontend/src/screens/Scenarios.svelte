<script lang="ts">
  import { onMount } from "svelte";
  import { Scenarios } from "../lib/api";
  import { call, errorMessage } from "../lib/call";
  import Button from "../lib/components/Button.svelte";
  import CodeEditor from "../lib/components/CodeEditor.svelte";
  import EmptyState from "../lib/components/EmptyState.svelte";
  import ErrorText from "../lib/components/ErrorText.svelte";
  import { insert, snippets } from "../lib/snippets";
  import { app, ask, guard } from "../lib/store.svelte";
  import { failure, success } from "../lib/toasts.svelte";
  import NewScenarioDialog from "./NewScenarioDialog.svelte";
  import PreviewDrawer from "./PreviewDrawer.svelte";

  let tab = $state<"Scenarios" | "Templates">("Scenarios");
  let current = $state("");
  let text = $state("");
  let saved = $state("");
  let error = $state("");
  let creating = $state(false);
  let previewing = $state(false);
  let chosen = $state("");

  const scenarios = $derived(tab === "Scenarios");
  const files = $derived(scenarios ? app.scenarios : app.templates);
  const dirty = $derived(!!current && text !== saved);
  const build = $derived(app.builds.find((item) => item.name === chosen)?.name ?? app.builds[0]?.name);

  async function mayLeave() {
    return !dirty || (await ask({
      title: "Discard changes?",
      message: `“${current}” has unsaved changes.`,
      action: "Discard",
      danger: true,
    }));
  }

  onMount(() => {
    guard.leave = mayLeave;
    return () => (guard.leave = null);
  });

  function close() {
    current = text = saved = error = "";
  }

  async function open(file: string) {
    const content = await call(() => (scenarios ? Scenarios.Read(file) : Scenarios.ReadTemplate(file)));
    if (content === undefined) return;
    // A call without a value gives true; an empty file is an empty string.
    current = file;
    text = saved = typeof content === "string" ? content : "";
    error = "";
  }

  async function choose(file: string) {
    if (file !== current && (await mayLeave())) await open(file);
  }

  async function switchTab(next: typeof tab) {
    if (next === tab || !(await mayLeave())) return;
    close();
    tab = next;
  }

  async function save() {
    if (!current) return;
    error = "";
    const content = text;
    try {
      await (scenarios ? Scenarios.Save(current, content) : Scenarios.SaveTemplate(current, content));
      saved = content;
      success("Saved");
    } catch (cause) {
      error = errorMessage(cause);
    }
  }

  async function check() {
    error = "";
    try {
      await Scenarios.Check(text);
      success("The scenario is valid");
    } catch (cause) {
      error = errorMessage(cause);
    }
  }

  async function remove() {
    const file = current;
    const yes = await ask({ title: `Delete “${file}”?`, message: "The file is deleted.", action: "Delete", danger: true });
    if (!yes) return;
    if (await call(() => (scenarios ? Scenarios.Delete(file) : Scenarios.DeleteTemplate(file)))) close();
  }

  function add(label: string) {
    const snippet = snippets.find((item) => item.label === label);
    if (!snippet) return;
    const next = insert(text, snippet);
    if (next === null) failure(`Add “${label}” by hand: the text already has “${snippet.key}” in a form that cannot take it.`);
    else text = next;
  }

  async function created(name: string | null) {
    creating = false;
    if (name && (await mayLeave())) {
      tab = "Scenarios";
      await open(name);
    }
  }

  function keydown(event: KeyboardEvent) {
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "s") {
      event.preventDefault();
      if (!app.question) void save();
    }
  }
</script>

<svelte:window onkeydown={keydown} />

<div class="screen full">
  <div class="row">
    <h1 class="grow">Scenarios</h1>
    <Button variant="primary" onclick={() => (creating = true)}>New scenario</Button>
  </div>
  <div class="row" role="tablist">
    {#each ["Scenarios", "Templates"] as const as item}
      <button type="button" role="tab" class="item" aria-selected={tab === item} onclick={() => switchTab(item)}>
        {item}
      </button>
    {/each}
  </div>
  <div class="panes">
    <ul class="card">
      {#each files as file (file)}
        <li>
          <button type="button" class="item" aria-current={file === current} onclick={() => choose(file)}>
            {file}
            {#if file === current && dirty}<span title="Unsaved changes" aria-label="Unsaved changes">●</span>{/if}
          </button>
        </li>
      {:else}
        <li class="muted">{scenarios ? "Press “New scenario”." : "A local proxy starter creates one."}</li>
      {/each}
    </ul>
    {#if current}
      <div class="grow screen">
        <div class="row">
          <Button variant="primary" disabled={!dirty} onclick={save}>Save</Button>
          {#if scenarios}
            <Button onclick={check}>Check</Button>
            <select aria-label="Build for the preview" value={build} disabled={!build}
              onchange={(event) => (chosen = event.currentTarget.value)}>
              {#each app.builds as item (item.name)}<option>{item.name}</option>{/each}
            </select>
            <Button disabled={!build} onclick={() => (previewing = true)}>Preview with build</Button>
            <select aria-label="Insert" value=""
              onchange={(event) => {
                add(event.currentTarget.value);
                event.currentTarget.value = "";
              }}>
              <option value="" disabled>Insert</option>
              {#each snippets as item}<option>{item.label}</option>{/each}
            </select>
          {/if}
          <span class="grow"></span>
          <Button variant="danger" onclick={remove}>Delete</Button>
        </div>
        <CodeEditor label={current} bind:value={text} />
        {#if error}<ErrorText text={error} />{/if}
      </div>
    {:else}
      <div class="grow">
        <EmptyState message="Choose a file on the left, or press “New scenario”." />
      </div>
    {/if}
  </div>
</div>

{#if creating}<NewScenarioDialog onclose={created} />{/if}
{#if previewing && build}
  <PreviewDrawer title={`Preview with ${build}`} load={() => Scenarios.Preview(build, text)}
    onclose={() => (previewing = false)} />
{/if}

<style>
  .full { flex: 1; min-height: 0; }
  .panes { display: flex; gap: 12px; flex: 1; min-height: 0; }
  .panes .screen { min-height: 0; }
  ul { width: 220px; flex: none; margin: 0; list-style: none; overflow: auto; overflow-wrap: anywhere; }
  .item {
    font: inherit;
    color: var(--text);
    background: none;
    border: 0;
    border-radius: 6px;
    padding: 4px 8px;
    text-align: left;
    cursor: pointer;
  }
  ul .item { width: 100%; }
  [aria-current="true"], [aria-selected="true"] { background: var(--surface); color: var(--accent); font-weight: 600; }
  ul [aria-current="true"] { background: var(--bg); }
</style>
