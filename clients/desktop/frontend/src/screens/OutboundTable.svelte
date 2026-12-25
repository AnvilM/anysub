<script lang="ts">
  import Icon from "../lib/components/Icon.svelte";
  import IconButton from "../lib/components/IconButton.svelte";
  import type { Node, TestItem } from "../lib/types";

  let {
    nodes,
    results,
    latency,
    selectable,
    busy,
    onselect,
  }: {
    nodes: Node[];
    results: Record<string, TestItem>;
    latency: boolean;
    selectable: boolean;
    busy: boolean;
    onselect: (tag: string) => void;
  } = $props();

  let search = $state("");
  let sort = $state<"order" | "latency" | "tag">("order");
  let open = $state<Record<string, boolean>>({});
  let details = $state<Record<string, boolean>>({});

  // Outbounds the test reports and the build does not describe come from templates.
  const all = $derived([
    ...nodes,
    ...Object.keys(results)
      .filter((tag) => !nodes.some((node) => node.tag === tag))
      .map((tag): Node => ({ tag, type: "template", server: "", port: 0, members: [], selected: false })),
  ]);

  // Failures and untested outbounds are last.
  const rank = (tag: string) => results[tag]?.latencyMs ?? Number.MAX_SAFE_INTEGER;

  const rows = $derived.by(() => {
    const needle = search.trim().toLowerCase();
    const found = all.filter((node) => `${node.tag} ${node.type} ${node.server}`.toLowerCase().includes(needle));
    if (sort === "latency") found.sort((a, b) => rank(a.tag) - rank(b.tag));
    if (sort === "tag") found.sort((a, b) => a.tag.localeCompare(b.tag));
    return found;
  });

  const grade = (ms: number) => (ms < 200 ? "good" : ms < 500 ? "medium" : "bad");
  const columns = $derived(latency ? 4 : 3);
</script>

<div class="row">
  <input class="grow" type="search" placeholder="Search..." aria-label="Search outbounds" bind:value={search} />
  <label class="row">
    Sort
    <select bind:value={sort}>
      <option value="order">Config order</option>
      {#if latency}<option value="latency">Latency</option>{/if}
      <option value="tag">Tag</option>
    </select>
  </label>
</div>

<table>
  <thead>
    <tr>
      <th>Tag</th>
      <th>Type</th>
      <th>Server</th>
      {#if latency}<th>Latency</th>{/if}
    </tr>
  </thead>
  <tbody>
    {#each rows as node (node.tag)}
      {@const result = results[node.tag]}
      {@const canSelect = selectable && !busy && node.type !== "template"}
      <tr class:selected={node.selected} class:clickable={canSelect}
        onclick={() => canSelect && onselect(node.tag)}>
        <td>
          {#if node.members.length}
            <span onclick={(event) => event.stopPropagation()} role="presentation">
              <IconButton icon={open[node.tag] ? "down" : "right"} label={`Members of ${node.tag}`}
                onclick={() => (open[node.tag] = !open[node.tag])} />
            </span>
          {/if}
          {#if selectable && node.type !== "template"}
            <!-- The click of the button reaches the row, which selects. -->
            <button type="button" class="tag" disabled={busy} aria-pressed={node.selected}>
              {#if node.selected}<Icon name="check" />{/if}
              {node.tag}
            </button>
          {:else}
            {node.tag}
          {/if}
        </td>
        <td>{node.type}{node.members.length ? ` (${node.members.length})` : ""}</td>
        <td>{node.server ? `${node.server}:${node.port}` : "-"}</td>
        {#if latency}
          <td>
            {#if result?.latencyMs != null}
              <span class={grade(result.latencyMs)}>{result.latencyMs} ms</span>
            {:else if result}
              <button type="button" class="tag bad" title={result.error} aria-expanded={!!details[node.tag]}
                onclick={(event) => {
                  event.stopPropagation();
                  details[node.tag] = !details[node.tag];
                }}>error</button>
            {/if}
          </td>
        {/if}
      </tr>
      {#if details[node.tag] && result?.error}
        <tr><td colspan={columns}><pre class="bad">{result.error}</pre></td></tr>
      {/if}
      {#if open[node.tag]}
        {#each node.members as member}
          <tr class="muted"><td colspan={columns}><span class="member">{member}</span></td></tr>
        {/each}
      {/if}
    {:else}
      <tr><td colspan={columns} class="muted">No outbound matches. Change the search or the build.</td></tr>
    {/each}
  </tbody>
</table>

<style>
  .clickable { cursor: pointer; }
  .selected { font-weight: 600; }
  .tag { font: inherit; color: inherit; background: none; border: 0; padding: 0 4px; cursor: inherit; }
  .tag.bad { color: var(--bad); cursor: pointer; text-decoration: underline; }
  .member { padding-left: 32px; }
</style>
