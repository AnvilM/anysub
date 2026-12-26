// The only module that imports the Wails bindings and runtime events.
import { Events } from '@wailsio/runtime'
import type { QueryClient } from '@tanstack/vue-query'
import {
  BuildsService,
  LatencyService,
  PreferencesService,
  ScenariosService,
  SessionService,
  SettingsService,
  SourcesService,
  SystemService,
} from '../../../bindings/anysub/clients/desktop'
import type * as T from './types'

export type * from './types'

// The generated classes and the types here describe the same JSON.
const as = <R>(call: unknown) => call as Promise<R>
const arg = (value: unknown) => value as never

export const sourcesApi = {
  list: () => as<T.Source[]>(SourcesService.List()),
  url: (name: string) => as<string>(SourcesService.URL(name)),
  add: (name: string, url: string) => as<T.Warning[]>(SourcesService.Add(name, url)),
  edit: (name: string, url: string) => as<T.Warning[]>(SourcesService.Edit(name, url)),
  update: (name: string) => as<T.Warning[]>(SourcesService.Update(name)),
  remove: (name: string, force: boolean) => as<void>(SourcesService.Remove(name, force)),
}

export const buildsApi = {
  list: () => as<T.Build[]>(BuildsService.List()),
  add: (name: string, input: T.BuildInput) => as<void>(BuildsService.Add(name, arg(input))),
  update: (name: string, input: T.BuildInput) => as<void>(BuildsService.Update(name, arg(input))),
  remove: (name: string) => as<void>(BuildsService.Remove(name)),
}

export const scenariosApi = {
  list: () => as<T.Scenario[]>(ScenariosService.List()),
  templates: () => as<string[]>(ScenariosService.Templates()),
  readText: (name: string) => as<T.ScenarioText>(ScenariosService.ReadText(name)),
  checkText: (text: string) => as<void>(ScenariosService.CheckText(text)),
  saveText: (name: string, text: string) => as<void>(ScenariosService.SaveText(name, text)),
  remove: (name: string) => as<void>(ScenariosService.Delete(name)),
  readClient: (name: string) => as<T.ClientScenario>(ScenariosService.ReadClient(name)),
  saveClient: (draft: T.Draft) => as<void>(ScenariosService.SaveClient(arg(draft))),
  editorNodes: (sources: string[], target: T.Target, templates: T.Templates) =>
    as<T.SourceNodes[]>(ScenariosService.EditorNodes(sources, target, arg(templates))),
  analyze: (draft: T.Draft) => as<T.Analysis>(ScenariosService.Analyze(arg(draft))),
}

export const settingsApi = {
  get: () => as<T.Settings>(SettingsService.Get()),
  save: (settings: T.Settings) => as<void>(SettingsService.Save(arg(settings))),
  engines: () => as<T.Engine[]>(SettingsService.Engines()),
  resolveAgain: () => as<void>(SettingsService.ResolveAgain()),
}

export const preferencesApi = {
  get: () => as<T.Preferences>(PreferencesService.Get()),
  setTheme: (theme: string) => as<void>(PreferencesService.SetTheme(theme)),
  setLanguage: (language: T.Preferences['language']) => as<void>(PreferencesService.SetLanguage(language)),
  setCloseToTray: (enabled: boolean) => as<void>(PreferencesService.SetCloseToTray(enabled)),
  saveTest: (url: string, timeout: string) => as<void>(PreferencesService.SaveTest(url, timeout)),
  confirmTun: () => as<void>(PreferencesService.ConfirmTUN()),
}

export const sessionApi = {
  state: () => as<T.SessionState>(SessionService.State()),
  prepare: (build: string) => as<T.Preparation>(SessionService.Prepare(build)),
  start: (build: string) => as<T.SessionState>(SessionService.Start(build)),
  stop: () => as<void>(SessionService.Stop()),
}

export const latencyApi = {
  state: () => as<T.TestState>(LatencyService.State()),
  start: (build: string) => as<void>(LatencyService.Start(build)),
  cancel: () => as<void>(LatencyService.Cancel()),
}

export const systemApi = {
  restartElevated: () => as<void>(SystemService.RestartElevated()),
}

export const queryKeys = {
  sources: ['sources'],
  builds: ['builds'],
  scenarios: ['scenarios'],
  templates: ['templates'],
  nodes: ['nodes'],
  settings: ['settings'],
  engines: ['engines'],
  preferences: ['preferences'],
  session: ['session'],
  latency: ['latency'],
} as const

/** Marks the data under the keys as stale. */
export function invalidate(queries: QueryClient, ...keys: (keyof typeof queryKeys)[]) {
  return Promise.all(keys.map((key) => queries.invalidateQueries({ queryKey: queryKeys[key] })))
}

export function onSession(handler: (state: T.SessionState) => void) {
  return Events.On('session', (event) => handler(event.data as T.SessionState))
}

export function onTest(handler: () => void) {
  const offResult = Events.On('test:result', handler)
  const offDone = Events.On('test:done', handler)
  return () => {
    offResult()
    offDone()
  }
}

/** The text of a failed call. */
export function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}
