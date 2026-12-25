import { Events } from "@wailsio/runtime";
import { Builds, Scenarios, Session, Settings, Sources, type Cancellable } from "./api";
import { call } from "./call";
import { failure } from "./toasts.svelte";
import type * as t from "./types";

export type Screen = "home" | "sources" | "builds" | "scenarios" | "logs" | "settings";

export interface Question {
  title: string;
  message: string;
  action: string;
  danger?: boolean;
  answer: (yes: boolean) => void;
}

export interface TestRun {
  results: Record<string, t.TestItem>;
  notice: string;
  warnings: t.Warning[];
}

const logLines = 2000;

export const app = $state({
  screen: "home" as Screen,
  question: null as Question | null,
  loaded: false,
  sources: [] as t.SourceItem[],
  builds: [] as t.BuildItem[],
  scenarios: [] as string[],
  templates: [] as string[],
  prefs: null as t.Prefs | null,
  platform: null as t.PlatformInfo | null,
  engines: [] as t.EngineStatus[],
  session: null as t.SessionState | null,
  tests: {} as Record<string, TestRun>,
  testing: null as string | null,
  /** The build whose local proxy address Home shows. */
  proxyHint: "",
  logs: [] as string[],
  /** Counts mutations, so that screens reload what they derive from the files. */
  revision: 0,
});

/** Asks before the current screen is left; set by a screen with unsaved work. */
export const guard: { leave: (() => Promise<boolean>) | null } = { leave: null };

export function ask(question: Omit<Question, "answer">): Promise<boolean> {
  return new Promise((resolve) => {
    app.question = {
      ...question,
      answer: (yes) => {
        app.question = null;
        resolve(yes);
      },
    };
  });
}

export async function navigate(screen: Screen) {
  if (screen === app.screen || (guard.leave && !(await guard.leave()))) return;
  app.screen = screen;
}

async function loadSources() {
  app.sources = (await call(() => Sources.List())) ?? app.sources;
}
async function loadBuilds() {
  app.builds = (await call(() => Builds.List())) ?? app.builds;
}
async function loadScenarios() {
  app.scenarios = (await call(() => Scenarios.List())) ?? app.scenarios;
  app.templates = (await call(() => Scenarios.Templates())) ?? app.templates;
}
async function loadEngines() {
  app.engines = (await call(() => Settings.Engines())) ?? app.engines;
}
async function loadPrefs() {
  app.prefs = (await call(() => Settings.Prefs())) ?? app.prefs;
}

export async function savePrefs(change: Partial<t.Prefs>): Promise<boolean> {
  if (!app.prefs) return false;
  const prefs = { ...app.prefs, ...change };
  if (!(await call(() => Settings.SavePrefs(prefs)))) return false;
  app.prefs = prefs;
  return true;
}

let testCall: Cancellable<t.TestSummary> | null = null;

export async function startTest(build: string) {
  if (app.testing) return;
  app.testing = build;
  app.tests[build] = { results: {}, notice: "", warnings: [] };
  const summary = await call(() => (testCall = Session.Test(build)));
  if (summary) {
    Object.assign(app.tests[build] ?? {}, { notice: summary.notice, warnings: summary.warnings });
    if (summary.error) failure(summary.error);
  }
  testCall = null;
  app.testing = null;
}

export function cancelTest() {
  testCall?.cancel();
}

export async function init() {
  Events.On("session:state", (event: { data: t.SessionState }) => {
    app.session = event.data;
  });
  Events.On("session:log", (event: { data: string[] }) => {
    app.logs = [...app.logs, ...event.data].slice(-logLines);
  });
  Events.On("test:result", (event: { data: t.TestItem }) => {
    const item = event.data;
    const run = app.tests[item.build];
    if (run) run.results[item.tag] = item;
  });
  Events.On("data:changed", (event: { data: string }) => {
    app.revision++;
    switch (event.data) {
      case "sources":
        void loadSources();
        break;
      case "builds":
        // The sources list names the builds using each one.
        void loadBuilds();
        void loadSources();
        break;
      case "scenarios":
        void loadScenarios();
        void loadBuilds();
        break;
      case "settings":
        void loadPrefs();
        void loadEngines();
        break;
    }
  });
  await Promise.all([loadPrefs(), loadSources(), loadBuilds(), loadScenarios()]);
  app.platform = (await call(() => Settings.Platform())) ?? null;
  app.session = (await call(() => Session.State())) ?? null;
  app.logs = (await call(() => Session.Logs())) ?? [];
  app.loaded = true;
  await loadEngines();
}
