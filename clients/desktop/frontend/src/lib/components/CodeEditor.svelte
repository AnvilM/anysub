<script lang="ts">
  let { value = $bindable(), label }: { value: string; label: string } = $props();

  let gutter: HTMLPreElement;
  let escaped = false;

  const numbers = $derived(value.split("\n").map((_, i) => i + 1).join("\n"));

  // Tab inserts two spaces; Esc followed by Tab moves the focus on.
  function keydown(event: KeyboardEvent) {
    if (event.key === "Tab" && !event.shiftKey && !escaped) {
      event.preventDefault();
      const area = event.currentTarget as HTMLTextAreaElement;
      area.setRangeText("  ", area.selectionStart, area.selectionEnd, "end");
      value = area.value;
    }
    escaped = event.key === "Escape";
  }
</script>

<div class="editor">
  <pre class="gutter muted" bind:this={gutter} aria-hidden="true">{numbers}</pre>
  <textarea aria-label={label} spellcheck="false" wrap="off" bind:value onkeydown={keydown}
    onscroll={(event) => (gutter.scrollTop = event.currentTarget.scrollTop)}></textarea>
</div>

<style>
  .editor { display: flex; flex: 1; min-height: 0; border: 1px solid var(--border); background: var(--surface); }
  .gutter, textarea { font-family: var(--mono); font-size: 13px; line-height: 18px; padding: 8px; }
  .gutter { overflow: hidden; text-align: right; white-space: pre; min-width: 44px; }
  textarea { flex: 1; border: 0; border-radius: 0; resize: none; white-space: pre; }
</style>
