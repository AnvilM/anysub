<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { computed } from 'vue'
import type { Scenario, Source } from '@/shared/api'
import { UiNote } from '@/shared/ui/note'
import { UiCheckbox } from '@/shared/ui/choice'
import { UiSelect } from '@/shared/ui/select'
import { FieldMessage } from '@/shared/ui/text-field'

const { t } = useI18n()
const props = defineProps<{ allSources: Source[]; scenarios: Scenario[]; error?: string }>()
const sources = defineModel<string[]>('sources', { required: true })
const scenario = defineModel<string>('scenario', { required: true })

const options = computed(() => [
  { value: '', label: t('builds.noRules') },
  ...props.scenarios.map((item) => ({ value: item.name, label: item.name })),
])
/** Sources that the client scenario names and the build leaves out. */
const absent = computed(() =>
  (props.scenarios.find((item) => item.name === scenario.value)?.sources ?? []).filter(
    (name) => !sources.value.includes(name),
  ),
)

function toggle(name: string, on: boolean) {
  sources.value = on ? [...sources.value, name] : sources.value.filter((item) => item !== name)
}
</script>

<template>
  <fieldset class="sources">
    <legend class="t-label">{{ t('builds.sources') }}</legend>
    <UiCheckbox
      v-for="source in allSources"
      :key="source.name"
      :model-value="sources.includes(source.name)"
      @update:model-value="(on) => toggle(source.name, on)"
    >
      <span class="name">{{ source.name }}</span>
    </UiCheckbox>
    <p v-if="!allSources.length" class="t-meta">{{ t('builds.noSources') }}</p>
    <FieldMessage v-if="error" :error="error" />
  </fieldset>
  <UiSelect v-model="scenario" :label="t('builds.scenario')" :options="options" />
  <UiNote v-if="absent.length" tone="warning">
    <span v-for="name in absent" :key="name" class="line">{{ t('issues.sourceNotInBuild', { source: name }) }}</span>
  </UiNote>
</template>

<style scoped>
.sources { margin:0; padding:0; border:0; min-inline-size:0; }
.sources legend { margin-block-end:var(--space-2); }
.line { display:block; }
.name { min-inline-size:0; overflow-wrap:anywhere; }
</style>
