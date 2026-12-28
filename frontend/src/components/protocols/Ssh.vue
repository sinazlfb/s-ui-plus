<template>
  <template v-if="optionKey">
    <div class="col-span-full inline-flex self-start items-center p-0.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant">
      <button
        type="button"
        :aria-pressed="usePath == 0"
        class="ssh-mode-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
        :class="usePath == 0
          ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
          : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
        @click="usePathMode"
      >
        {{ $t('tls.usePath') }}
      </button>
      <button
        type="button"
        :aria-pressed="usePath == 1"
        class="ssh-mode-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
        :class="usePath == 1
          ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
          : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
        @click="useTextMode"
      >
        {{ $t('tls.useText') }}
      </button>
    </div>
    <label v-if="usePath == 0" class="flex flex-col gap-1 sm:col-span-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.keyPath') }}</span>
      <input
        v-model="data.private_key_path"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label v-else class="col-span-full flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.key') }}</span>
      <textarea
        v-model="data.private_key"
        rows="3"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      ></textarea>
    </label>
    <label class="flex flex-col gap-1 sm:col-span-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ssh.passphrase') }}</span>
      <input
        v-model="data.private_key_passphrase"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
  </template>
  <template v-else>
    <label class="flex flex-col gap-1 sm:col-span-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.un') }}</span>
      <input
        v-model="data.user"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1 sm:col-span-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
      <input
        v-model="data.password"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
  </template>
  <label v-if="optionHostKey" class="col-span-full flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ssh.hostKey') }}</span>
    <textarea
      v-model="host_key"
      rows="3"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    ></textarea>
  </label>
  <label v-if="data.host_key_algorithms != undefined" class="flex flex-col gap-1 sm:col-span-2">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ssh.algorithm') + ' ' + $t('commaSeparated') }}</span>
    <input
      v-model="algorithms"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label v-if="data.client_version != undefined" class="flex flex-col gap-1 sm:col-span-2">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ssh.clientVer') }}</span>
    <input
      v-model="data.client_version"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <div class="col-span-full flex flex-col gap-2">
    <button
      type="button"
      :aria-expanded="menu"
      :aria-label="$t('types.ssh.options')"
      class="self-start inline-flex items-center gap-1 px-2 py-0.5 rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary font-label text-label-sm transition-colors cursor-pointer"
      @click="menu = !menu"
    >
      <span class="material-symbols-outlined text-[14px]" aria-hidden="true">tune</span>
      <span>{{ $t('types.ssh.options') }}</span>
    </button>
    <div v-if="menu" class="grid grid-cols-2 gap-1.5">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionKey"
        aria-label="SSH Key"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionKey = !optionKey"
        @keydown.enter.prevent="optionKey = !optionKey"
        @keydown.space.prevent="optionKey = !optionKey"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">SSH Key</span>
        <ToggleSwitch :model-value="optionKey" label="SSH Key" @update:model-value="optionKey = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionHostKey"
        :aria-label="$t('types.ssh.hostKey')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionHostKey = !optionHostKey"
        @keydown.enter.prevent="optionHostKey = !optionHostKey"
        @keydown.space.prevent="optionHostKey = !optionHostKey"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ssh.hostKey') }}</span>
        <ToggleSwitch :model-value="optionHostKey" :label="$t('types.ssh.hostKey')" @update:model-value="optionHostKey = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionAlgorithms"
        :aria-label="$t('types.ssh.algorithm')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionAlgorithms = !optionAlgorithms"
        @keydown.enter.prevent="optionAlgorithms = !optionAlgorithms"
        @keydown.space.prevent="optionAlgorithms = !optionAlgorithms"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ssh.algorithm') }}</span>
        <ToggleSwitch :model-value="optionAlgorithms" :label="$t('types.ssh.algorithm')" @update:model-value="optionAlgorithms = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionVer"
        :aria-label="$t('types.ssh.clientVer')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionVer = !optionVer"
        @keydown.enter.prevent="optionVer = !optionVer"
        @keydown.space.prevent="optionVer = !optionVer"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ssh.clientVer') }}</span>
        <ToggleSwitch :model-value="optionVer" :label="$t('types.ssh.clientVer')" @update:model-value="optionVer = $event" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { Outbound } from '@/types/outbounds'

// Only the SSH outbound fields this form reads or writes. `host_key` holds ''
// between the option being switched on and a value being typed, which is why
// it is not just a list of lines.
interface SshData {
  user?: string
  password?: string
  private_key?: string
  private_key_path?: string
  private_key_passphrase?: string
  host_key?: string[] | ''
  host_key_algorithms?: string[]
  client_version?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as SshData)

const menu = ref(false)
const usePath = ref(0)

const optionKey = computed({
  get: (): boolean => data.value.private_key != undefined || data.value.private_key_path != undefined,
  set: (v: boolean) => {
    usePath.value = 0
    if (v) {
      data.value.private_key_path = ""
      delete data.value.user
      delete data.value.password
    } else {
      delete data.value.private_key_path
      delete data.value.private_key
      delete data.value.private_key_passphrase
    }
  },
})

const optionHostKey = computed({
  get: (): boolean => data.value.host_key != undefined,
  set: (v: boolean) => { data.value.host_key = v ? '' : undefined },
})

const optionAlgorithms = computed({
  get: (): boolean => data.value.host_key_algorithms != undefined,
  set: (v: boolean) => { data.value.host_key_algorithms = v ? [] : undefined },
})

const optionVer = computed({
  get: (): boolean => data.value.client_version != undefined,
  set: (v: boolean) => { data.value.client_version = v ? 'SSH-2.0-OpenSSH_7.4p1' : undefined },
})

const host_key = computed({
  get: (): string => data.value.host_key ? data.value.host_key.join('\n') : '',
  set: (v: string) => { data.value.host_key = v.split('\n') },
})

const algorithms = computed({
  get: (): string => data.value.host_key_algorithms ? data.value.host_key_algorithms.join(',') : '',
  set: (v: string) => { data.value.host_key_algorithms = v.length > 0 ? v.split(',') : undefined },
})

// The key is either read from a file or pasted in; switching clears the other.
function usePathMode() {
  usePath.value = 0
  data.value.private_key = undefined
  data.value.private_key_path = ''
}

function useTextMode() {
  usePath.value = 1
  data.value.private_key_path = undefined
  data.value.private_key = ''
}
</script>
