<template>
  <FormSection icon="tune" title="API" ltr>
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
      <label for="api-secret" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.api.secret') }}</span>
        <div class="flex items-center gap-1">
          <input
            id="api-secret"
            v-model="data.secret"
            type="password"
            dir="ltr"
            autocomplete="off"
            :class="fieldCls"
          >
          <button
            v-if="data.secret"
            type="button"
            :aria-label="$t('actions.del')"
            :title="$t('actions.del')"
            class="w-7 h-7 shrink-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-error dark:hover:text-dark-error flex items-center justify-center transition-colors cursor-pointer"
            @click="delete data.secret"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">close</span>
          </button>
        </div>
      </label>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!data.access_control_allow_private_network"
        :aria-label="$t('types.api.allowPrivateNetwork')"
        :class="rowCls"
        @click="data.access_control_allow_private_network = !data.access_control_allow_private_network"
        @keydown.enter.prevent="data.access_control_allow_private_network = !data.access_control_allow_private_network"
        @keydown.space.prevent="data.access_control_allow_private_network = !data.access_control_allow_private_network"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.api.allowPrivateNetwork') }}</span>
        <ToggleSwitch :model-value="!!data.access_control_allow_private_network" :label="$t('types.api.allowPrivateNetwork')" @update:model-value="data.access_control_allow_private_network = $event" />
      </div>
    </div>

    <ChipsInput
      :model-value="allowOrigin"
      :label="$t('types.api.allowOrigin')"
      :placeholder="$t('types.api.allowOrigin')"
      @update:model-value="allowOrigin = $event"
    />

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="dashboardEnabled"
        :aria-label="$t('types.api.dashboard')"
        :class="rowCls"
        @click="dashboardEnabled = !dashboardEnabled"
        @keydown.enter.prevent="dashboardEnabled = !dashboardEnabled"
        @keydown.space.prevent="dashboardEnabled = !dashboardEnabled"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.api.dashboard') }}</span>
        <ToggleSwitch :model-value="dashboardEnabled" :label="$t('types.api.dashboard')" @update:model-value="dashboardEnabled = $event" />
      </div>
      <label v-if="dashboardEnabled" for="api-dashboard-path" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.api.dashboardPath') }}</span>
        <input
          id="api-dashboard-path"
          v-model="dashboardPath"
          type="text"
          dir="ltr"
          :class="fieldCls"
        >
      </label>
    </div>

    <!-- Letting sing-box fetch the dashboard itself needs the full object
         form, so it stays behind a toggle: without it the setting keeps the
         short boolean or path shape. -->
    <template v-if="dashboardEnabled">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="dashboardDownload"
        :aria-label="$t('types.api.dashboardDownload')"
        :class="rowCls"
        @click="dashboardDownload = !dashboardDownload"
        @keydown.enter.prevent="dashboardDownload = !dashboardDownload"
        @keydown.space.prevent="dashboardDownload = !dashboardDownload"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.api.dashboardDownload') }}</span>
        <ToggleSwitch :model-value="dashboardDownload" :label="$t('types.api.dashboardDownload')" @update:model-value="dashboardDownload = $event" />
      </div>
      <div v-if="dashboardDownload" class="grid grid-cols-1 sm:grid-cols-3 gap-2 items-end">
        <label for="api-dashboard-url" class="sm:col-span-3 flex flex-col gap-1">
          <span :class="labelCls">{{ $t('types.api.dashboardUrl') }}</span>
          <input
            id="api-dashboard-url"
            v-model="dashboardDownloadUrl"
            type="text"
            dir="ltr"
            placeholder="https://example.com/dashboard.zip"
            :class="fieldCls"
          >
        </label>
        <label for="api-dashboard-client" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('basic.httpClient.title') }}</span>
          <select
            id="api-dashboard-client"
            :value="dashboardHttpClient ?? ''"
            dir="ltr"
            data-digits="latin"
            :class="fieldCls"
            @change="dashboardHttpClient = (($event.target as HTMLSelectElement).value || undefined)"
          >
            <option value="">—</option>
            <option v-for="c in httpClients" :key="c" :value="c">{{ c }}</option>
          </select>
        </label>
        <label for="api-dashboard-interval" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('ruleset.interval') }} ({{ $t('date.d') }})</span>
          <input
            id="api-dashboard-interval"
            v-model.number="dashboardInterval"
            type="number"
            dir="ltr"
            min="0"
            :class="fieldCls + ' tabular-nums'"
          >
        </label>
      </div>
    </template>
  </FormSection>
</template>

<script setup lang="ts">
import FormSection from '@/components/FormSection.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import ChipsInput from '@/components/ChipsInput.vue'
import { computed } from 'vue'
import { httpClientTags, refTag } from '@/plugins/httpClient'
import { HttpClientRef } from '@/types/httpClient'
import { Srv } from '@/types/services'

// The object form of dashboard, the widest of the three shapes it accepts.
interface DashboardOptions {
  enabled?: boolean
  path?: string
  download_url?: string
  http_client?: HttpClientRef
  update_interval?: string
}

// Only the api fields this form reads or writes.
interface ApiData {
  secret?: string
  access_control_allow_origin?: string[]
  access_control_allow_private_network?: boolean
  dashboard?: boolean | string | DashboardOptions
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Srv>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as ApiData)

const labelCls = 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'
const fieldCls = 'w-full min-w-0 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'
const rowCls = 'min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer'

const allowOrigin = computed({
  get: (): string[] => data.value.access_control_allow_origin ?? [],
  set: (v: string[]) => {
    if (v.length > 0) data.value.access_control_allow_origin = v
    else delete data.value.access_control_allow_origin
  },
})

// The object form when dashboard already holds one, for the fields only it can
// carry.
const dashboardObject = computed((): DashboardOptions | undefined => {
  const dashboard = data.value.dashboard
  return dashboard && typeof dashboard === 'object' ? dashboard : undefined
})

const httpClients = computed((): string[] => httpClientTags())

const dashboardEnabled = computed({
  get: (): boolean => {
    const dashboard = data.value.dashboard
    if (typeof dashboard === 'boolean') return dashboard
    if (typeof dashboard === 'string') return dashboard.length > 0
    return dashboard?.enabled === true
  },
  set: (v: boolean) => {
    if (!v) {
      delete data.value.dashboard
      return
    }
    data.value.dashboard = true
  },
})

const dashboardPath = computed({
  get: (): string => {
    const dashboard = data.value.dashboard
    if (typeof dashboard === 'string') return dashboard
    if (dashboard && typeof dashboard === 'object') return dashboard.path ?? ''
    return ''
  },
  set: (v: string) => {
    const dashboard = data.value.dashboard
    if (dashboard && typeof dashboard === 'object') {
      if (v) dashboard.path = v
      else delete dashboard.path
      return
    }
    data.value.dashboard = v ? v : true
  },
})

// Turning this off drops the download settings and lets the value fall
// back to its short form.
const dashboardDownload = computed({
  get: (): boolean => {
    const dashboard = dashboardObject.value
    if (!dashboard) return false
    return dashboard.download_url != undefined
      || dashboard.http_client != undefined
      || dashboard.update_interval != undefined
  },
  set: (v: boolean) => {
    if (v) {
      asObject().download_url = ''
      return
    }
    const dashboard = dashboardObject.value
    if (!dashboard) return
    const path = dashboard.path
    data.value.dashboard = path ? path : true
  },
})

const dashboardDownloadUrl = computed({
  get: (): string => dashboardObject.value?.download_url ?? '',
  set: (v: string) => {
    const dashboard = asObject()
    if (v) dashboard.download_url = v
    else delete dashboard.download_url
  },
})

const dashboardHttpClient = computed({
  get: (): string | undefined => refTag(dashboardObject.value?.http_client),
  set: (v: string | undefined) => {
    const dashboard = asObject()
    if (v) dashboard.http_client = v
    else delete dashboard.http_client
  },
})

const dashboardInterval = computed({
  get: (): number => {
    const interval = dashboardObject.value?.update_interval
    return interval ? parseInt(String(interval).replace('d', '')) : 0
  },
  set: (v: number) => {
    const dashboard = asObject()
    if (v > 0) dashboard.update_interval = v + 'd'
    else delete dashboard.update_interval
  },
})

// dashboard accepts a bool, a path string or an object. Anything beyond
// enabled and path needs the object, so the short forms are widened on
// demand rather than up front.
function asObject(): DashboardOptions {
  const dashboard = data.value.dashboard
  if (dashboard && typeof dashboard === 'object') return dashboard
  const widened: DashboardOptions = { enabled: true }
  if (typeof dashboard === 'string' && dashboard.length > 0) widened.path = dashboard
  data.value.dashboard = widened
  return widened
}
</script>
