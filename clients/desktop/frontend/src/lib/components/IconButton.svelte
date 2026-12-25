<script lang="ts">
  import Icon, { type IconName } from "./Icon.svelte";

  let {
    icon,
    label,
    disabled = false,
    onclick,
  }: { icon: IconName; label: string; disabled?: boolean; onclick: () => void } = $props();
</script>

<button type="button" aria-label={label} title={label} {disabled} {onclick}>
  <Icon name={icon} />
</button>

<style>
  button {
    display: inline-flex;
    color: var(--muted);
    background: none;
    border: 0;
    border-radius: 6px;
    padding: 4px;
    cursor: pointer;
  }
  button:disabled { opacity: 0.4; cursor: default; }
</style>
