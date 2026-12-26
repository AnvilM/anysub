import { groups } from './groups'
import { builder } from './builder'
import { builds } from './builds'
import { lists } from './lists'
import { run } from './run'
import { scenarios } from './scenarios'
import { settings } from './settings'
import { sources } from './sources'
import { common } from './common'
import { controls } from './controls'
import { issues } from './issues'
import { nav } from './nav'

/** The English messages are the type of every catalog. */
export const en = { builder, builds, common, controls, groups, issues, lists, nav, run, scenarios, settings, sources }

export type Messages = typeof en
