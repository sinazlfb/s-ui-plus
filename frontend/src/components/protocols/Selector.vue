<template>
  <div class="col-span-full flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('pages.outbounds') }}</span>
    <div class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-1.5 flex flex-wrap items-center gap-1.5">
      <span v-if="tags.length == 0" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('none') }}</span>
      <button
        v-for="tag in tags"
        :key="tag"
        type="button"
        :aria-pressed="outbounds.includes(tag)"
        class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full font-mono text-label-sm cursor-pointer transition-colors"
        :class="outbounds.includes(tag)
          ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
          : 'bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant'"
        dir="ltr"
        @click="toggleTag(tag)"
      >
        <span data-digits="latin">{{ tag }}</span>
        <span v-if="outbounds.includes(tag)" class="material-symbols-outlined text-[13px]" aria-hidden="true">check</span>
      </button>
    </div>
  </div>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.lb.defaultOut') }}</span>
    <select
      v-model="defaultOut"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option value="">-</option>
      <option v-for="tag in outbounds" :key="tag" :value="tag">{{ tag }}</option>
    </select>
  </label>
  <div
    role="switch"
    tabindex="0"
    :aria-checked="!!data.interrupt_exist_connections"
    :aria-label="$t('types.lb.interruptConn')"
    class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="data.interrupt_exist_connections = !data.interrupt_exist_connections"
    @keydown.enter.prevent="data.interrupt_exist_connections = !data.interrupt_exist_connections"
    @keydown.space.prevent="data.interrupt_exist_connections = !data.interrupt_exist_connections"
  >
    <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.lb.interruptConn') }}</span>
    <ToggleSwitch :model-value="!!data.interrupt_exist_connections" :label="$t('types.lb.interruptConn')" @update:model-value="data.interrupt_exist_connections = $event" />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { Outbound } from '@/types/outbounds'

// Selector is outbound only: it groups other outbounds and names one of them
// as the default.
interface SelectorData {
  outbounds?: string[]
  default?: string
  interrupt_exist_connections?: boolean
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as SelectorData)

const props = defineProps<{
  tags: string[]
}>()

const outbounds = computed((): string[] => data.value.outbounds ?? [])

const defaultOut = computed({
  get: (): string => data.value.default ?? '',
  set: (v: string) => {
    if (v.length > 0) data.value.default = v
    else delete data.value.default
  },
})

const tags = computed((): string[] => props.tags ?? [])

function toggleTag(tag: string) {
  const cur = outbounds.value
  data.value.outbounds = cur.includes(tag) ? cur.filter(t => t !== tag) : [...cur, tag]
  updateDefault()
}

function updateDefault() {
  const def = data.value.default
  if (def === undefined || !data.value.outbounds?.includes(def)) {
    delete data.value.default
  }
}
</script>
