export type Target = 'sing-box' | 'xray' | 'links'

export interface Warning { code: string; message: string; source: string; tag: string }
export interface Source { name: string; updated: string; builds: string[]; nodes: number; ready: boolean }
export interface Build { name: string; sources: string[]; scenario: string; output: string; target: Target | '' }
export interface BuildInput { sources: string[]; scenario: string; output: string }
export interface Scenario {
  name: string
  client: boolean
  target: Target | ''
  builds: string[]
  sources: string[]
  error: string
}
export interface ScenarioText { text: string; path: string }
export interface Settings {
  httpTimeout: string
  userAgent: string
  followRedirects: boolean
  gzip: boolean
  dnsTimeout: string
  doh: string[]
  singBox: string
  xray: string
}
export interface Engine { target: Target; found: boolean; version: string; error: string }
export interface Preferences {
  theme: 'system' | 'light' | 'dark'
  language: '' | 'ru' | 'en'
  build: string
  closeToTray: boolean
  testUrl: string
  testTimeout: string
  tunConfirmed: boolean
}
export interface SessionState { build: string; running: boolean; error: string; command: string }
export interface Preparation {
  error: string
  warnings: Warning[]
  bypass: boolean
  tun: boolean
  tunNotice: boolean
  elevate: boolean
  note: string
}
export interface TestResult { build: string; tag: string; ms: number; error: string }
export interface TestState {
  build: string
  running: boolean
  results: TestResult[]
  warnings: Warning[]
  error: string
}

export interface Templates {
  base: string
  outbound: string
  urltest: string
  balancer: string
  observatory: string
}
export interface NodeName { name: string; n: number }
export interface NodeRef { source: string; name: string; n: number }
export interface Ref { direct: boolean; group: string; node: NodeRef | null; text: string }
export type SourceMode = 'all' | 'only' | 'none'
export interface SourceChoice { mode: SourceMode; except: NodeName[]; pick: NodeName[] }
export interface SourceSet { sources: Record<string, SourceChoice>; otherSources: string }
export interface Filter { type: string; security: string; nameContains: string[]; expr: string | null }
export interface Members extends SourceSet { filter: Filter | null; groups: string[] }
export interface UrlTest { params: Record<string, unknown> | null; text: string | null }
export interface GroupSettings {
  verifyName: boolean | null
  uuid: string | null
  pass: string | null
  sni: string | null
  insecure: boolean | null
  resolveDns: boolean | null
  route: Ref | null
}
export interface Group { name: string; members: Members; urltest: UrlTest | null; settings: GroupSettings }
export interface NodeSettings { ref: NodeRef; settings: GroupSettings }
export interface ClientScenario {
  target: Target
  templates: Templates
  include: SourceSet
  groups: Group[]
  nodes: NodeSettings[]
  use: Ref | null
}
export interface Draft { name: string; create: boolean; scenario: ClientScenario }
export interface Node {
  source: string
  name: string
  n: number
  tag: string
  type: string
  security: string
  transport: string
  reason: string
}
export interface SourceNodes { source: string; nodes: Node[]; unsupported: Node[]; ready: boolean; error: string }
export interface AnalyzedNode {
  ref: NodeRef
  tag: string
  type: string
  security: string
  included: boolean
  groups: string[]
  conflicts: { key: string; group: string }[]
}
export interface AnalyzedGroup { name: string; members: number[]; passing: number[]; nested: number; outbound: boolean }
export interface Issue { code: string; args: Record<string, string>; group: string; node: NodeRef | null; source: string; message: string }
export interface Analysis {
  nodes: AnalyzedNode[]
  groups: AnalyzedGroup[]
  problems: Issue[]
  warnings: Issue[]
  yaml: string
}
