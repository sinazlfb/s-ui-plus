<template>
  <div class="flex flex-col gap-1.5">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ label }}</span>
    <div class="grid gap-1.5" :class="data.type == 'local' ? 'grid-cols-1' : 'grid-cols-12'">
      <select
        v-model="data.type"
        :aria-label="label"
        :class="data.type == 'local' ? 'col-span-12' : 'col-span-3'"
        class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        dir="ltr"
        data-digits="latin"
        @change="updateType(($event.target as HTMLSelectElement).value)"
      >
        <option v-for="t in types" :key="t" :value="t">{{ t }}</option>
      </select>
      <template v-if="data.type != 'local'">
        <input
          v-model="data.server"
          type="text"
          dir="ltr"
          :aria-label="$t('in.addr')"
          :placeholder="$t('in.addr')"
          class="col-span-6 w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
        <input
          v-model.number="data.server_port"
          type="number"
          min="1"
          dir="ltr"
          :aria-label="$t('in.port')"
          :placeholder="$t('in.port')"
          class="col-span-3 w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2.5 py-1.5 tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
// The one DNS server entry this row edits.
interface DnsServer {
  type?: string
  server?: string
  server_port?: number
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const data = defineModel<DnsServer>('data', { required: true })

defineProps<{
  label: string
}>()

const types = ['udp', 'tcp', 'local', 'tls', 'quic', 'h3']

function updateType(t: string) {
  if (t == 'local') {
    delete data.value.server
    delete data.value.server_port
  }
}
</script>
