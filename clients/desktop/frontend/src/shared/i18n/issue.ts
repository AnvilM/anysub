import type { Issue, Warning } from '@/shared/api'

const KEYS: Record<string, string> = {
  'content-invalid': 'issues.contentInvalid',
  'expression-invalid': 'issues.expressionInvalid',
  'filter-combined': 'issues.filterCombined',
  'filter-name-empty': 'issues.filterNameEmpty',
  'filter-security-invalid': 'issues.filterSecurityInvalid',
  'filter-type-invalid': 'issues.filterTypeInvalid',
  'group-cycle': 'issues.groupCycle',
  'group-missing': 'issues.groupMissing',
  'group-name-missing': 'issues.groupNameMissing',
  'group-not-urltest': 'issues.groupNotUrltest',
  'groups-need-urltest': 'issues.groupsNeedUrltest',
  'name-invalid': 'issues.nameInvalid',
  'name-taken': 'issues.nameTaken',
  'names-unreadable': 'issues.namesUnreadable',
  'node-name-missing': 'issues.nodeNameMissing',
  'node-number-negative': 'issues.nodeNumberNegative',
  'node-source-invalid': 'issues.nodeSourceInvalid',
  'nothing-included': 'issues.nothingIncluded',
  'other-sources-invalid': 'issues.otherSourcesInvalid',
  'params-not-object': 'issues.paramsNotObject',
  'route-group-empty': 'issues.routeGroupEmpty',
  'route-group-not-urltest': 'issues.routeGroupNotUrltest',
  'route-missing': 'issues.routeMissing',
  'route-xray-group': 'issues.routeXrayGroup',
  'routes-loop': 'issues.routesLoop',
  'setting-empty': 'issues.settingEmpty',
  'source-except-needs-all': 'issues.sourceExceptNeedsAll',
  'source-mode-invalid': 'issues.sourceModeInvalid',
  'source-name-invalid': 'issues.sourceNameInvalid',
  'source-node-invalid': 'issues.sourceNodeInvalid',
  'source-pick-needs-only': 'issues.sourcePickNeedsOnly',
  'target-not-single': 'issues.targetNotSingle',
  'target-unknown': 'issues.targetUnknown',
  'template-invalid': 'issues.templateInvalid',
  'use-missing': 'issues.useMissing',
  'link-skipped': 'issues.linkSkipped',
  'duplicate-node': 'issues.duplicateNode',
  'node-unsupported': 'issues.nodeUnsupported',
  'dns-failed': 'issues.dnsFailed',
  'resolve-dns-empty-host': 'issues.resolveDnsEmptyHost',
  'tls-insecure-unsupported': 'issues.tlsInsecureUnsupported',
  'step-skipped': 'issues.stepSkipped',
  'use-not-found': 'issues.useNotFound',
  'use-ignored': 'issues.useIgnored',
  'selector-prefix': 'issues.selectorPrefix',
  'not-validated': 'issues.notValidated',
  'selection-lost': 'issues.selectionLost',
  'scenario-not-applied': 'issues.scenarioNotApplied',
  'source-skipped': 'issues.sourceSkipped',
  'ref-missing': 'issues.refMissing',
  'group-empty': 'issues.groupEmpty',
  'source-not-in-build': 'issues.sourceNotInBuild',
}

// The catalog sentence of these warnings leaves out what only the message holds.
const WITH_MESSAGE = new Set(['link-skipped', 'node-unsupported', 'selection-lost', 'selector-prefix', 'source-skipped', 'step-skipped'])

/**
 * A problem or a warning in the language of the interface. A code without a
 * sentence gives the English message of Go.
 */
export function issueText(issue: Issue, t: (key: string, named: Record<string, unknown>) => string): string {
  const key = Object.hasOwn(KEYS, issue.code) ? KEYS[issue.code] : undefined
  if (!key) return issue.message
  const text = t(key, { group: issue.group, source: issue.source, node: issue.node?.name ?? issue.group, ...issue.args })
  const detail = WITH_MESSAGE.has(issue.code) ? issue.message : issue.args?.detail
  return detail ? `${text} ${detail}` : text
}

// A warning of a build or a test carries no group and no outbound reference.
const NEEDS_SCENARIO = new Set(['ref-missing', 'group-empty'])

/** A warning of a build, a start or a test in the language of the interface. */
export function warningText(warning: Warning, t: (key: string, named: Record<string, unknown>) => string): string {
  if (NEEDS_SCENARIO.has(warning.code)) return warning.message
  const { code, message, source, tag } = warning
  return issueText({ code, message, source, args: { tag }, group: '', node: null }, t)
}
