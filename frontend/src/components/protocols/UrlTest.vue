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
  <label v-if="optionUrl" class="col-span-2 sm:col-span-3 flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.lb.testUrl') }}</span>
    <input
      v-model="data.url"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label v-if="optionInterval" class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.lb.interval') }} ({{ $t('date.s') }})</span>
    <input
      v-model.number="interval"
      type="number"
      dir="ltr"
      min="3"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label v-if="optionTolerance" class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.lb.tolerance') }} ({{ $t('date.ms') }})</span>
    <input
      v-model.number="tolerance"
      type="number"
      dir="ltr"
      min="0"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label v-if="optionIdle" class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('transport.idleTimeout') }} ({{ $t('date.m') }})</span>
    <input
      v-model.number="idle_timeout"
      type="number"
      dir="ltr"
      min="0"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <div
    role="switch"
    tabindex="0"
    :aria-checked="!!data.interrupt_exist_connections"
    :aria-label="$t('types.lb.interruptConn')"
    class="col-span-2 sm:col-span-3 min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="data.interrupt_exist_connections = !data.interrupt_exist_connections"
    @keydown.enter.prevent="data.interrupt_exist_connections = !data.interrupt_exist_connections"
    @keydown.space.prevent="data.interrupt_exist_connections = !data.interrupt_exist_connections"
  >
    <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.lb.interruptConn') }}</span>
    <ToggleSwitch :model-value="!!data.interrupt_exist_connections" :label="$t('types.lb.interruptConn')" @update:model-value="data.interrupt_exist_connections = $event" />
  </div>
  <div class="col-span-2 sm:col-span-3 flex flex-col gap-2">
    <button
      type="button"
      :aria-expanded="menu"
      :aria-label="$t('types.lb.urlTestOptions')"
      class="self-start inline-flex items-center gap-1 px-2 py-0.5 rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary font-label text-label-sm transition-colors cursor-pointer"
      @click="menu = !menu"
    >
      <span class="material-symbols-outlined text-[14px]" aria-hidden="true">tune</span>
      <span>{{ $t('types.lb.urlTestOptions') }}</span>
    </button>
    <div v-if="menu" class="grid grid-cols-2 gap-1.5">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionUrl"
        :aria-label="$t('types.lb.testUrl')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionUrl = !optionUrl"
        @keydown.enter.prevent="optionUrl = !optionUrl"
        @keydown.space.prevent="optionUrl = !optionUrl"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.lb.testUrl') }}</span>
        <ToggleSwitch :model-value="optionUrl" :label="$t('types.lb.testUrl')" @update:model-value="optionUrl = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionInterval"
        :aria-label="$t('types.lb.interval')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionInterval = !optionInterval"
        @keydown.enter.prevent="optionInterval = !optionInterval"
        @keydown.space.prevent="optionInterval = !optionInterval"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.lb.interval') }}</span>
        <ToggleSwitch :model-value="optionInterval" :label="$t('types.lb.interval')" @update:model-value="optionInterval = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionTolerance"
        :aria-label="$t('types.lb.tolerance')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionTolerance = !optionTolerance"
        @keydown.enter.prevent="optionTolerance = !optionTolerance"
        @keydown.space.prevent="optionTolerance = !optionTolerance"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.lb.tolerance') }}</span>
        <ToggleSwitch :model-value="optionTolerance" :label="$t('types.lb.tolerance')" @update:model-value="optionTolerance = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionIdle"
        :aria-label="$t('transport.idleTimeout')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionIdle = !optionIdle"
        @keydown.enter.prevent="optionIdle = !optionIdle"
        @keydown.space.prevent="optionIdle = !optionIdle"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('transport.idleTimeout') }}</span>
        <ToggleSwitch :model-value="optionIdle" :label="$t('transport.idleTimeout')" @update:model-value="optionIdle = $event" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { Outbound } from '@/types/outbounds'

// Only the URLTest outbound fields this form reads or writes.
interface UrlTestData {
  outbounds?: string[]
  url?: string
  interval?: string
  tolerance?: number
  idle_timeout?: string
  interrupt_exist_connections?: boolean
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as UrlTestData)

const props = defineProps<{
  tags: string[]
}>()

const tags = computed((): string[] => props.tags ?? [])

const outbounds = computed((): string[] => data.value.outbounds ?? [])

function toggleTag(tag: string) {
  const cur = outbounds.value
  data.value.outbounds = cur.includes(tag) ? cur.filter(t => t !== tag) : [...cur, tag]
}

const menu = ref(false)

const optionUrl = computed({
  get: (): boolean => data.value.url != undefined,
  set: (v:boolean) => { data.value.url = v ? 'https://www.gstatic.com/generate_204' : undefined },
})

const optionInterval = computed({
  get: (): boolean => data.value.interval != undefined,
  set: (v:boolean) => { data.value.interval = v ? '3s' : undefined },
})

const optionTolerance = computed({
  get: (): boolean => data.value.tolerance != undefined,
  set: (v:boolean) => { data.value.tolerance = v ? 50 : undefined },
})

const optionIdle = computed({
  get: (): boolean => data.value.idle_timeout != undefined,
  set: (v:boolean) => { data.value.idle_timeout = v ? '30m' : undefined },
})

const interval = computed({
  get: (): number => data.value.interval ? parseInt(data.value.interval.replace('s','')) : 3,
  set: (v:number) => { data.value.interval = v > 0 ? v + 's' : '3s' },
})

const tolerance = computed({
  get: (): number => data.value.tolerance ? parseInt(String(data.value.tolerance)) : 0,
  set: (v:number) => { data.value.tolerance = v > 0 ? v : 0 },
})

const idle_timeout = computed({
  get: (): number => data.value.idle_timeout ? parseInt(data.value.idle_timeout.replace('m','')) : 30,
  set: (v:number) => { data.value.idle_timeout = v > 0 ? v + 'm' : '0m' },
})
</script>
