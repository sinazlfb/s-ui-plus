<template>
  <FormSection icon="tune" title="DERP" ltr>
    <template #actions>
      <button
        id="toggle-derp-opts"
        type="button"
        :aria-expanded="menu"
        class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary font-label text-label-sm transition-colors cursor-pointer"
        @click="menu = !menu"
      >
        <span class="material-symbols-outlined text-[14px]" aria-hidden="true">tune</span>
        <span>{{ $t('types.derp.options') }}</span>
      </button>
    </template>

    <div v-if="menu" class="grid grid-cols-1 sm:grid-cols-2 gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionVerifyCE"
        :aria-label="$t('types.derp.verifyClientEndpoint')"
        :class="rowCls"
        @click="optionVerifyCE = !optionVerifyCE"
        @keydown.enter.prevent="optionVerifyCE = !optionVerifyCE"
        @keydown.space.prevent="optionVerifyCE = !optionVerifyCE"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.derp.verifyClientEndpoint') }}</span>
        <ToggleSwitch :model-value="optionVerifyCE" :label="$t('types.derp.verifyClientEndpoint')" @update:model-value="optionVerifyCE = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionVerifyCU"
        :aria-label="$t('types.derp.verifyClientUrl')"
        :class="rowCls"
        @click="optionVerifyCU = !optionVerifyCU"
        @keydown.enter.prevent="optionVerifyCU = !optionVerifyCU"
        @keydown.space.prevent="optionVerifyCU = !optionVerifyCU"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.derp.verifyClientUrl') }}</span>
        <ToggleSwitch :model-value="optionVerifyCU" :label="$t('types.derp.verifyClientUrl')" @update:model-value="optionVerifyCU = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionHome"
        :aria-label="$t('pages.home')"
        :class="rowCls"
        @click="optionHome = !optionHome"
        @keydown.enter.prevent="optionHome = !optionHome"
        @keydown.space.prevent="optionHome = !optionHome"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('pages.home') }}</span>
        <ToggleSwitch :model-value="optionHome" :label="$t('pages.home')" @update:model-value="optionHome = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionMesh"
        :aria-label="$t('types.derp.meshWith')"
        :class="rowCls"
        @click="optionMesh = !optionMesh"
        @keydown.enter.prevent="optionMesh = !optionMesh"
        @keydown.space.prevent="optionMesh = !optionMesh"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.derp.meshWith') }}</span>
        <ToggleSwitch :model-value="optionMesh" :label="$t('types.derp.meshWith')" @update:model-value="optionMesh = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionStun"
        :aria-label="$t('types.derp.stun')"
        :class="rowCls"
        @click="optionStun = !optionStun"
        @keydown.enter.prevent="optionStun = !optionStun"
        @keydown.space.prevent="optionStun = !optionStun"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.derp.stun') }}</span>
        <ToggleSwitch :model-value="optionStun" :label="$t('types.derp.stun')" @update:model-value="optionStun = $event" />
      </div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
      <label for="derp-config-path" class="flex flex-col gap-1" :class="optionHome ? '' : 'sm:col-span-2'">
        <span :class="labelCls">{{ $t('types.derp.configPath') }}</span>
        <input
          id="derp-config-path"
          v-model="data.config_path"
          type="text"
          dir="ltr"
          placeholder="/etc/sing-box/derp.yaml"
          :class="topFieldCls"
        >
      </label>
      <label v-if="optionHome" for="derp-home" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('pages.home') }}</span>
        <input
          id="derp-home"
          v-model="data.home"
          type="text"
          dir="ltr"
          placeholder="blank | http[s]://example.com:port/path"
          :class="topFieldCls"
        >
      </label>
    </div>

    <MultiSelect
      v-if="optionVerifyCE"
      :model-value="data.verify_client_endpoint ?? []"
      :items="tsItems"
      :label="$t('types.derp.verifyClientEndpoint')"
      @update:model-value="data.verify_client_endpoint = $event as string[]"
    />

    <template v-if="optionVerifyCU">
      <div class="flex items-center justify-between gap-2">
        <span :class="labelCls">{{ $t('types.derp.verifyClientUrl') }}</span>
        <button
          type="button"
          :aria-label="$t('actions.add')"
          :title="$t('actions.add')"
          class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
          @click="data.verify_client_url?.push({url: ''})"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
        </button>
      </div>
      <div
        v-for="clientUrl, index in data.verify_client_url"
        :key="index"
        class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col gap-2"
      >
        <div class="flex items-end gap-1.5">
          <label :for="'derp-verify-url-' + index" class="flex-1 min-w-0 flex flex-col gap-1">
            <span :class="labelCls">{{ $t('types.derp.verifyClientUrl') }}</span>
            <input
              :id="'derp-verify-url-' + index"
              v-model="clientUrl.url"
              type="text"
              dir="ltr"
              placeholder="https://example.com/verify"
              :class="fieldCls"
            >
          </label>
          <button
            type="button"
            :aria-label="$t('actions.del')"
            :title="$t('actions.del')"
            class="w-7 h-7 shrink-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container flex items-center justify-center transition-colors cursor-pointer"
            @click="data.verify_client_url?.splice(index, 1)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">delete</span>
          </button>
        </div>
        <Dial :dial="clientUrl" />
      </div>
    </template>

    <template v-if="optionMesh">
      <div class="flex items-center justify-between gap-2">
        <span :class="labelCls">{{ $t('types.derp.meshWith') }}</span>
        <button
          type="button"
          :aria-label="$t('actions.add')"
          :title="$t('actions.add')"
          class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
          @click="data.mesh_with?.push({tls: {}})"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
        </button>
      </div>
      <div
        v-for="mesh, index in data.mesh_with"
        :key="index"
        class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col gap-2"
      >
        <div class="grid grid-cols-1 sm:grid-cols-12 gap-2 items-end">
          <label :for="'derp-mesh-addr-' + index" class="sm:col-span-4 flex flex-col gap-1">
            <span :class="labelCls">{{ $t('out.addr') }}</span>
            <input
              :id="'derp-mesh-addr-' + index"
              v-model="mesh.server"
              type="text"
              dir="ltr"
              placeholder="mesh.example.com"
              :class="fieldCls"
            >
          </label>
          <label :for="'derp-mesh-port-' + index" class="sm:col-span-3 flex flex-col gap-1">
            <span :class="labelCls">{{ $t('out.port') }}</span>
            <input
              :id="'derp-mesh-port-' + index"
              v-model.number="mesh.server_port"
              type="number"
              dir="ltr"
              min="0"
              :class="fieldCls + ' tabular-nums'"
            >
          </label>
          <label :for="'derp-mesh-host-' + index" class="sm:col-span-4 flex flex-col gap-1">
            <span :class="labelCls">{{ $t('transport.host') }}</span>
            <input
              :id="'derp-mesh-host-' + index"
              v-model="mesh.host"
              type="text"
              dir="ltr"
              :class="fieldCls"
            >
          </label>
          <div class="sm:col-span-1 flex justify-end">
            <button
              type="button"
              :aria-label="$t('actions.del')"
              :title="$t('actions.del')"
              class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container flex items-center justify-center transition-colors cursor-pointer"
              @click="data.mesh_with?.splice(index, 1)"
            >
              <span class="material-symbols-outlined text-[16px]" aria-hidden="true">delete</span>
            </button>
          </div>
        </div>
        <Dial :dial="mesh" />
        <OutTLS :outbound="mesh" />
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <div class="inline-flex p-0.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface">
          <button
            type="button"
            class="px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
            :class="usePskText == 0 ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
            @click="usePskText = 0; delete data.mesh_psk_file"
          >{{ $t('types.derp.meshPsk') }}</button>
          <button
            type="button"
            class="px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
            :class="usePskText == 1 ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
            @click="usePskText = 1; delete data.mesh_psk"
          >{{ $t('types.derp.meshPskFile') }}</button>
        </div>
      </div>
      <label v-if="usePskText == 1" for="derp-mesh-psk-file" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.derp.meshPskFile') }}</span>
        <input
          id="derp-mesh-psk-file"
          v-model="data.mesh_psk_file"
          type="text"
          dir="ltr"
          :class="topFieldCls"
        >
      </label>
      <label v-else for="derp-mesh-psk" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.derp.meshPsk') }}</span>
        <input
          id="derp-mesh-psk"
          v-model="data.mesh_psk"
          type="text"
          dir="ltr"
          :class="topFieldCls"
        >
      </label>
    </template>

    <div v-if="optionStun && data.stun" class="flex flex-col gap-1.5">
      <span :class="labelCls">{{ $t('types.derp.stun') }}</span>
      <Listen :data="stun" :in-tags="inTags" />
    </div>
  </FormSection>
</template>

<script setup lang="ts">
import FormSection from '@/components/FormSection.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import MultiSelect from '@/components/MultiSelect.vue'
import { computed, ref } from 'vue'
import Dial from '@/components/Dial.vue'
import OutTLS from '../tls/OutTLS.vue'
import Listen from '../Listen.vue'
import { Dial as DialOptions } from '@/types/dial'
import { Listen as ListenOptions } from '@/types/inbounds'
import { oTls } from '@/types/tls'
import { Srv } from '@/types/services'

// A client the DERP server verifies over HTTP; Dial.vue edits the dial fields.
interface VerifyClientUrl extends DialOptions {
  url: string
}

// A peer this server meshes with; Dial.vue and OutTLS.vue edit the rest.
interface MeshNode extends DialOptions {
  server?: string
  server_port?: number
  host?: string
  tls?: oTls
}

// The embedded STUN server; Listen.vue edits the listen fields inside it.
interface StunOptions extends Partial<ListenOptions> {
  enabled?: boolean
}

// Only the derp fields this form reads or writes.
interface DerpData {
  config_path?: string
  home?: string
  verify_client_endpoint?: string[]
  verify_client_url?: VerifyClientUrl[]
  mesh_with?: MeshNode[]
  mesh_psk?: string
  mesh_psk_file?: string
  stun?: StunOptions
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Srv>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as DerpData)

const props = defineProps<{
  tsTags: string[]
  inTags: string[]
}>()

const labelCls = 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'
const fieldCls = 'w-full min-w-0 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'
const rowCls = 'min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer'
const topFieldCls = 'w-full min-w-0 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'

// Listen.vue edits the listen options of whatever object it is given, and the
// STUN section only renders once stun exists.
const stun = computed(() => data.value.stun as unknown as Srv)

const tsItems = computed(() => (props.tsTags ?? []).map((t: string) => ({ title: t, value: t })))

const menu = ref(false)
const usePskText = ref(data.value.mesh_psk == undefined ? 1 : 0)

const optionVerifyCE = computed({
  get: (): boolean => data.value.verify_client_endpoint != undefined,
  set: (v: boolean) => { data.value.verify_client_endpoint = v ? [] : undefined },
})

const optionVerifyCU = computed({
  get: (): boolean => data.value.verify_client_url != undefined,
  set: (v: boolean) => { data.value.verify_client_url = v ? [{ url: '' }] : undefined },
})

const optionHome = computed({
  get: (): boolean => data.value.home != undefined,
  set: (v: boolean) => { data.value.home = v ? '' : undefined },
})

const optionMesh = computed({
  get: (): boolean => data.value.mesh_with != undefined,
  set: (v: boolean) => {
    if (v) {
      data.value.mesh_with = [{ tls: {} }]
      delete data.value.mesh_psk_file
      data.value.mesh_psk = ''
    } else {
      delete data.value.mesh_with
      delete data.value.mesh_psk_file
      delete data.value.mesh_psk
    }
  },
})

const optionStun = computed({
  get: (): boolean => data.value.stun != undefined,
  set: (v: boolean) => { data.value.stun = v ? { enabled: true } : undefined },
})
</script>
