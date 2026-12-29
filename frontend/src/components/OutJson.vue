<template>
  <article class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
    <header class="flex items-center gap-1.5 pb-1.5 border-b border-light-outline-variant dark:border-dark-outline-variant">
      <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">code</span>
      <h2 class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('pages.basics') }}</h2>
      <div v-if="isHysteria" class="ms-auto">
        <OptionsMenu
          :label="$t(type == inTypes.Hysteria2 ? 'types.hy.hy2Options' : 'types.hy.hyOptions')"
          :options="hysteriaOptions"
        />
      </div>
    </header>

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
      <label v-if="type == inTypes.SOCKS" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('version') }}</span>
        <select
          v-model="inData.out_json.version"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          dir="ltr"
          data-digits="latin"
        >
          <option value="4">4</option>
          <option value="4a">4a</option>
          <option value="5">5</option>
        </select>
      </label>
      <Network v-if="needNetwork" :data="inData.out_json" />
      <UoT v-if="needUot" :data="inData.out_json" />
      <label v-if="type == inTypes.HTTP" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('transport.path') }}</span>
        <input
          v-model="inData.out_json.path"
          type="text"
          dir="ltr"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label v-if="type == inTypes.VMess || type == inTypes.VLESS" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.vless.udpEnc') }}</span>
        <select
          v-model="packet_encoding"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          dir="ltr"
          data-digits="latin"
        >
          <option value="none">none</option>
          <option value="packetaddr">packetaddr</option>
          <option value="xudp">xudp</option>
        </select>
      </label>
      <template v-if="type == inTypes.VMess">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.vmess.security') }}</span>
          <select
            v-model="inData.out_json.security"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            dir="ltr"
            data-digits="latin"
          >
            <option v-for="s in vmessSecurities" :key="s" :value="s">{{ s }}</option>
          </select>
        </label>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!inData.out_json.global_padding"
          :aria-label="$t('types.vmess.globalPadding')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="inData.out_json.global_padding = !inData.out_json.global_padding"
          @keydown.enter.prevent="inData.out_json.global_padding = !inData.out_json.global_padding"
          @keydown.space.prevent="inData.out_json.global_padding = !inData.out_json.global_padding"
        >
          <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.vmess.globalPadding') }}</span>
          <ToggleSwitch :model-value="!!inData.out_json.global_padding" :label="$t('types.vmess.globalPadding')" @update:model-value="inData.out_json.global_padding = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!inData.out_json.authenticated_length"
          :aria-label="$t('types.vmess.authLen')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="inData.out_json.authenticated_length = !inData.out_json.authenticated_length"
          @keydown.enter.prevent="inData.out_json.authenticated_length = !inData.out_json.authenticated_length"
          @keydown.space.prevent="inData.out_json.authenticated_length = !inData.out_json.authenticated_length"
        >
          <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.vmess.authLen') }}</span>
          <ToggleSwitch :model-value="!!inData.out_json.authenticated_length" :label="$t('types.vmess.authLen')" @update:model-value="inData.out_json.authenticated_length = $event" />
        </div>
      </template>
      <!-- The QUIC stream window; recv_window was hysteria's own name for it. -->
      <label v-if="type == inTypes.Hysteria" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.streamWindow') }}</span>
        <input
          v-model="hysteriaStreamWindow"
          type="text"
          dir="ltr"
          placeholder="8mb"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label v-if="type == inTypes.Hysteria2 && inData.out_json.bbr_profile != undefined" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.bbrProfile') }}</span>
        <select
          v-model="inData.out_json.bbr_profile"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          dir="ltr"
          data-digits="latin"
        >
          <option value="conservative">conservative</option>
          <option value="standard">standard</option>
          <option value="aggressive">aggressive</option>
        </select>
      </label>
      <div
        v-if="type == inTypes.Hysteria2 && inData.out_json.disable_chrome_parrot != undefined"
        role="switch"
        tabindex="0"
        :aria-checked="!!inData.out_json.disable_chrome_parrot"
        :aria-label="$t('types.hy.noChromeParrot')"
        class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="inData.out_json.disable_chrome_parrot = !inData.out_json.disable_chrome_parrot"
        @keydown.enter.prevent="inData.out_json.disable_chrome_parrot = !inData.out_json.disable_chrome_parrot"
        @keydown.space.prevent="inData.out_json.disable_chrome_parrot = !inData.out_json.disable_chrome_parrot"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.hy.noChromeParrot') }}</span>
        <ToggleSwitch :model-value="!!inData.out_json.disable_chrome_parrot" :label="$t('types.hy.noChromeParrot')" @update:model-value="inData.out_json.disable_chrome_parrot = $event" />
      </div>
      <template v-if="type == inTypes.TUIC">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">UDP Relay Mode</span>
          <select
            v-model="udp_relay_mode"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            dir="ltr"
            data-digits="latin"
          >
            <option value="">-</option>
            <option value="native">native</option>
            <option value="quic">quic</option>
          </select>
        </label>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!inData.out_json.udp_over_stream"
          aria-label="UDP Over Stream"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="inData.out_json.udp_over_stream = !inData.out_json.udp_over_stream"
          @keydown.enter.prevent="inData.out_json.udp_over_stream = !inData.out_json.udp_over_stream"
          @keydown.space.prevent="inData.out_json.udp_over_stream = !inData.out_json.udp_over_stream"
        >
          <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">UDP Over Stream</span>
          <ToggleSwitch :model-value="!!inData.out_json.udp_over_stream" label="UDP Over Stream" @update:model-value="inData.out_json.udp_over_stream = $event" />
        </div>
      </template>
      <label v-if="viaRealm" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.clientToken') }}</span>
        <input
          v-model="realmToken"
          type="text"
          dir="ltr"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <template v-else-if="isHysteria && portHopping.on">
        <label class="flex flex-col gap-1 sm:col-span-2">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('rule.portRange') }} {{ $t('commaSeparated') }}</span>
          <input
            v-model="server_ports"
            type="text"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.hopInterval') }} ({{ $t('date.s') }})</span>
          <input
            v-model.number="hop_interval"
            type="number"
            min="0"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label v-if="type == inTypes.Hysteria2" class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.hopIntervalMax') }} ({{ $t('date.s') }})</span>
          <input
            v-model.number="hop_interval_max"
            type="number"
            min="0"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </template>
    </div>

    <div
      v-if="type == inTypes.Hysteria2 && !viaRealm && portHopping.on && hopConflict"
      role="alert"
      class="rounded-lg bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container border border-light-warning dark:border-dark-warning px-2.5 py-1.5 font-body text-label-sm"
    >
      {{ $t('types.hy.hopConflict') }}
    </div>
    <div
      v-if="type == inTypes.TUIC && inData.out_json.udp_over_stream && inData.out_json.udp_relay_mode"
      role="alert"
      class="rounded-lg bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container border border-light-warning dark:border-dark-warning px-2.5 py-1.5 font-body text-label-sm"
    >
      {{ $t('types.tuic.udpConflict') }}
    </div>

    <Headers
      v-if="type == inTypes.HTTP"
      :data="inData.out_json"
    />
    <div v-if="type == inTypes.AnyTls" class="grid grid-cols-1 sm:grid-cols-3 gap-1.5 items-end">
      <AnyTls
        :data="outJson"
        direction="out_json"
      />
    </div>
    <div v-if="type == inTypes.Naive" class="grid grid-cols-2 sm:grid-cols-4 gap-1.5 items-end">
      <Naive
        :data="outJson"
        direction="out_json"
      />
    </div>
  </article>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import { InTypes, Inbound } from '@/types/inbounds'
import { Outbound } from '@/types/outbounds'
import { durationSeconds, hopIntervalConflict } from '@/plugins/hopInterval'
import OptionsMenu from './OptionsMenu.vue'
import { FormOption, fieldOption } from '@/plugins/formOptions'
import { i18n } from '@/locales'
import Network from './Network.vue'
import UoT from './UoT.vue'
import Headers from './Headers.vue'
import AnyTls from './protocols/AnyTls.vue'
import Naive from './protocols/Naive.vue'

// The outbound sing-box config this inbound hands to its clients: only the
// fields the panel lets the operator override are listed here.
interface OutJsonFields {
  version?: string
  path?: string
  network?: string
  udp_over_tcp?: { enabled: boolean, version: number }
  headers?: Record<string, string | string[]>
  security?: string
  global_padding?: boolean
  authenticated_length?: boolean
  packet_encoding?: string
  stream_receive_window?: number | string
  server_ports?: string[]
  hop_interval?: string
  hop_interval_max?: string
  bbr_profile?: string
  disable_chrome_parrot?: boolean
  udp_relay_mode?: 'native' | 'quic'
  udp_over_stream?: boolean
  realm?: { token?: string }
}

interface OutJsonHolder {
  out_json: OutJsonFields
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound>('inData', { required: true })

// The parent holds a union and out_json is untyped on it, so narrow once here.
// The computed returns the same object, so edits still reach the parent.
const inData = computed(() => model.value as unknown as OutJsonHolder)

const props = defineProps<{
  type: string
}>()

// AnyTls and Naive take a whole outbound; they edit the very same object.
const outJson = computed(() => inData.value.out_json as unknown as Outbound)

const inTypes = InTypes

const vmessSecurities = [
  "auto",
  "none",
  "zero",
  "aes-128-gcm",
  "aes-128-ctr",
  "chacha20-poly1305",
]

const haveNetwork: string[] = [
  InTypes.SOCKS,
  InTypes.Shadowsocks,
  InTypes.VMess,
  InTypes.Trojan,
  InTypes.Hysteria,
  InTypes.VLESS,
  InTypes.TUIC,
  InTypes.Hysteria2,
]

const havUoT: string[] = [
  InTypes.SOCKS,
  InTypes.Shadowsocks,
]

// Takes a number or a string with a unit ("8mb"); an empty value is
// removed, since sing-box rejects "" for a byte size.
const hysteriaStreamWindow = computed({
  get: (): string => String(inData.value.out_json.stream_receive_window ?? ''),
  set: (v: string) => {
    const trimmed = (v ?? '').trim()
    if (trimmed) inData.value.out_json.stream_receive_window = trimmed
    else delete inData.value.out_json.stream_receive_window
  },
})

// The rest of the client's realm is copied from the inbound when it is saved;
// only a token of the clients' own is set here.
const viaRealm = computed((): boolean => props.type == InTypes.Hysteria2 && (model.value as { realm?: object }).realm != undefined)

const realmToken = computed({
  get: (): string => inData.value.out_json.realm?.token ?? '',
  set: (v: string) => {
    if (v) inData.value.out_json.realm = { ...inData.value.out_json.realm, token: v }
    else delete inData.value.out_json.realm?.token
  },
})

const needNetwork = computed((): boolean => haveNetwork.includes(props.type))

const needUot = computed((): boolean => havUoT.includes(props.type))

const packet_encoding = computed({
  get: () => inData.value.out_json.packet_encoding != undefined ? inData.value.out_json.packet_encoding : 'none',
  set: (v: string) => { inData.value.out_json.packet_encoding = v != "none" ? v : undefined },
})

const server_ports = computed({
  get: (): string | never[] => inData.value.out_json.server_ports?.join(',') ?? [],
  set: (v: string) => { inData.value.out_json.server_ports = v.length > 0 ? v.split(',') : [] },
})

const udp_relay_mode = computed({
  get: (): string => inData.value.out_json.udp_relay_mode ?? '',
  set: (v: string) => {
    if (v) inData.value.out_json.udp_relay_mode = v as 'native' | 'quic'
    else delete inData.value.out_json.udp_relay_mode
  },
})

const hop_interval = computed({
  get: () => inData.value.out_json.hop_interval ? parseInt(inData.value.out_json.hop_interval.replace('s', '')) : 0,
  set: (v: number) => { inData.value.out_json.hop_interval = v > 0 ? v + 's' : undefined },
})

const hop_interval_max = computed({
  get: (): number => durationSeconds(inData.value.out_json.hop_interval_max),
  set: (v: number) => { inData.value.out_json.hop_interval_max = v > 0 ? v + 's' : undefined },
})

const isHysteria = computed((): boolean => props.type == InTypes.Hysteria || props.type == InTypes.Hysteria2)

const portHopping = computed((): FormOption => fieldOption(inData.value.out_json, i18n.global.t('rule.portRange'), 'server_ports', [], ['hop_interval', 'hop_interval_max']))

const hysteriaOptions = computed((): FormOption[] => {
  const options: FormOption[] = []
  if (!viaRealm.value) options.push(portHopping.value)
  if (props.type == InTypes.Hysteria2) {
    options.push(
      fieldOption(inData.value.out_json, i18n.global.t('types.hy.bbrProfile'), 'bbr_profile', 'standard'),
      fieldOption(inData.value.out_json, i18n.global.t('types.hy.noChromeParrot'), 'disable_chrome_parrot', true),
    )
  }
  return options
})

const hopConflict = computed((): boolean => hopIntervalConflict(inData.value.out_json.hop_interval, inData.value.out_json.hop_interval_max))
</script>
