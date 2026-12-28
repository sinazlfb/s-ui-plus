<template>
  <label class="flex flex-col gap-1 sm:col-span-2">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tor.execPath') }}</span>
    <input
      v-model="data.executable_path"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1 sm:col-span-2">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tor.dataDir') }}</span>
    <input
      v-model="data.data_directory"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="col-span-full flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tor.extArgs') + ' ' + $t('commaSeparated') }}</span>
    <input
      v-model="extra_args"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <div class="col-span-full flex flex-col gap-1.5 pt-1 border-t border-light-outline-variant dark:border-dark-outline-variant">
    <div class="flex items-center justify-between gap-2">
      <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">Torrc</span>
      <button
        type="button"
        :aria-label="$t('actions.add')"
        :title="$t('actions.add')"
        class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
        @click="add_torrc_option"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
      </button>
    </div>
    <div
      v-for="(torrc, index) in torrc_options"
      :key="index"
      class="grid grid-cols-[1fr_1fr_auto] gap-1.5 items-end"
    >
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('objects.key') }}</span>
        <input
          v-model="torrc.name"
          type="text"
          dir="ltr"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @input="update_key(index, ($event.target as HTMLInputElement).value)"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('objects.value') }}</span>
        <input
          v-model="torrc.value"
          type="text"
          dir="ltr"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @input="update_value(index, ($event.target as HTMLInputElement).value)"
        >
      </label>
      <button
        type="button"
        :aria-label="$t('actions.del')"
        :title="$t('actions.del')"
        class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container flex items-center justify-center transition-colors cursor-pointer"
        @click="del_torrc_option(index)"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">delete</span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Outbound } from '@/types/outbounds'

type torrc_option = {
  name: string
  value: string
}

// Only the Tor outbound fields this form reads or writes. A torrc key may be
// repeated, so its value is either one string or a list of them.
interface TorData {
  executable_path?: string
  data_directory?: string
  extra_args?: string[]
  torrc?: Record<string, string | string[]>
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as TorData)

const torrc_options = computed({
  get: (): torrc_option[] => {
    const options: torrc_option[] = []
    const h = data.value.torrc
    if (h) {
      Object.keys(h).forEach(key => {
        const value = h[key]
        if (Array.isArray(value)){
          value.forEach((v:string) => options.push({ name: key, value: v }))
        } else {
          options.push({ name: key, value: value })
        }
      })
    }
    return options
  },
  set: (v:torrc_option[]) => {
    if (v.length>0) {
      const torrc: Record<string, string | string[]> = {}
      v.forEach((h:torrc_option) => {
        const current = torrc[h.name]
        if (current) {
          if (Array.isArray(current)) {
            current.push(h.value)
          } else {
            torrc[h.name] = [current, h.value]
          }
        } else {
          torrc[h.name] = h.value
        }
      })
      data.value.torrc = torrc
    } else {
      data.value.torrc = undefined
    }
  },
})

const extra_args = computed({
  get: (): string | undefined => data.value.extra_args?.join(','),
  set: (v:string) => { data.value.extra_args = v.length > 0 ? v.split(',') : undefined },
})

function add_torrc_option() {
  torrc_options.value = [...torrc_options.value, {name: "", value: ""}]
}

function del_torrc_option(i:number) {
  const h = torrc_options.value
  h.splice(i,1)
  torrc_options.value = h
}

function update_key(i:number,k:string) {
  const h = torrc_options.value
  h[i].name = k
  torrc_options.value = h
}

function update_value(i:number,v:string) {
  const h = torrc_options.value
  h[i].value = v
  torrc_options.value = h
}
</script>
