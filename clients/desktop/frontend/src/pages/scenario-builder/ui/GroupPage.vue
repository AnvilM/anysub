<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { computed, ref } from 'vue'
import { Settings } from '@/shared/icons'
import { UiButton } from '@/shared/ui/button'
import { UiCard } from '@/shared/ui/card'
import { PageColumns } from '@/shared/ui/page-columns'
import { UiSwitch } from '@/shared/ui/choice'
import { UiSelect } from '@/shared/ui/select'
import { TextField } from '@/shared/ui/text-field'
import { UiTextarea } from '@/shared/ui/textarea'
import { useBuilder } from '../model/builder'
import { typeFilter, wouldCycle } from '../model/draft'
import BackButton from './BackButton.vue'
import BuilderMessages from './BuilderMessages.vue'
import MembersMenu from './MembersMenu.vue'
import SettingsFields from './SettingsFields.vue'

const { t } = useI18n()
const builder = useBuilder()
const draft = builder.draft
const group = computed(() => draft.value.groups.find((item) => item.id === builder.view.group))
const configuring = ref(false)

const protocols = computed(() => [
  { value: '', label: t('groups.any') },
  { value: 'vless', label: 'vless' },
  { value: 'shadowsocks', label: 'ss' },
])
const securities = computed(() => [
  { value: '', label: t('groups.any') },
  { value: 'tls', label: 'tls' },
  { value: 'reality', label: 'reality' },
])
const strategies = ['leastPing', 'random', 'roundRobin'].map((value) => ({ value, label: value }))

const others = computed(() =>
  draft.value.groups
    .filter((item) => item.id !== group.value?.id && item.urltest)
    .map((item) => ({
      id: item.id,
      name: item.name,
      nested: group.value!.nested.includes(item.id),
      cycle: wouldCycle(draft.value, group.value!.id, item.id),
    })),
)
function nest(id: number, on: boolean) {
  const current = group.value!
  current.nested = on ? [...current.nested, id] : current.nested.filter((item) => item !== id)
}
</script>

<template>
  <template v-if="group">
    <BackButton @back="builder.leaveGroup()">{{ t('groups.all') }}</BackButton>
    <h1 tabindex="-1">{{ group.name || t('groups.unnamed') }}</h1>
    <BuilderMessages />
    <PageColumns>
      <div class="col">
        <UiCard as="section">
          <TextField v-model="group.name" :label="t('groups.name')" autocomplete="off" />
        </UiCard>
        <UiCard as="section" class="stack">
          <h2>{{ t('groups.members') }}</h2>
          <UiButton block size="sm" aria-haspopup="dialog" @click="configuring = true">
            <Settings class="icon" aria-hidden="true" />{{ t('groups.configure') }}
          </UiButton>
          <h3 class="t-label">{{ t('groups.filters') }}</h3>
          <UiSwitch :checked="group.filter.byHand" @change="(on) => typeFilter(group!, on)">{{ t('groups.byHand') }}</UiSwitch>
          <TextField
            v-if="group.filter.byHand"
            :model-value="group.filter.expr ?? ''"
            :label="t('groups.expression')"
            placeholder="type=vless & tag~NL-*"
            autocomplete="off"
            @update:model-value="(value: string) => (group!.filter.expr = value)"
          />
          <template v-else>
            <UiSelect v-model="group.filter.type" :label="t('groups.protocol')" :options="protocols" />
            <UiSelect v-model="group.filter.security" :label="t('groups.security')" :options="securities" />
            <TextField v-model="group.filter.names" :label="t('groups.nameContains')" placeholder="NL, DE" autocomplete="off" />
          </template>
        </UiCard>
      </div>
      <div class="col">
        <UiCard v-if="draft.target !== 'links'" class="stack">
          <UiSwitch :checked="group.urltest" @change="(on) => (group!.urltest = on)">
            <h2>{{ t('groups.urltest') }}</h2>
          </UiSwitch>
          <template v-if="group.urltest">
            <UiSwitch :checked="group.params.byHand" @change="(on) => (group!.params.byHand = on)">
              {{ t('groups.byHand') }}
            </UiSwitch>
            <UiTextarea v-if="group.params.byHand" v-model="group.params.text" :label="t('groups.params')" />
            <UiSelect
              v-else-if="draft.target === 'xray'"
              v-model="group.params.strategy"
              :label="t('groups.strategy')"
              :options="strategies"
            />
            <template v-else>
              <TextField v-model="group.params.url" :label="t('groups.testUrl')" autocomplete="off" />
              <TextField v-model="group.params.interval" :label="t('groups.interval')" placeholder="3m" autocomplete="off" />
              <TextField v-model="group.params.tolerance" :label="t('groups.tolerance')" placeholder="50" autocomplete="off" />
            </template>
            <template v-if="draft.target === 'sing-box'">
              <UiSwitch
                v-for="other in others"
                :key="other.id"
                :checked="other.nested"
                :disabled="other.cycle && !other.nested"
                @change="(on) => nest(other.id, on)"
              >
                <span class="name">
                  {{ t('groups.alsoFrom', { name: other.name }) }}
                  <span v-if="other.cycle && !other.nested" class="t-meta">{{ t('groups.loop') }}</span>
                </span>
              </UiSwitch>
            </template>
          </template>
        </UiCard>
        <SettingsFields :settings="group.settings" :group="group" />
      </div>
    </PageColumns>
    <div class="bar">
      <UiButton v-if="!builder.snapshot.value?.isNew" class="delete" variant="ghost" @click="builder.deleteGroup()">
        {{ t('groups.delete') }}
      </UiButton>
      <UiButton
        class="save"
        variant="primary"
        :loading="builder.task.running.value === 'group'"
        :loading-label="t('groups.saving')"
        @click="builder.saveGroup()"
      >
        {{ t('common.save') }}
      </UiButton>
    </div>
    <MembersMenu v-if="configuring" :group="group" @close="configuring = false" />
  </template>
</template>

<style scoped>
h1, .name { min-inline-size:0; overflow-wrap:anywhere; }
.col { display:flex; flex-direction:column; gap:var(--space-5); }
.bar { display:flex; flex-wrap:wrap; gap:var(--space-4); }
.delete { color:var(--error-fg); }
.save { margin-inline-start:auto; }
</style>
