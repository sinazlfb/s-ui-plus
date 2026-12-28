<template>
  <FormSection icon="tune" title="Shadowsocks API" ltr>
    <template #actions>
      <button
        type="button"
        :aria-label="$t('actions.add')"
        :title="$t('actions.add')"
        class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
        @click="add_server"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
      </button>
    </template>

    <div v-if="servers.length == 0" class="px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">-</div>
    <div
      v-for="(server, index) in servers"
      :key="index"
      class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 grid grid-cols-1 sm:grid-cols-12 gap-2 items-end"
    >
      <label :for="'ssm-path-' + index" class="sm:col-span-5 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('transport.path') }}</span>
        <input
          :id="'ssm-path-' + index"
          v-model="server.name"
          type="text"
          dir="ltr"
          placeholder="/ss"
          :class="fieldCls"
          @input="update_key(index, ($event.target as HTMLInputElement).value)"
        >
      </label>
      <label :for="'ssm-inbound-' + index" class="sm:col-span-5 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('objects.inbound') }}</span>
        <select
          :id="'ssm-inbound-' + index"
          :value="server.value"
          dir="ltr"
          data-digits="latin"
          :class="fieldCls"
          @change="update_value(index, ($event.target as HTMLSelectElement).value)"
        >
          <option v-for="t in ssTags" :key="t" :value="t">{{ t }}</option>
        </select>
      </label>
      <div class="sm:col-span-2 flex justify-end">
        <button
          type="button"
          :aria-label="$t('actions.del')"
          :title="$t('actions.del')"
          class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container flex items-center justify-center transition-colors cursor-pointer"
          @click="del_server(index)"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">delete</span>
        </button>
      </div>
    </div>
  </FormSection>
</template>

<script setup lang="ts">
import FormSection from '@/components/FormSection.vue'
import { computed } from 'vue'
import { Srv } from '@/types/services'

// One row of the server editor: a path and the shadowsocks inbound tag it maps
// to. The stored form keys by path and allows either one tag or a list, which
// is why the getter flattens and the setter regroups.
type Server = {
  name: string
  value: string
}

// Only the SSM-API service field this form reads or writes.
interface SsmApiData {
  servers?: Record<string, string | string[]>
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Srv>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as SsmApiData)

const props = defineProps<{
  ssTags: string[]
}>()

const labelCls = 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'
const fieldCls = 'w-full min-w-0 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'

const servers = computed({
  get: (): Server[] => {
    const servers: Server[] = []
    const h = data.value.servers
    if (h) {
      Object.keys(h).forEach(key => {
        const entry = h[key]
        if (Array.isArray(entry)){
          entry.forEach(v => servers.push({ name: key, value: v }))
        } else {
          servers.push({ name: key, value: entry })
        }
      })
    }
    return servers
  },
  set: (v: Server[]) => {
    if (v.length>0) {
      const servers: Record<string, string | string[]> = {}
      v.forEach(h => {
        const existing = servers[h.name]
        if (existing) {
          if (Array.isArray(existing)) {
            existing.push(h.value)
          } else {
            servers[h.name] = [existing, h.value]
          }
        } else {
          servers[h.name] = h.value
        }
      })
      data.value.servers = servers
    } else {
      data.value.servers = undefined
    }
  }
})

function add_server() {
  servers.value = [...servers.value, {name: "/ss" + servers.value.length, value: props.ssTags[0] || ""}]
}

function del_server(i: number) {
  const h = servers.value
  h.splice(i,1)
  servers.value = h
}

function update_key(i: number, k: string) {
  const h = servers.value
  h[i].name = k
  servers.value = h
}

function update_value(i: number, v: string) {
  const h = servers.value
  h[i].value = v
  servers.value = h
}
</script>
