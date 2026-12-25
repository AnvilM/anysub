// The DTOs of the bound services (service/dto.go).

export interface Warning {
  code: string;
  message: string;
  source: string;
  tag: string;
}
export interface Result {
  warnings: Warning[];
  error: string;
}
export interface SourceItem {
  name: string;
  updated: string;
  builds: string[];
}
export interface Header {
  name: string;
  value: string;
}
export interface SourceInput {
  name: string;
  url: string;
  userAgent: string;
  hwid: string;
  headers: Header[];
}
export interface BuildInput {
  name: string;
  sources: string[];
  scenario: string;
  output: string;
  validate: boolean;
}
export interface BuildItem extends BuildInput {
  target: string;
}
export interface Node {
  tag: string;
  type: string;
  server: string;
  port: number;
  members: string[];
  selected: boolean;
}
export interface WriteResult extends Result {
  path: string;
}
export interface Outbounds extends Result {
  nodes: Node[];
  ready: boolean;
  tun: boolean;
}
export interface PreviewResult extends Result {
  nodes: Node[];
  config: string;
}
export interface LinksResult extends Result {
  links: string;
}
export type Status = "stopped" | "starting" | "running" | "stopping" | "failed";
export interface SessionState extends Result {
  status: Status;
  build: string;
  selected: string;
  engine: string;
  version: string;
  startedAt: string;
  tun: boolean;
  needsElevation: boolean;
  nodes: Node[];
}
export interface TestItem {
  build: string;
  tag: string;
  latencyMs: number | null;
  error: string;
}
export interface TestSummary extends Result {
  notice: string;
}
export interface SettingsData {
  httpTimeoutMs: number;
  userAgent: string;
  followRedirects: boolean;
  gzip: boolean;
  dnsTimeoutMs: number;
  doh: string[];
  singBox: string;
  xray: string;
}
export interface EngineStatus {
  target: string;
  found: boolean;
  version: string;
  error: string;
}
export interface Prefs {
  theme: string;
  build: string;
  closeToTray: boolean;
  testUrl: string;
  testTimeoutMs: number;
  tunConfirmed: boolean;
}
export interface PlatformInfo {
  os: string;
  configDir: string;
}
