<template>
  <div class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-2 flex flex-col gap-2">
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5 min-w-0">
        <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary shrink-0" aria-hidden="true">alt_route</span>
        <div class="flex flex-col min-w-0">
          <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('objects.transport') }}</span>
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('transport.enable') }}</span>
        </div>
      </div>
      <ToggleSwitch :model-value="tpEnable" :label="$t('transport.enable')" @update:model-value="tpEnable = $event" />
    </div>
    <div v-if="tpEnable" class="grid grid-cols-2 gap-2 items-end">
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('type') }}</span>
        <select
          :value="transportType"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          dir="ltr"
          data-digits="latin"
          @change="transportType = ($event.target as HTMLSelectElement).value"
        >
          <option v-for="(val, key) in trspTypes" :key="key" :value="val">{{ key }}</option>
        </select>
      </label>
      <Http
        v-if="Transport.type == trspTypes.HTTP"
        :transport="Transport"
      />
      <WebSocket
        v-if="Transport.type == trspTypes.WebSocket"
        :transport="Transport"
      />
      <GRPC
        v-if="Transport.type == trspTypes.gRPC"
        :transport="Transport"
      />
      <HttpUpgrade
        v-if="Transport.type == trspTypes.HTTPUpgrade"
        :transport="Transport"
      />
    </div>
  </div>
</template>

<script lang="ts">
import { PropType } from 'vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { TrspTypes, Transport } from '@/types/transport'
import Http from './transports/Http.vue'
import WebSocket from './transports/WebSocket.vue'
import GRPC from './transports/gRPC.vue'
import HttpUpgrade from './transports/HttpUpgrade.vue'

// The inbound or outbound that owns the transport block. The panel writes an
// empty object when the transport is switched off, so the key is always there.
interface TransportHolder {
  transport: Partial<Transport>
}

export default {
  components: { ToggleSwitch, Http, WebSocket, GRPC, HttpUpgrade },
  props: {
    // Inbounds and outbounds both bind here, so the prop asks only for an
    // object and the narrowing happens below.
    data: { type: Object as PropType<object>, required: true }
  },
  data() {
    return {
      trspTypes: TrspTypes
    }
  },
  computed: {
    // Narrow once, since no caller hands over a type the template checker could
    // follow. The computed returns the same object, so edits reach the parent.
    holder(): TransportHolder { return <TransportHolder>this.$props.data },
    Transport() {
      return <Transport>this.holder.transport
    },
    tpEnable: {
      get() { return Object.hasOwn(this.holder.transport, 'type') },
      set(newValue: boolean) { this.holder.transport = newValue ? { type: 'http' } : {} }
    },
    transportType: {
      get() { return this.Transport.type },
      set(newValue: string) { this.holder.transport = { type: newValue } }
    }
  }
}
</script>