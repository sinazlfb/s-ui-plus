<template>
  <label class="flex flex-col gap-1" :class="[data.model == 'group' || data.model == 'client' ? '' : span, cell]">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('pages.clients') }}</span>
    <select
      v-model="data.model"
      class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-body text-body-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      @change="data.values = []"
    >
      <option v-for="m in initUsersModels" :key="m.value" :value="m.value">{{ m.title }}</option>
    </select>
  </label>
  <MultiSelect
    v-if="data.model == 'group'"
    :model-value="groupValues"
    :items="groupItems"
    :label="$t('client.group')"
    :class="cell"
    @update:model-value="groupValues = $event as string[]"
  />
  <MultiSelect
    v-if="data.model == 'client'"
    :model-value="clientValues"
    :items="clientNames"
    :label="$t('pages.clients')"
    :class="cell"
    @update:model-value="clientValues = $event as number[]"
  />
</template>

<script setup lang="ts">
import MultiSelect from '@/components/MultiSelect.vue'
import { computed } from 'vue'
import { i18n } from '@/locales'
import { Client } from '@/types/clients'

// The client selection this form edits: how the clients are picked, and the
// group names or client ids that were picked.
interface UsersSelection {
  model: string
  values: (number | string)[]
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const data = defineModel<UsersSelection>('data', { required: true })

const props = withDefaults(defineProps<{
  clients: Client[]
  // A cell that has nothing beside it in the tile fills the whole row; the
  // tile passes this so a lone select does not sit in half a row.
  span?: string
  // Some tiles place the picker in a fixed slot of their own grid, so they
  // pass the order it takes there.
  cell?: string
}>(), {
  span: '',
  cell: '',
})

const initUsersModels = [
  { title: i18n.global.t('none'), value: 'none' },
  { title: i18n.global.t('all'), value: 'all' },
  { title: i18n.global.t('client.group'), value: 'group' },
  { title: i18n.global.t('pages.clients'), value: 'client' },
]

const clientNames = computed(() => props.clients.filter(c => c.id != undefined).map(c => { return { title: c.name, value: c.id as number } }))

const groupNames = computed(() => Array.from(new Set(props.clients.map(c => c.group))))
const groupItems = computed(() => groupNames.value.map(g => ({ title: g, value: g })))

// The two selects put different things in the same list — group names on one
// side, client ids on the other — so each gets its own view of it.
const groupValues = computed({
  get: () => data.value.values as string[],
  set: (v: string[]) => { data.value.values = v },
})

const clientValues = computed({
  get: () => data.value.values as number[],
  set: (v: number[]) => { data.value.values = v },
})
</script>
