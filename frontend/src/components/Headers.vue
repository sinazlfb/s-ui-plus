<template>
  <div class="col-span-full rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col gap-2">
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5">
        <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">label</span>
        <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('objects.headers') }}</span>
      </div>
      <button
        type="button"
        :aria-label="$t('actions.add')"
        :title="$t('actions.add')"
        class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
        @click="add_header"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
      </button>
    </div>
    <div
      v-for="(header, index) in hdrs"
      :key="index"
      class="grid grid-cols-[1fr_1fr_auto] gap-1.5 items-end"
    >
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('objects.key') }}</span>
        <input
          v-model="header.name"
          type="text"
          dir="ltr"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @input="update_key(index, ($event.target as HTMLInputElement).value)"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('objects.value') }}</span>
        <input
          v-model="header.value"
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
        @click="del_header(index)"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">delete</span>
      </button>
    </div>
  </div>
</template>

<script lang="ts">
import { PropType } from 'vue'

type Header = {
  name: string
  value: string
}

// The object that owns the headers map. sing-box stores one value per key, or a
// list when a key repeats, which is what the flat rows below are folded into.
interface HeadersData {
  headers?: Record<string, string | string[]>
}

export default {
  props: {
    // Transports, protocols, DNS servers and HTTP clients all bind here, so the
    // prop asks only for an object and the narrowing happens below.
    data: { type: Object as PropType<object>, required: true }
  },
  data() {
    return {}
  },
  computed: {
    // Narrow once, since no caller hands over a type the template checker could
    // follow. The computed returns the same object, so edits reach the parent.
    target(): HeadersData { return <HeadersData>this.$props.data },
    hdrs: {
      get() :Header[] {
        let headers: Header[] = []
        const h = this.target.headers
        if (h) {
          Object.keys(h).forEach(key => {
            const value = h[key]
            if (Array.isArray(value)){
              value.forEach((v:string) => headers.push({ name: key, value: v }))
            } else {
              headers.push({ name: key, value: value })
            }
          })
        }
        return headers
      },
      set(v:Header[]) {
        if (v.length>0) {
          let headers: Record<string, string | string[]> = {}
          v.forEach((h:Header) => {
            const current = headers[h.name]
            if (current) {
              if (Array.isArray(current)) {
                current.push(h.value)
              } else {
                headers[h.name] = [current, h.value]
              }
            } else {
              headers[h.name] = h.value
            }
          })
          this.target.headers = headers
        } else {
          this.target.headers = undefined
        }
      }
    }
  },
  methods: {
    add_header() {
      this.hdrs = [...this.hdrs, {name: "Host", value: ""}]
    },
    del_header(i:number) {
      let h = this.hdrs
      h.splice(i,1)
      this.hdrs = h
    },
    update_key(i:number,k:string) {
      let h = this.hdrs
      h[i].name = k
      this.hdrs = h
    },
    update_value(i:number,v:string) {
      let h = this.hdrs
      h[i].value = v
      this.hdrs = h
    },
  }
}
</script>
