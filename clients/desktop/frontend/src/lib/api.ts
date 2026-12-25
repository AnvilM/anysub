// The generated bindings, typed with the DTOs of types.ts.
import * as bound from "../../bindings/anysub/clients/desktop/service";
import type * as t from "./types";

export type Cancellable<T> = Promise<T> & { cancel(): unknown };
type Call<T = void> = Cancellable<T>;

export const Sources = bound.Sources as unknown as {
  List(): Call<t.SourceItem[]>;
  Get(name: string): Call<t.SourceInput>;
  Add(input: t.SourceInput): Call<t.Result>;
  Save(input: t.SourceInput): Call<t.Result>;
  Update(name: string): Call<t.Result>;
  UpdateAll(): Call<t.Result>;
  Remove(name: string, force: boolean): Call;
};

export const Builds = bound.Builds as unknown as {
  List(): Call<t.BuildItem[]>;
  Add(input: t.BuildInput): Call;
  Save(input: t.BuildInput): Call;
  Remove(name: string): Call;
  Write(name: string): Call<t.WriteResult>;
  Outbounds(name: string): Call<t.Outbounds>;
  Preview(name: string): Call<t.PreviewResult>;
  Links(name: string): Call<t.LinksResult>;
  BrowseOutput(name: string, target: string): Call<string>;
};

export const Scenarios = bound.Scenarios as unknown as {
  List(): Call<string[]>;
  Read(name: string): Call<string>;
  Create(name: string, starter: string): Call;
  Check(text: string): Call;
  Save(name: string, text: string): Call;
  Delete(name: string): Call;
  Preview(build: string, text: string): Call<t.PreviewResult>;
  Templates(): Call<string[]>;
  ReadTemplate(path: string): Call<string>;
  SaveTemplate(path: string, text: string): Call;
  DeleteTemplate(path: string): Call;
};

export const Session = bound.Session as unknown as {
  State(): Call<t.SessionState>;
  Start(build: string): Call<t.Result>;
  Stop(): Call;
  Select(build: string, tag: string): Call<t.Result>;
  ClearSelection(build: string): Call<t.Result>;
  Test(build: string): Call<t.TestSummary>;
  Logs(): Call<string[]>;
  ClearLogs(): Call;
};

export const Settings = bound.Settings as unknown as {
  Get(): Call<t.SettingsData>;
  Save(data: t.SettingsData): Call;
  Engines(): Call<t.EngineStatus[]>;
  Prefs(): Call<t.Prefs>;
  SavePrefs(prefs: t.Prefs): Call;
  BrowseEngine(target: string): Call<string>;
  OpenConfigDir(): Call;
  Platform(): Call<t.PlatformInfo>;
  RestartElevated(): Call;
};
