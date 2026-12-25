<script lang="ts">
  import { Clipboard } from "@wailsio/runtime";
  import { Builds, Scenarios, Session, Settings } from "../lib/api";
  import { call } from "../lib/call";
  import Button from "../lib/components/Button.svelte";
  import EmptyState from "../lib/components/EmptyState.svelte";
  import ErrorText from "../lib/components/ErrorText.svelte";
  import Spinner from "../lib/components/Spinner.svelte";
  import WarningList from "../lib/components/WarningList.svelte";
  import { app, ask, cancelTest, navigate, savePrefs, startTest } from "../lib/store.svelte";
  import { failure, success } from "../lib/toasts.svelte";
  import type { Outbounds, Result } from "../lib/types";
  import BuildForm from "./BuildForm.svelte";
  import NewScenarioDialog from "./NewScenarioDialog.svelte";
  import Onboarding from "./Onboarding.svelte";
  import OutboundTable from "./OutboundTable.svelte";
  import SourceForm from "./SourceForm.svelte";

  const build = $derived(app.builds.find((item) => item.name === app.prefs?.build) ?? app.builds[0]);
  const links = $derived(build?.target === "links");
  const engine = $derived(app.engines.find((item) => item.target === build?.target));
  const missing = $derived(engine && !engine.found ? engine.target : "");
  const session = $derived(app.session?.build === build?.name ? app.session : null);
  const status = $derived(session?.status ?? "stopped");
  const run = $derived(build ? app.tests[build.name] : undefined);

  let outbounds = $state<Outbounds | null>(null);
  let selecting = $state(false);
  let dialog = $state<"source" | "scenario" | "build" | null>(null);
  let now = $state(Date.now());

  const selected = $derived(outbounds?.nodes.find((node) => node.selected));

  // Outbounds follow the build and the files.
  $effect(() => {
    const name = build?.name;
    void app.revision;
    if (!name) return;
    const request = Builds.Outbounds(name);
    let stale = false;
    void call(() => request).then((value) => {
      if (value && !stale) outbounds = value;
    });
    return () => {
      stale = true;
      request.cancel();
    };
  });

  $effect(() => {
    const timer = setInterval(() => (now = Date.now()), 1000);
    return () => clearInterval(timer);
  });

  const uptime = $derived.by(() => {
    if (!session?.startedAt) return "";
    const seconds = Math.max(0, Math.floor((now - Date.parse(session.startedAt)) / 1000));
    return [Math.floor(seconds / 3600), Math.floor(seconds / 60) % 60, seconds % 60]
      .map((part) => String(part).padStart(2, "0"))
      .join(":");
  });

  async function choose(name: string) {
    if (build && build.name !== name) delete app.tests[build.name];
    outbounds = null;
    await savePrefs({ build: name });
  }

  async function restartElevated() {
    const yes = await ask({
      title: "Administrator rights needed",
      message: "This configuration has a TUN interface. Restart the application as administrator?",
      action: "Restart as administrator",
    });
    if (yes) await call(() => Settings.RestartElevated());
  }

  async function report(result: Result | undefined) {
    if (!result?.error) return;
    failure(result.error);
    if ((await call(() => Session.State()))?.needsElevation) await restartElevated();
  }

  const start = async () => report(await call(() => Session.Start(build.name)));
  const stop = () => call(() => Session.Stop());
  const clear = async () => report(await call(() => Session.ClearSelection(build.name)));

  // The first selection ever is confirmed, because it adds a TUN interface.
  async function confirmTUN() {
    if (app.prefs?.tunConfirmed) return true;
    const yes = await ask({
      title: "Select an outbound?",
      message:
        "Selecting an outbound adds a TUN interface that routes all system traffic through it. Administrator rights are needed.",
      action: "Select",
    });
    return yes && (await savePrefs({ tunConfirmed: true }));
  }

  // A build made during onboarding on a local proxy starter gets a hint.
  async function built(name: string, scenario: string) {
    if (!scenario) return;
    const text = await call(() => Scenarios.Read(scenario));
    if (typeof text === "string" && text.includes("/local-proxy.json")) app.proxyHint = name;
  }

  const steps = $derived([
    { title: "Add a subscription", action: "Add source", done: app.sources.length > 0, open: () => (dialog = "source") },
    {
      title: "Create a “Local proxy” scenario",
      action: "New scenario",
      done: app.scenarios.length > 0,
      open: () => (dialog = "scenario"),
    },
    { title: "Create a build", action: "Add build", done: app.builds.length > 0, open: () => (dialog = "build") },
  ]);
  const onboarding = $derived(!app.sources.length || !app.builds.length);

  async function select(tag: string) {
    if (selecting || !(await confirmTUN())) return;
    selecting = true;
    await report(await call(() => Session.Select(build.name, tag)));
    selecting = false;
  }

  async function copyLinks() {
    const result = await call(() => Builds.Links(build.name));
    if (!result) return;
    if (result.error) return failure(result.error);
    if (await call(() => Clipboard.SetText(result.links))) success("Links copied");
  }
</script>

<div class="screen">
  <h1>Home</h1>
  {#if onboarding}
    <Onboarding {steps} />
  {/if}
  {#if build}
    <div class="row">
      <label class="row">
        Build
        <select value={build.name} onchange={(event) => choose(event.currentTarget.value)}>
          {#each app.builds as item (item.name)}<option>{item.name}</option>{/each}
        </select>
      </label>
      <span class="grow"></span>
      {#if !links}
        {#if app.testing === build.name}
          <Button onclick={cancelTest}><Spinner /> Cancel</Button>
        {:else}
          <Button disabled={!!missing || !!app.testing} onclick={() => void startTest(build.name)}>Test all</Button>
        {/if}
      {/if}
    </div>

    {#if links}
      <div class="row"><Button variant="primary" onclick={copyLinks}>Copy links</Button></div>
    {:else}
      <div class="card screen" aria-live="polite">
        <div class="row">
          <span class="grow">
            {#if status === "running" && session}
              <span class="good">●</span> Running - {session.engine} {session.version} - {uptime}
            {:else if status === "starting"}
              <Spinner /> Starting...
            {:else if status === "stopping"}
              <Spinner /> Stopping...
            {:else if status === "failed"}
              <span class="bad">✕ Failed</span>
            {:else}
              <span class="muted">○ Stopped</span>
              {#if app.session?.status === "running"}
                <span class="muted">(starting stops “{app.session.build}”)</span>
              {/if}
            {/if}
          </span>
          {#if status === "running"}
            <Button onclick={stop}>Stop</Button>
          {:else if status === "stopped" || status === "failed"}
            {#if status === "failed"}<Button onclick={() => navigate("logs")}>Show logs</Button>{/if}
            <Button variant="primary" disabled={!!missing || selecting} onclick={start}>Start</Button>
          {:else}
            <Button disabled onclick={() => {}}>{status === "starting" ? "Start" : "Stop"}</Button>
          {/if}
        </div>
        {#if session?.error}
          <ErrorText text={session.error} />
          {@const command = session.error.split("\n").find((line) => line.startsWith("sudo setcap"))}
          {#if command}
            <div class="row">
              <Button onclick={async () => {
                if (await call(() => Clipboard.SetText(command))) success("Command copied");
              }}>Copy command</Button>
            </div>
          {/if}
        {/if}
        {#if session?.needsElevation}
          <div class="row"><Button onclick={restartElevated}>Restart as administrator</Button></div>
        {/if}
        {#if selected}
          <div class="row">
            <span class="grow">Selected: {selected.tag}{outbounds?.tun ? " (all traffic via TUN)" : ""}</span>
            <Button disabled={selecting} onclick={clear}>Clear</Button>
          </div>
        {/if}
      </div>
    {/if}

    {#if missing}
      <div class="card row">
        <span class="grow bad">{missing} binary not found</span>
        <Button onclick={() => navigate("settings")}>Open Settings</Button>
      </div>
    {/if}
    {#if app.proxyHint === build.name}
      <p class="card">Point your apps to <span class="mono">127.0.0.1:2080</span></p>
    {/if}
    {#if run?.notice}<p class="medium">{run.notice}</p>{/if}

    {#if !outbounds}
      <Spinner />
    {:else}
      {#if outbounds.error}<ErrorText text={outbounds.error} />{/if}
      {#if outbounds.ready}
        <EmptyState message="This source returned a ready config" />
      {:else if !outbounds.error}
        <OutboundTable nodes={outbounds.nodes} results={run?.results ?? {}} latency={!links}
          selectable={!links} busy={selecting} onselect={select} />
      {/if}
      <WarningList warnings={[...outbounds.warnings, ...(run?.warnings ?? [])]} />
    {/if}
  {/if}
</div>

{#if dialog === "source"}
  <SourceForm name={null} onclose={() => (dialog = null)} />
{:else if dialog === "scenario"}
  <NewScenarioDialog onclose={() => (dialog = null)} />
{:else if dialog === "build"}
  <BuildForm build={null} scenario={app.scenarios[0]} onsaved={built} onclose={() => (dialog = null)} />
{/if}
