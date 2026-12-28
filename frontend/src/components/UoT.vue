<template>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">UDP over TCP</span>
    <select
      v-model="udp_over_tcp"
      class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      dir="ltr"
      data-digits="latin"
    >
      <option v-for="v in versions" :key="v.value" :value="v.value">{{ v.title }}</option>
    </select>
  </label>
</template>

<script lang="ts">
import { PropType } from 'vue'

// sing-box also accepts a bare boolean here, but the panel only ever writes the
// versioned object form.
interface UotData {
  udp_over_tcp?: { enabled: boolean, version: number }
}

export default {
  props: {
    // Outbounds and the out_json of an inbound both bind here, so the prop asks
    // only for an object and the narrowing happens below.
    data: { type: Object as PropType<object>, required: true }
  },
  data() {
    return {
      versions: [
        { title: this.$t('disable'), value: 0 },
        { title: "1", value: 1 },
        { title: "2", value: 2 },
      ],
    }
  },
  computed: {
    // Narrow once, since no caller hands over a type the template checker could
    // follow. The computed returns the same object, so edits reach the parent.
    target(): UotData { return <UotData>this.$props.data },
    udp_over_tcp: {
      get():number { return this.target.udp_over_tcp?.version?? 0 },
      set(v:number) { this.target.udp_over_tcp = v > 0 ? { enabled: true, version: v } : undefined }
    }
  }
}
</script>