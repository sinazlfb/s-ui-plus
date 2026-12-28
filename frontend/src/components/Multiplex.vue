<template>
  <div class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-2 flex flex-col gap-2">
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5 min-w-0">
        <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary shrink-0" aria-hidden="true">call_split</span>
        <div class="flex flex-col min-w-0">
          <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('objects.multiplex') }}</span>
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('mux.enable') }}</span>
        </div>
      </div>
      <ToggleSwitch :model-value="muxEnable" :label="$t('mux.enable')" @update:model-value="muxEnable = $event" />
    </div>

    <div v-if="muxEnable" class="pt-1.5 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60 grid grid-cols-2 gap-2">
      <template v-if="direction=='out'">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('protocol') }}</span>
          <select
            :value="mux?.protocol ?? ''"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            dir="ltr"
            data-digits="latin"
            @change="setProtocol(($event.target as HTMLSelectElement).value)"
          >
            <option value="">-</option>
            <option value="smux">smux</option>
            <option value="yamux">yamux</option>
            <option value="h2mux">h2mux</option>
          </select>
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('mux.maxConn') }}</span>
          <input
            v-model.number="max_connections"
            type="number"
            min="0"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('mux.minStr') }}</span>
          <input
            v-model.number="min_streams"
            type="number"
            min="0"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('mux.maxStr') }}</span>
          <input
            v-model.number="max_streams"
            type="number"
            :min="min_streams"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </template>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="padding"
        :aria-label="$t('mux.padding')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="padding = !padding"
        @keydown.enter.prevent="padding = !padding"
        @keydown.space.prevent="padding = !padding"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('mux.padding') }}</span>
        <ToggleSwitch :model-value="padding" :label="$t('mux.padding')" @update:model-value="padding = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="burtalEnable"
        :aria-label="$t('mux.enableBrutal')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="burtalEnable = !burtalEnable"
        @keydown.enter.prevent="burtalEnable = !burtalEnable"
        @keydown.space.prevent="burtalEnable = !burtalEnable"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('mux.enableBrutal') }}</span>
        <ToggleSwitch :model-value="burtalEnable" :label="$t('mux.enableBrutal')" @update:model-value="burtalEnable = $event" />
      </div>
      <template v-if="mux?.brutal?.enabled">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.upload') }} ({{ $t('stats.Mbps') }})</span>
          <input
            v-model.number="up_mbps"
            type="number"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.download') }} ({{ $t('stats.Mbps') }})</span>
          <input
            v-model.number="down_mbps"
            type="number"
            min="0"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </template>
    </div>
  </div>
</template>

<script lang="ts">
import { PropType } from 'vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { oMultiplex } from '@/types/multiplex'

// The inbound or outbound that owns the multiplex block.
interface MultiplexHolder {
  multiplex?: oMultiplex
}

export default {
  components: { ToggleSwitch },
  props: {
    // Inbounds, outbounds and the out_json of an inbound all bind here, so the
    // prop asks only for an object and the narrowing happens below.
    data: { type: Object as PropType<object>, required: true },
    direction: { type: String as PropType<'in' | 'out'>, required: true }
  },
  data() {
    return {}
  },
  computed: {
    // Narrow once, since no caller hands over a type the template checker could
    // follow. The computed returns the same object, so edits reach the parent.
    holder(): MultiplexHolder { return <MultiplexHolder>this.$props.data },
    mux(): oMultiplex {
      return <oMultiplex> this.holder.multiplex ?? null
    },
    muxEnable: {
      get(): boolean { return !!this.mux?.enabled },
      set(newValue:boolean) { this.holder.multiplex = newValue ? { enabled: newValue } : undefined }
    },
    max_connections: {
      get(): number { return this.mux?.max_connections ? this.mux.max_connections : 0 },
      set(newValue:number) { this.mux.max_connections = newValue > 0 ? newValue : undefined }
    },
    min_streams: {
      get(): number { return this.mux?.min_streams ? this.mux.min_streams : 0 },
      set(newValue:number) { this.mux.min_streams = newValue > 0 ? newValue : undefined }
    },
    max_streams: {
      get(): number { return this.mux?.max_streams ? this.mux.max_streams : 0 },
      set(newValue:number) { this.mux.max_streams = newValue > 0 ? newValue : undefined }
    },
    padding: {
      get(): boolean { return this.mux?.padding ? this.mux.padding : false },
      set(newValue:boolean) { this.mux.padding = newValue ? true : undefined }
    },
    burtalEnable: {
      get(): boolean { return this.mux?.brutal ? this.mux.brutal.enabled : false },
      set(newValue:boolean) { this.mux.brutal = newValue ? { enabled: newValue, up_mbps: 100, down_mbps: 100 } : undefined }
    },
    down_mbps: {
      get() { return this.mux?.brutal && this.mux.brutal.down_mbps ? this.mux.brutal.down_mbps : 0 },
      // An emptied number field arrives as '', which reads back as 0.
      set(newValue:number|string) { 
        if (this.mux.brutal){
          this.mux.brutal.down_mbps = (<string>newValue).length != 0 ? <number>newValue : 0
        }
      }
    },
    up_mbps: {
      get() { return this.mux?.brutal && this.mux.brutal.up_mbps ? this.mux.brutal.up_mbps : 0 },
      // An emptied number field arrives as '', which reads back as 0.
      set(newValue:number|string) {
        if (this.mux.brutal){
          this.mux.brutal.up_mbps = (<string>newValue).length != 0 ? <number>newValue : 0
        }
      }
    },
  },
  methods: {
    setProtocol(value: string) {
      if (value) this.mux.protocol = value as typeof this.mux.protocol
      else delete this.mux.protocol
    },
  }
}
</script>