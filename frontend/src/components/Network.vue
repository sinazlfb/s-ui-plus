<template>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('network') }}</span>
    <select
      v-model="Network"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      dir="ltr"
      data-digits="latin"
    >
      <option v-for="n in networks" :key="n.value" :value="n.value">{{ n.title }}</option>
    </select>
  </label>
</template>

<script lang="ts">
import { PropType } from 'vue'

// The network field of the object this select edits.
interface NetworkData {
  network?: string
}

export default {
  props: {
    // Inbounds, outbounds and the out_json of an inbound all bind here, so the
    // prop asks only for an object and the narrowing happens below.
    data: { type: Object as PropType<object>, required: true }
  },
  data() {
    return {
      networks: [
        { title: "TCP/UDP", value: '' },
        { title: "TCP", value: 'tcp' },
        { title: "UDP", value: 'udp' },
      ],
    }
  },
  computed: {
    // Narrow once, since no caller hands over a type the template checker could
    // follow. The computed returns the same object, so edits reach the parent.
    target(): NetworkData { return <NetworkData>this.$props.data },
    Network: {
      get():string { return this.target.network?? '' },
      set(v:string) { this.target.network = v != '' ? v : undefined }
    }
  }
}
</script>
