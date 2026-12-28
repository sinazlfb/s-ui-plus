<template>
  <template v-if="direction == 'in'">
    <div class="sm:col-span-3 flex flex-wrap items-center justify-between gap-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">Padding scheme</span>
      <div class="inline-flex items-center p-0.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant">
        <button
          type="button"
          class="anytls-mode-btn px-2 py-0.5 rounded-md font-label text-label-sm transition-colors cursor-pointer"
          :class="schemeMode === 'default'
            ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
            : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
          :aria-pressed="schemeMode === 'default'"
          @click="useDefaultScheme"
        >
          {{ $t('types.anytls.paddingDefault') }}
        </button>
        <button
          type="button"
          class="anytls-mode-btn px-2 py-0.5 rounded-md font-label text-label-sm transition-colors cursor-pointer"
          :class="schemeMode === 'random'
            ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
            : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
          :aria-pressed="schemeMode === 'random'"
          @click="useRandomScheme"
        >
          {{ $t('types.anytls.paddingRandom') }}
        </button>
        <button
          type="button"
          class="anytls-mode-btn px-2 py-0.5 rounded-md font-label text-label-sm transition-colors"
          :class="schemeMode === 'custom'
            ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
            : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
          :aria-pressed="schemeMode === 'custom'"
          disabled
        >
          {{ $t('types.anytls.paddingCustom') }}
        </button>
      </div>
    </div>
    <label class="sm:col-span-2 flex flex-col gap-1">
      <span class="sr-only">Padding scheme</span>
      <textarea
        v-model="padding_scheme"
        rows="2"
        dir="ltr"
        aria-label="Padding scheme"
        :placeholder="DefaultPaddingScheme.join('\n')"
        class="w-full px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      ></textarea>
    </label>
  </template>
  <template v-else>
    <label v-if="direction == 'out'" class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
      <input
        v-model="data.password"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.anytls.idleInterval') }} ({{ $t('date.s') }})</span>
      <input
        v-model.number="idleInterval"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.anytls.idleTimeout') }} ({{ $t('date.s') }})</span>
      <input
        v-model.number="idleTimeout"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.anytls.minIdle') }}</span>
      <input
        v-model.number="minIdle"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
  </template>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Inbound } from '@/types/inbounds'
import { Outbound } from '@/types/outbounds'
import { DefaultPaddingScheme, generatePaddingScheme, paddingSchemeMode } from '@/plugins/paddingScheme'

// One form serves both directions: the inbound side carries the padding
// scheme, the outbound side the password and the idle session tuning.
interface AnyTlsData {
  padding_scheme?: string[]
  password?: string
  idle_session_check_interval?: string
  idle_session_timeout?: string
  min_idle_session?: number
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound | Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as AnyTlsData)

defineProps<{
  direction: 'in' | 'out' | 'out_json'
}>()

const padding_scheme = computed({
  get: (): string => {
    const scheme = data.value.padding_scheme
    return scheme && scheme.length > 0 ? scheme.join("\n") : ''
  },
  set: (v: string) => { data.value.padding_scheme = v.length > 0 ? v.split("\n") : undefined },
})

// The scheme switch above the textarea. Its state is derived from the text:
// an empty field -- which means the core default -- and the library scheme
// itself read as "default", a scheme in the generator's shape reads as
// "random", and anything else was written or edited by hand and reads as
// "custom". Picking Default clears the field instead of freezing today's
// library scheme into the config, so the inbound keeps following the core
// default when the library's default changes; picking Random rolls a fresh
// generated scheme. Custom is a state, not an action, so its button is
// disabled. The textarea stays editable either way, and clearing the field
// is a real choice that nothing rewrites.
const schemeMode = computed(() => paddingSchemeMode(data.value.padding_scheme))
const useDefaultScheme = () => { data.value.padding_scheme = undefined }
const useRandomScheme = () => { data.value.padding_scheme = generatePaddingScheme() }

const idleInterval = computed({
  get: (): number => {
    const v = data.value.idle_session_check_interval
    return v && v.length > 0 ? parseInt(v.replace('s', '')) : 30
  },
  set: (v: number) => { data.value.idle_session_check_interval = v && v >= 0 ? `${v}s` : undefined },
})

const idleTimeout = computed({
  get: (): number => {
    const v = data.value.idle_session_timeout
    return v && v.length > 0 ? parseInt(v.replace('s', '')) : 30
  },
  set: (v: number) => { data.value.idle_session_timeout = v && v >= 0 ? `${v}s` : undefined },
})

const minIdle = computed({
  get: (): number => data.value.min_idle_session != undefined ? data.value.min_idle_session : 0,
  set: (v: number) => { data.value.min_idle_session = v > 0 ? v : undefined },
})
</script>
