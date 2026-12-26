import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useDebounce } from '@vueuse/core'
import { computed, inject, type InjectionKey, provide, reactive, ref, shallowRef, watch } from 'vue'
import {
  errorMessage,
  invalidate,
  type Issue,
  type Node,
  type NodeRef,
  queryKeys,
  scenariosApi,
} from '@/shared/api'
import { issueText, useI18n } from '@/shared/i18n'
import { useTask } from '@/shared/lib/task'
import { useToast } from '@/shared/ui/toast'
import {
  addGroup,
  clone,
  type Draft,
  emptyDraft,
  emptySettings,
  fromScenario,
  isOn,
  refKey,
  removeGroup,
  sameRef,
  setOn,
  toScenario,
} from './draft'

export type Tab = 'groups' | 'subscriptions' | 'general' | 'result'

/** An outbound as the editor lists it; `reason` is set when the target refuses it. */
export type Outbound = Node & { ref: NodeRef; usable: boolean }

export interface Subscription {
  name: string
  ready: boolean
  error: string
  outbounds: Outbound[]
}

const KEY: InjectionKey<ReturnType<typeof create>> = Symbol('builder')
// The analysis needs a name before the user typed one.
const UNNAMED = 'unsaved-scenario'

function create(name: string | undefined, leave: () => void) {
  const queries = useQueryClient()
  const toast = useToast()
  const { t } = useI18n()
  const isNew = !name

  const draft = ref<Draft>(emptyDraft())
  const loaded = ref(isNew)
  const loadError = ref('')

  async function load() {
    if (!name) return
    loadError.value = ''
    try {
      draft.value = fromScenario(name, await scenariosApi.readClient(name))
      loaded.value = true
    } catch (error) {
      loadError.value = errorMessage(error)
    }
  }
  void load()

  const view = reactive({
    tab: 'groups' as Tab,
    group: null as number | null,
    node: null as NodeRef | null,
    source: null as string | null,
  })

  const nodeList = useQuery({
    queryKey: computed(() => [...queryKeys.nodes, draft.value.target, clone(draft.value.templates)] as const),
    queryFn: ({ queryKey: [, target, templates] }) => scenariosApi.editorNodes([], target, templates),
    enabled: loaded,
    placeholderData: keepPreviousData,
  })

  const subscriptions = computed<Subscription[]>(() =>
    (nodeList.data.value ?? []).map((list) => ({
      name: list.source,
      ready: list.ready,
      error: list.error,
      outbounds: [
        ...list.nodes.map((node) => ({ ...node, usable: true })),
        ...list.unsupported.map((node) => ({ ...node, usable: false })),
      ].map((node) => ({ ...node, ref: { source: node.source, name: node.name, n: node.n } })),
    })),
  )
  const outbounds = computed(() => new Map(subscriptions.value.flatMap((s) => s.outbounds).map((o) => [refKey(o.ref), o])))
  const subscription = (source: string) => subscriptions.value.find((item) => item.name === source)
  const usableRefs = (source: string) => subscription(source)?.outbounds.filter((o) => o.usable).map((o) => o.ref) ?? []
  const used = (source: string) => usableRefs(source).filter((item) => isOn(draft.value, item)).length
  const inScenario = (source: string) => used(source) > 0

  /** The name, its number if repeated, and the source if two have the name. */
  function label(item: NodeRef): string {
    const shared = subscriptions.value.filter((s) => s.outbounds.some((o) => o.name === item.name)).length > 1
    return `${item.name}${item.n > 1 ? ` #${item.n}` : ''}${shared ? ` (${item.source})` : ''}`
  }

  const request = (source: Draft, create: boolean) => ({
    name: source.name || UNNAMED,
    create: create && !!source.name,
    scenario: toScenario(source),
  })
  const key = computed(() => JSON.stringify(request(draft.value, isNew)))
  const settled = useDebounce(key, 250)
  const analysisQuery = useQuery({
    queryKey: computed(() => ['analyze', settled.value] as const),
    queryFn: ({ queryKey: [, text] }) => scenariosApi.analyze(JSON.parse(text)),
    enabled: loaded,
    placeholderData: keepPreviousData,
    // The draft holds secrets, so no answer outlives its use.
    gcTime: 0,
  })
  const analysis = computed(() => analysisQuery.data.value)
  const analyzed = computed(() => new Map((analysis.value?.nodes ?? []).map((node) => [refKey(node.ref), node])))

  /** Whether the filter of a group takes the outbound; unknown ones pass. */
  function passes(group: string, item: NodeRef): boolean {
    const at = analysis.value?.nodes.findIndex((node) => sameRef(node.ref, item)) ?? -1
    const found = analysis.value?.groups.find((entry) => entry.name === group)
    return at < 0 || !found || found.passing.includes(at)
  }

  /** Problems of the last attempt to save; an edit forgets them. */
  const attempt = shallowRef<Issue[] | null>(null)
  const task = useTask()
  watch(key, () => {
    attempt.value = null
    task.error.value = ''
  })

  function describe(issue: Issue): string {
    const text = issueText(issue, t)
    const owner = issue.group || issue.node?.name
    // Many sentences already name the group or the outbound.
    if (!owner || text.includes(owner)) return text
    return issue.group ? t('builder.inGroup', { group: issue.group, text }) : `${label(issue.node!)}: ${text}`
  }
  // A name is reported when it is saved, not while it is typed.
  const problems = computed(() =>
    (attempt.value ?? (analysis.value?.problems ?? []).filter((p) => !p.message.startsWith('name:'))).map(describe),
  )
  const warnings = computed(() =>
    (analysis.value?.warnings ?? [])
      // Only subscriptions of the scenario have "Forget" for a lost name.
      .filter((w) => w.code !== 'ref-missing' || inScenario(w.source))
      .map((w) => issueText(w, t)),
  )
  /** Counts the refusals, so that the page can bring the messages into view. */
  const refused = ref(0)

  async function save() {
    await task.run('save', async () => {
      const input = { name: draft.value.name.trim(), create: isNew, scenario: toScenario(draft.value) }
      const result = await scenariosApi.analyze(input)
      if (result.problems.length) {
        attempt.value = result.problems
        refused.value++
        throw new Error(t('builder.fixFirst'))
      }
      await scenariosApi.saveClient(input)
      await invalidate(queries, 'scenarios', 'builds')
      toast.show(t('builder.saved'))
      leave()
    })
  }

  function show(tab: Tab) {
    Object.assign(view, { tab, group: null, node: null, source: null })
  }

  // The group page is a draft of its own: the state before it is kept.
  const snapshot = shallowRef<{ draft: Draft; isNew: boolean } | null>(null)

  function openGroup(id: number) {
    snapshot.value = { draft: clone(draft.value), isNew: false }
    Object.assign(view, { tab: 'groups', group: id, node: null, source: null })
  }

  function createGroup() {
    const before = clone(draft.value)
    openGroup(addGroup(draft.value, (n) => t('groups.defaultName', { n })).id)
    snapshot.value = { draft: before, isNew: true }
  }

  function leaveGroup() {
    if (snapshot.value) draft.value = snapshot.value.draft
    snapshot.value = null
    view.group = null
  }

  /** Refused only for problems that the edit of the group introduced. */
  async function saveGroup() {
    await task.run('group', async () => {
      const before = snapshot.value?.draft ?? draft.value
      const [old, now] = await Promise.all([
        scenariosApi.analyze(request(before, isNew)),
        scenariosApi.analyze(request(draft.value, isNew)),
      ])
      const renamed = before.groups.find((group) => group.id === view.group)?.name
      const current = draft.value.groups.find((group) => group.id === view.group)?.name
      const identity = (p: Issue) => JSON.stringify([p.group, p.node, p.message])
      const known = new Set(
        old.problems.map((p) => identity(p.group === renamed ? { ...p, group: current ?? '' } : p)),
      )
      if (now.problems.some((p) => !known.has(identity(p)))) {
        attempt.value = now.problems
        refused.value++
        throw new Error(t('builder.fixFirst'))
      }
      snapshot.value = null
      view.group = null
      toast.show(t('groups.saved'))
    })
  }

  /** Applies at once; "Undo" of the toast brings back all of it. */
  function deleteGroup() {
    const id = view.group
    if (id === null) return
    leaveGroup()
    const before = clone(draft.value)
    removeGroup(draft.value, id)
    toast.show(t('groups.deleted'), { actionLabel: t('common.undo'), action: () => (draft.value = before) })
  }

  function switchOutbound(item: NodeRef, on: boolean) {
    setOn(draft.value, item, on, usableRefs(item.source))
  }

  /** The settings of one outbound, made on the first use. */
  function nodeSettings(item: NodeRef) {
    let entry = draft.value.nodes.find((node) => sameRef(node.ref, item))
    if (!entry) {
      draft.value.nodes.push({ ref: item, settings: emptySettings() })
      entry = draft.value.nodes[draft.value.nodes.length - 1]!
    }
    return entry.settings
  }

  return {
    isNew,
    draft,
    loaded,
    loadError,
    load,
    view,
    show,
    nodeList,
    subscriptions,
    subscription,
    outbounds,
    used,
    inScenario,
    label,
    analysis,
    analyzed,
    analysisQuery,
    passes,
    problems,
    warnings,
    refused,
    task,
    save,
    snapshot,
    openGroup,
    createGroup,
    leaveGroup,
    saveGroup,
    deleteGroup,
    switchOutbound,
    nodeSettings,
  }
}

export function provideBuilder(name: string | undefined, leave: () => void) {
  const builder = create(name, leave)
  provide(KEY, builder)
  return builder
}

export function useBuilder() {
  return inject(KEY)!
}
