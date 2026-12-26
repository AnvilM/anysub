// The draft of one client scenario and the edits of it. Nothing here decides
// what goes into a config: app does that from the result of toScenario.
import type {
  ClientScenario,
  GroupSettings,
  NodeName,
  NodeRef,
  Ref,
  SourceChoice,
  Target,
  Templates,
} from '@/shared/api'

/** The target of a route or of use; groups are held by ID, so a rename keeps it. */
export type Link =
  | null
  | { kind: 'direct' }
  | { kind: 'group'; id: number }
  | { kind: 'node'; ref: NodeRef }
  | { kind: 'text'; text: string }

export interface Settings {
  verifyName: boolean | null
  uuid: string
  pass: string
  sni: string
  insecure: boolean | null
  resolveDns: boolean | null
  route: Link
  routeByHand: boolean
  routeText: string
}

export interface Group {
  id: number
  name: string
  sources: Record<string, SourceChoice>
  other: string
  filter: { type: string; security: string; names: string; byHand: boolean; expr: string | null }
  urltest: boolean
  params: {
    byHand: boolean
    text: string
    url: string
    interval: string
    tolerance: string
    strategy: string
  }
  /** IDs of groups; a name of a group that does not exist stays as it is. */
  nested: (number | string)[]
  settings: Settings
}

export interface Draft {
  name: string
  target: Target
  templates: Templates
  include: Record<string, SourceChoice>
  otherSources: string
  groups: Group[]
  nodes: { ref: NodeRef; settings: Settings }[]
  use: Link
}

export const clone = <T>(value: T): T => JSON.parse(JSON.stringify(value)) as T
export const refKey = (ref: NodeRef) => JSON.stringify([ref.source, ref.name, ref.n])
export const sameRef = (a: NodeRef, b: NodeRef) => refKey(a) === refKey(b)
const sameName = (list: NodeName[], ref: NodeRef) => list.some((item) => item.name === ref.name && item.n === ref.n)
const without = (list: NodeName[], ref: NodeName) => list.filter((item) => item.name !== ref.name || item.n !== ref.n)
export const choice = (mode: SourceChoice['mode']): SourceChoice => ({ mode, except: [], pick: [] })

export const emptyTemplates = (): Templates => ({ base: '', outbound: '', urltest: '', balancer: '', observatory: '' })
export const emptySettings = (): Settings => ({
  verifyName: null,
  uuid: '',
  pass: '',
  sni: '',
  insecure: null,
  resolveDns: null,
  route: null,
  routeByHand: false,
  routeText: '',
})
const emptyParams = () => ({ byHand: false, text: '', url: '', interval: '', tolerance: '', strategy: 'leastPing' })

export const emptyDraft = (): Draft => ({
  name: '',
  target: 'sing-box',
  templates: emptyTemplates(),
  include: {},
  otherSources: '',
  groups: [],
  nodes: [],
  use: null,
})

/** Adds "Group N" with the next free number and returns it. */
export function addGroup(draft: Draft, defaultName: (n: number) => string): Group {
  let n = 1
  while (draft.groups.some((group) => group.name === defaultName(n))) n++
  const group: Group = {
    id: Math.max(0, ...draft.groups.map((item) => item.id)) + 1,
    name: defaultName(n),
    sources: {},
    other: '',
    filter: { type: '', security: '', names: '', byHand: false, expr: null },
    urltest: false,
    params: emptyParams(),
    nested: [],
    settings: emptySettings(),
  }
  draft.groups.push(group)
  return group
}

/** Removes a group and every route, nesting and use that points to it. */
export function removeGroup(draft: Draft, id: number) {
  const gone = (link: Link) => link?.kind === 'group' && link.id === id
  draft.groups = draft.groups.filter((group) => group.id !== id)
  for (const group of draft.groups) group.nested = group.nested.filter((item) => item !== id)
  for (const { settings } of [...draft.groups, ...draft.nodes]) if (gone(settings.route)) settings.route = null
  if (gone(draft.use)) draft.use = null
}

export function moveGroup(draft: Draft, id: number, to: number) {
  const from = draft.groups.findIndex((group) => group.id === id)
  if (from < 0 || to < 0 || to >= draft.groups.length) return
  draft.groups.splice(to, 0, ...draft.groups.splice(from, 1))
}

/** Whether nesting `child` in `parent` would make a group hold itself. */
export function wouldCycle(draft: Draft, parent: number, child: number): boolean {
  const seen = new Set<number>()
  const holds = (id: number): boolean => {
    if (id === parent) return true
    if (seen.has(id)) return false
    seen.add(id)
    const nested = draft.groups.find((group) => group.id === id)?.nested ?? []
    return nested.some((item) => typeof item === 'number' && holds(item))
  }
  return holds(child)
}

// Outbounds of the scenario (`include`).

export function isOn(draft: Draft, ref: NodeRef): boolean {
  const stored = draft.include[ref.source]
  if (!stored) return draft.otherSources === 'all'
  if (stored.mode === 'all') return !sameName(stored.except, ref)
  return stored.mode === 'only' && sameName(stored.pick, ref)
}

export function addSource(draft: Draft, source: string) {
  draft.include[source] = choice('all')
}

export function removeSource(draft: Draft, source: string) {
  // Without an entry, "other_sources: all" would take the source again.
  if (draft.otherSources === 'all') draft.include[source] = choice('none')
  else delete draft.include[source]
}

/** Switches one outbound; `usable` are those of its source that the target takes. */
export function setOn(draft: Draft, ref: NodeRef, on: boolean, usable: NodeRef[]) {
  if (isOn(draft, ref) === on) return
  const stored = draft.include[ref.source] ?? choice(draft.otherSources === 'all' ? 'all' : 'only')
  const name = { name: ref.name, n: ref.n }
  const next: SourceChoice = stored.mode === 'none' ? choice('only') : clone(stored)
  if (next.mode === 'all') next.except = on ? without(next.except, name) : [...next.except, name]
  else next.pick = on ? [...next.pick, name] : without(next.pick, name)
  draft.include[ref.source] = next
  if (!usable.some((item) => isOn(draft, item))) removeSource(draft, ref.source)
  // Everything switched on one by one takes the outbounds of the future too.
  else if (next.mode === 'only' && usable.every((item) => isOn(draft, item))) addSource(draft, ref.source)
}

// Membership of a group.

export interface Choices {
  sources: Record<string, SourceChoice>
  other: string
}

export const entryOf = (set: Choices, source: string): SourceChoice =>
  set.sources[source] ?? choice(set.other === 'all' ? 'all' : 'none')

/** Whether the set takes the outbound, filters aside. */
export function chosen(entry: SourceChoice, ref: NodeRef): boolean {
  if (entry.mode === 'all') return !sameName(entry.except, ref)
  return entry.mode === 'only' && sameName(entry.pick, ref)
}

export function withMember(entry: SourceChoice, ref: NodeRef, on: boolean): SourceChoice {
  const name = { name: ref.name, n: ref.n }
  const next: SourceChoice = entry.mode === 'none' ? choice('only') : clone(entry)
  if (next.mode === 'all') next.except = on ? without(next.except, name) : [...without(next.except, name), name]
  else next.pick = on ? [...without(next.pick, name), name] : without(next.pick, name)
  return next
}

// Filters and parameters typed by hand.

const words = (text: string) =>
  text
    .split(',')
    .map((word) => word.trim())
    .filter(Boolean)

/** The first switch to typing builds the expression from the simple fields. */
export function typeFilter(group: Group, byHand: boolean) {
  const filter = group.filter
  filter.byHand = byHand
  if (!byHand || filter.expr !== null) return
  const names = words(filter.names).map((word) => `tag~'*${word.replace(/[\\']/g, '\\$&')}*'`)
  filter.expr = [
    filter.type && `type=${filter.type}`,
    filter.security && `security=${filter.security}`,
    names.length && `(${names.join(' | ')})`,
  ]
    .filter(Boolean)
    .join(' & ')
}

const STRATEGIES = ['leastPing', 'random', 'roundRobin']

/** Parameters that the fields cannot show are edited as text. */
function readParams(params: Record<string, unknown> | null, target: Target): Group['params'] {
  const result = emptyParams()
  if (!params) return result
  const fits = Object.entries(params).every(([key, value]) => {
    if (target === 'sing-box' && (key === 'url' || key === 'interval') && typeof value === 'string') {
      result[key] = value
      return true
    }
    if (target === 'sing-box' && key === 'tolerance' && Number.isInteger(value)) {
      result.tolerance = String(value)
      return true
    }
    if (target !== 'xray' || key !== 'strategy' || typeof value !== 'object' || !value) return false
    const { type, ...rest } = value as { type?: string }
    if (!type || !STRATEGIES.includes(type) || Object.keys(rest).length) return false
    result.strategy = type
    return true
  })
  return fits ? result : { ...emptyParams(), byHand: true, text: JSON.stringify(params, null, 2) }
}

export function writeParams(params: Group['params'], target: Target): Record<string, unknown> | null {
  const result: Record<string, unknown> = {}
  if (target === 'sing-box') {
    if (params.url) result.url = params.url
    if (params.interval) result.interval = params.interval
    // Anything but a number goes as typed: the validation of the config reports it.
    if (params.tolerance) result.tolerance = /^\d+$/.test(params.tolerance) ? Number(params.tolerance) : params.tolerance
  } else if (target === 'xray' && params.strategy !== 'leastPing') {
    result.strategy = { type: params.strategy }
  }
  return Object.keys(result).length ? result : null
}

// Conversion to and from the client scenario.

export function fromScenario(name: string, scenario: ClientScenario): Draft {
  const ids = new Map<string, number>()
  scenario.groups.forEach((group, index) => {
    if (!ids.has(group.name)) ids.set(group.name, index + 1)
  })
  const link = (ref: Ref | null): Link => {
    if (!ref) return null
    if (ref.direct) return { kind: 'direct' }
    if (ref.node) return { kind: 'node', ref: ref.node }
    const id = ids.get(ref.group)
    return id ? { kind: 'group', id } : { kind: 'text', text: ref.group }
  }
  const settings = (value: GroupSettings): Settings => ({
    ...emptySettings(),
    verifyName: value.verifyName,
    uuid: value.uuid ?? '',
    pass: value.pass ?? '',
    sni: value.sni ?? '',
    insecure: value.insecure,
    resolveDns: value.resolveDns,
    route: link(value.route),
  })
  return {
    name,
    target: scenario.target,
    templates: { ...scenario.templates },
    include: clone(scenario.include.sources),
    otherSources: scenario.include.otherSources,
    groups: scenario.groups.map(({ name, members, urltest, settings: values }, index) => ({
      id: index + 1,
      name,
      sources: clone(members.sources),
      other: members.otherSources,
      filter: {
        type: members.filter?.type ?? '',
        security: members.filter?.security ?? '',
        names: members.filter?.nameContains.join(', ') ?? '',
        byHand: members.filter?.expr != null,
        expr: members.filter?.expr ?? null,
      },
      urltest: !!urltest,
      params: readParams(urltest?.params ?? null, scenario.target),
      nested: members.groups.map((item) => ids.get(item) ?? item),
      settings: settings(values),
    })),
    nodes: scenario.nodes.map((node) => ({ ref: node.ref, settings: settings(node.settings) })),
    use: link(scenario.use),
  }
}

export function toScenario(draft: Draft): ClientScenario {
  const byId = (id: number) => draft.groups.find((group) => group.id === id)
  const none: Ref = { direct: false, group: '', node: null, text: '' }
  const ref = (link: Link): Ref | null => {
    if (!link) return null
    if (link.kind === 'direct') return { ...none, direct: true }
    if (link.kind === 'node') return { ...none, node: link.ref }
    if (link.kind === 'text') return { ...none, text: link.text }
    return { ...none, group: byId(link.id)?.name ?? '' }
  }
  const settings = (value: Settings): GroupSettings => ({
    verifyName: value.verifyName,
    uuid: value.uuid || null,
    pass: value.pass || null,
    sni: value.sni || null,
    insecure: value.insecure,
    resolveDns: value.resolveDns,
    route: value.routeByHand ? ref(value.routeText ? { kind: 'text', text: value.routeText } : null) : ref(value.route),
  })
  return {
    target: draft.target,
    templates: draft.templates,
    include: { sources: draft.include, otherSources: draft.otherSources },
    groups: draft.groups.map((group) => {
      const { filter, params } = group
      const names = words(filter.names)
      return {
        name: group.name,
        members: {
          sources: group.sources,
          otherSources: group.other,
          filter: filter.byHand
            ? { type: '', security: '', nameContains: [], expr: filter.expr ?? '' }
            : filter.type || filter.security || names.length
              ? { type: filter.type, security: filter.security, nameContains: names, expr: null }
              : null,
          // Only urltest groups nest: other choices would make the file invalid.
          groups: group.urltest
            ? group.nested.flatMap((item) => {
                if (typeof item === 'string') return [item]
                const nested = byId(item)
                return nested?.urltest ? [nested.name] : []
              })
            : [],
        },
        urltest: group.urltest
          ? {
              params: params.byHand ? null : writeParams(params, draft.target),
              text: params.byHand && params.text.trim() ? params.text : null,
            }
          : null,
        settings: settings(group.settings),
      }
    }),
    nodes: draft.nodes
      .map((node) => ({ ref: node.ref, settings: settings(node.settings) }))
      .filter((node) => Object.values(node.settings).some((value) => value !== null)),
    use: ref(draft.use),
  }
}
