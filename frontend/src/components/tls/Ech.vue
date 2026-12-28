<template>
  <FormSection icon="enhanced_encryption" title="ECH" ltr>
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="enabled"
        :aria-label="$t('enable')"
        :class="rowCls"
        @click="enabled = !enabled"
        @keydown.enter.prevent="enabled = !enabled"
        @keydown.space.prevent="enabled = !enabled"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('enable') }}</span>
        <ToggleSwitch :model-value="enabled" :label="$t('enable')" @update:model-value="enabled = $event" />
      </div>
    </div>

    <template v-if="enabled">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="inline-flex p-0.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface">
          <button
            type="button"
            class="px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
            :class="useEchPath == 0 ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
            @click="useEchPath = 0; delete ech.key"
          >{{ $t('tls.usePath') }}</button>
          <button
            type="button"
            class="px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
            :class="useEchPath == 1 ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
            @click="useEchPath = 1; delete ech.key_path"
          >{{ $t('tls.useText') }}</button>
        </div>
        <button
          type="button"
          :aria-label="$t('actions.generate')"
          :title="$t('actions.generate')"
          :disabled="loading"
          class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed"
          @click="genDialog = !genDialog"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">key</span>
        </button>
      </div>

      <div v-if="genDialog" class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col gap-2">
        <div class="flex items-center justify-between gap-2">
          <span class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.echPublicName') }}</span>
          <button
            type="button"
            :aria-label="$t('actions.close')"
            :title="$t('actions.close')"
            class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface flex items-center justify-center transition-colors cursor-pointer"
            @click="genDialog = false"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">close</span>
          </button>
        </div>
        <p class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.echPublicNameAbout') }}</p>
        <p class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.echQueryAbout') }}</p>
        <input
          v-model="publicName"
          type="text"
          dir="ltr"
          placeholder="public.example.com"
          :class="cardFieldCls"
          @keyup.enter="genECH"
        >
        <div class="flex items-center justify-end gap-2">
          <button
            type="button"
            class="px-3 py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high font-label text-label-lg transition-colors cursor-pointer"
            @click="genDialog = false"
          >
            <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
          </button>
          <button
            type="button"
            :disabled="loading || publicName.trim() == ''"
            class="inline-flex items-center justify-center gap-2 px-4 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-label text-label-lg hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
            @click="genECH"
          >
            <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
            <span class="font-label text-label-lg">{{ $t('actions.generate') }}</span>
          </button>
        </div>
      </div>

      <label v-if="useEchPath == 0" for="ech-key-path" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('tls.keyPath') }}</span>
        <input
          id="ech-key-path"
          v-model="ech.key_path"
          type="text"
          dir="ltr"
          :class="fieldCls"
        >
      </label>
      <label v-else for="ech-key-text" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('tls.key') }}</span>
        <textarea
          id="ech-key-text"
          v-model="echKeyText"
          rows="3"
          dir="ltr"
          :class="fieldCls"
        ></textarea>
      </label>

      <label v-if="oTls.ech" for="ech-query-server-name" class="flex flex-col gap-1 sm:w-1/2">
        <span :class="labelCls">{{ $t('tls.queryServerName') }}</span>
        <input
          id="ech-query-server-name"
          v-model="oTls.ech.query_server_name"
          type="text"
          dir="ltr"
          placeholder="ech.example.com"
          :disabled="hasConfig"
          :class="fieldCls + ' disabled:opacity-55 disabled:cursor-not-allowed'"
        >
        <span v-if="hasConfig" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.echQueryDisabled') }}</span>
      </label>

      <label for="ech-config" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('tls.cert') }}</span>
        <textarea
          id="ech-config"
          v-model="echConfigText"
          rows="3"
          dir="ltr"
          :class="fieldCls"
        ></textarea>
      </label>
    </template>
  </FormSection>
</template>

<script setup lang="ts">
import FormSection from '@/components/FormSection.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed, ref } from 'vue'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import { iTls as ITlsOptions, oTls as OTlsOptions } from '@/types/tls'
import { push } from 'notivue'

// Only the ECH fields this form reads or writes on the server half of a TLS
// config.
interface EchInTls {
  server_name?: string
  ech?: {
    enabled: boolean
    key?: string[]
    key_path?: string
  }
}

// The matching client half: it carries the published config rather than the
// key.
interface EchOutTls {
  ech?: {
    enabled?: boolean
    config?: string[]
    query_server_name?: string
  }
}

// The parent owns both objects and this component edits them in place, so they
// are models rather than plain props.
const iTlsModel = defineModel<ITlsOptions>('iTls', { required: true })
const oTlsModel = defineModel<OTlsOptions>('oTls', { required: true })

// Narrow once to the fields this form touches. The computeds return the same
// objects, so edits still reach the parent.
const iTls = computed(() => iTlsModel.value as unknown as EchInTls)
const oTls = computed(() => oTlsModel.value as unknown as EchOutTls)

const labelCls = 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'
const fieldCls = 'w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'
const cardFieldCls = 'w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'
const rowCls = 'min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer'

const useEchPath = ref(iTls.value?.ech?.key ? 1 : 0)
const loading = ref(false)
// The cleartext outer SNI baked into the generated config. It is only an
// input to the generator, asked for when generating; sing-box keeps no field
// for it.
const genDialog = ref(false)
const publicName = ref('')

const ech = computed(() => iTls.value.ech as NonNullable<EchInTls['ech']>)
// The client half is written whenever the server half is, so it is present
// wherever this form is shown.
const oEch = computed(() => oTls.value.ech as NonNullable<EchOutTls['ech']>)

const enabled = computed({
  get: (): boolean => ech.value?.enabled ?? false,
  set: (v: boolean) => {
    iTls.value.ech = v ? { enabled: true } : undefined
    oTls.value.ech = v ? {} : undefined
  },
})

const echKeyText = computed({
  get: (): string => ech.value?.key ? ech.value.key.join('\n') : '',
  set: (newValue: string) => { ech.value.key = newValue.split('\n') },
})

// A client with a config uses it and never looks one up, so the query name
// only matters while the config is empty.
const hasConfig = computed((): boolean => (oTls.value.ech?.config ?? []).some(l => l.trim() != ''))

const echConfigText = computed({
  get: (): string => oTls.value.ech?.config ? oTls.value.ech.config.join('\n') : '',
  set: (newValue: string) => { oEch.value.config = newValue.split('\n') },
})

async function genECH() {
  // Was the real server_name, or the literal '' without one, so the outer SNI
  // gave away the name ECH is meant to hide
  const name = publicName.value.trim()
  if (name == '') return
  loading.value = true
  // The endpoint answers with the generated PEM blocks, one line per entry.
  const msg = await HttpUtils.get<string[]>('api/keypairs', {
    k: "ech",
    o: name
  })
  loading.value = false
  if (msg.success && iTls.value.ech && oTls.value.ech) {
    genDialog.value = false
    iTls.value.ech.key_path = undefined
    useEchPath.value = 1
    if (msg.obj.length > 0) {
      let config = <string[]>[]
      let key = <string[]>[]
      let isConfig = false
      let isKey = false

      msg.obj.forEach((line: string) => {
        if (line === "-----BEGIN ECH CONFIGS-----") {
          isConfig = true
          isKey = false
          config.push(line)
        } else if (line === "-----END ECH CONFIGS-----") {
          isConfig = false
          config.push(line)
        } else if (line === "-----BEGIN ECH KEYS-----") {
          isKey = true
          isConfig = false
          key.push(line)
        } else if (line === "-----END ECH KEYS-----") {
          isKey = false
          key.push(line)
        } else if (isConfig) {
          config.push(line)
        } else if (isKey) {
          key.push(line)
        }
      })
      iTls.value.ech.key = key ?? undefined
      oTls.value.ech.config = config ?? undefined
      // Has no effect next to the config just written
      delete oTls.value.ech.query_server_name

    } else {
      push.error({
        message: i18n.global.t('error') + ": " + msg.obj
      })
    }
  }
}
</script>
