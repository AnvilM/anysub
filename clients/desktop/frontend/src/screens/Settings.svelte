<script lang="ts">
  import { onMount } from "svelte";
  import { Settings } from "../lib/api";
  import { call } from "../lib/call";
  import Button from "../lib/components/Button.svelte";
  import Spinner from "../lib/components/Spinner.svelte";
  import { app, savePrefs } from "../lib/store.svelte";
  import { success } from "../lib/toasts.svelte";
  import type { SettingsData } from "../lib/types";

  const engines = [
    { target: "sing-box", key: "singBox" },
    { target: "xray", key: "xray" },
  ] as const;

  let data = $state<SettingsData | null>(null);
  let loading = $state(true);
  // Timeouts are edited in seconds, DoH endpoints as one text.
  let httpTimeout = $state(0);
  let dnsTimeout = $state(0);
  let doh = $state("");

  const prefs = app.prefs;
  let theme = $state(prefs?.theme ?? "system");
  let closeToTray = $state(prefs?.closeToTray ?? false);
  let testUrl = $state(prefs?.testUrl ?? "");
  let testTimeout = $state((prefs?.testTimeoutMs ?? 5000) / 1000);

  let deferred = $state(false);

  onMount(async () => {
    const stored = await call(() => Settings.Get());
    if (stored) {
      data = stored;
      httpTimeout = stored.httpTimeoutMs / 1000;
      dnsTimeout = stored.dnsTimeoutMs / 1000;
      doh = stored.doh.join("\n");
    }
    loading = false;
  });

  const milliseconds = (seconds: number | null) => Math.round((seconds ?? 0) * 1000);

  function status(target: string) {
    const engine = app.engines.find((item) => item.target === target);
    if (!engine) return "";
    if (!engine.found) return "Not found";
    return engine.error ? "Found, version unknown" : engine.version;
  }

  async function browse(target: string, key: "singBox" | "xray") {
    const path = await call(() => Settings.BrowseEngine(target));
    if (typeof path === "string" && path && data) data[key] = path;
  }

  async function save() {
    if (!data) return;
    deferred = false;
    const next: SettingsData = {
      ...$state.snapshot(data),
      httpTimeoutMs: milliseconds(httpTimeout),
      dnsTimeoutMs: milliseconds(dnsTimeout),
      doh: doh.split("\n").map((line) => line.trim()).filter(Boolean),
    };
    // The change event of the save reloads the preferences and the engines.
    if (!(await call(() => Settings.Save(next)))) return;
    if (app.prefs && !(await savePrefs({ theme, closeToTray, testUrl: testUrl.trim(), testTimeoutMs: milliseconds(testTimeout) }))) {
      return;
    }
    deferred = app.session?.status === "running";
    success("Settings saved");
  }
</script>

<div class="screen">
  <h1>Settings</h1>
  {#if loading}
    <Spinner />
  {:else if data}
    <section class="card form">
      <h2>Engines</h2>
      {#each engines as { target, key } (target)}
        <div class="field">
          <label for={`engine-${key}`}>{target}</label>
          <span class="row">
            <input id={`engine-${key}`} class="grow mono" spellcheck="false" bind:value={data[key]} />
            <Button onclick={() => browse(target, key)}>Browse</Button>
          </span>
          <span class={status(target) === "Not found" ? "bad" : "muted"}>{status(target)}</span>
        </div>
      {/each}
      {#if app.platform?.os === "darwin"}
        <p class="muted">Applications started from Finder do not see the shell PATH, so give a full path.</p>
      {/if}
    </section>

    <section class="card form">
      <h2>Downloads</h2>
      <label class="field">Timeout, seconds <input type="number" min="1" step="any" bind:value={httpTimeout} /></label>
      <label class="field">User-Agent <input bind:value={data.userAgent} /></label>
      <label class="check"><input type="checkbox" bind:checked={data.followRedirects} /> Follow redirects</label>
      <label class="check"><input type="checkbox" bind:checked={data.gzip} /> Accept gzip</label>
    </section>

    <section class="card form">
      <h2>DNS</h2>
      <label class="field">Timeout, seconds <input type="number" min="1" step="any" bind:value={dnsTimeout} /></label>
      <label class="field">
        DNS over HTTPS endpoints, one per line
        <textarea class="mono" rows="3" spellcheck="false" bind:value={doh}></textarea>
      </label>
    </section>

    {#if app.prefs}
      <section class="card form">
        <h2>Application</h2>
        <label class="field">
          Theme
          <select bind:value={theme}>
            <option value="system">System</option>
            <option value="light">Light</option>
            <option value="dark">Dark</option>
          </select>
        </label>
        <label class="check">
          <input type="checkbox" bind:checked={closeToTray} /> Keep running in the tray when the window is closed
        </label>
        <label class="field">
          Latency test URL
          <input bind:value={testUrl} placeholder="https://www.gstatic.com/generate_204" spellcheck="false" />
        </label>
        <label class="field">
          Latency timeout, seconds
          <input type="number" min="1" step="any" bind:value={testTimeout} />
        </label>
      </section>
    {/if}

    <div class="row">
      <Button variant="primary" onclick={save}>Save</Button>
      {#if deferred}<span class="muted" role="status">Applies at the next start</span>{/if}
    </div>
  {/if}

  {#if app.platform}
    <footer class="row muted">
      <span class="grow">Configuration directory: <span class="mono">{app.platform.configDir}</span></span>
      <Button onclick={() => call(() => Settings.OpenConfigDir())}>Open folder</Button>
    </footer>
  {/if}
</div>

<style>
  section { max-width: 640px; flex: none; }
  h2 { margin: 0; }
</style>
